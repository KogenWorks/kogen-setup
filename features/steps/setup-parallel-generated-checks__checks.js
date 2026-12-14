const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const http = require('node:http');
const cp = require('node:child_process');
const { once } = require('node:events');

const calls = {
  format: 'mix format --check-formatted',
  compile: 'MIX_ENV=test mix compile --warnings-as-errors',
  credo: 'mix credo --strict',
  test: ['mix', 'test'].join(' '),
};
const recipe = ['mix phx.new {{app}} --database postgres --install', 'cd {{app}}', 'mix deps.get'];
const custom = ['project-first: start', 'project-first: finish', 'producer: start', 'producer: finish', 'consumer: start', 'consumer: finish'];
const checks = [{ name: 'project-first', run: 'make project-first' }, { name: 'project-ordered', run: 'make project-ordered' }];

function assertSchedule(run, scenario) {
  const { events, timedOut } = run;
  const summary = JSON.stringify(events);
  assert.equal(timedOut, false, `the check barrier did not complete: ${summary}\n${run.output}`);
  const names = scenario.credo ? ['compile', 'credo', 'format', 'test'] : ['compile', 'format', 'test'];
  const completed = names.filter((name) => name !== 'test' || !scenario.failures.includes('compile'));
  assert.deepEqual(events.filter(e => e.phase === 'start').map(e => e.name).sort(), completed, summary);
  assert.deepEqual(events.filter(e => e.phase === 'finish').map(e => e.name).sort(), completed, summary);
  const index = (name, phase) => events.findIndex(e => e.name === name && e.phase === phase);
  const before = (a, ap, b, bp) => assert.ok(index(a, ap) < index(b, bp), `${a} ${ap} must precede ${b} ${bp}: ${summary}`);
  before('format', 'start', 'compile', 'finish');
  before('compile', 'start', 'format', 'finish');
  if (scenario.credo) before('format', 'finish', 'credo', 'start');
  if (completed.includes('test')) before('compile', 'finish', 'test', 'start');
  for (const e of events.filter(e => e.phase === 'start')) assert.equal(e.command, calls[e.name]);
}

function assertOutcomes(run, failures) {
  assert.equal(run.signal, null, run.output);
  assert.equal(typeof run.code, 'number', run.output);
  assert.equal(run.code === 0, failures.length === 0, run.output);
  for (const { name, status } of run.events.filter(e => e.phase === 'finish')) {
    const expected = failures.includes(name) ? (name === 'compile' ? 23 : 17) : 0;
    assert.equal(status, expected, name);
    assert.match(run.output, new RegExp(`\\bfixture outcome ${name} ${expected}\\b`));
  }
}

function assertInterrupted(run) {
  assert.equal(run.timedOut, false, `interruption did not complete: ${JSON.stringify(run.events)}\n${run.output}`);
  assert.ok(run.interrupted && (run.signal || run.code !== 0), run.output);
  assert.deepEqual(run.disconnected.slice().sort(), ['compile', 'format', 'leaf'], 'active worker connections must close before cleanup');
  assert.deepEqual(run.events.filter(e => e.phase === 'start').map(e => e.name).sort(), ['compile', 'format', 'leaf']);
  assert.deepEqual(run.events.filter(e => e.phase === 'finish'), []);
}

function assertInit(obs) {
  for (const result of [obs.first, obs.repeat]) {
    assert.equal(result.code, 0, result.output);
    assert.deepEqual(JSON.parse(result.stdout), { exit: 0, error: null, configuration: { path: '.kogen/project.yaml', content: obs.config } });
  }
  assert.equal(obs.requests, 1, 'repeat initialization should not discover checks again');
  for (const [original, current] of obs.files) assert.equal(current, original, 'Init rewrote a project-owned file');
  let previous = -1;
  for (const { name, run } of checks) {
    const match = new RegExp(`name: ['"]?${name}['"]?\\s*\\n\\s*run: ['"]?${run}['"]?\\s*(?:\\n|$)`).exec(obs.config);
    assert.ok(match && match.index > previous, `missing or reordered check ${name}:\n${obs.config}`);
    previous = match.index;
  }
  for (const { code, stdout, output } of obs.runs) {
    assert.equal(code, 0, output);
    assert.deepEqual(stdout.trim().split('\n'), custom);
  }
}

function observerControl(bad) {
  const start = name => ({ name, phase: 'start', command: calls[name] });
  const finish = (name, status = 0) => ({ name, phase: 'finish', status });
  const normal = [start('format'), start('compile'), finish('compile'), start('test'), finish('test'), finish('format'), start('credo'), finish('credo')];
  const both = [start('format'), start('compile'), finish('format', 17), finish('compile', 23)];
  const output = 'fixture outcome format 17\nfixture outcome compile 23\n';
  const config = 'checks:\n  - name: project-first\n    run: make project-first\n  - name: project-ordered\n    run: make project-ordered\n';
  const result = { code: 0, stdout: JSON.stringify({ exit: 0, error: null, configuration: { path: '.kogen/project.yaml', content: config } }) };
  const good = [
    () => assertSchedule({ events: normal, timedOut: false }, { credo: true, failures: [] }),
    () => assertSchedule({ events: both, timedOut: false }, { credo: false, failures: ['format', 'compile'] }),
    () => assertOutcomes({ events: both, output, signal: null, code: 2 }, ['format', 'compile']),
    () => assertInterrupted({ interrupted: true, code: 2, timedOut: false, disconnected: ['format', 'leaf', 'compile'], events: [start('format'), start('compile'), start('leaf')] }),
    () => assertInit({ first: result, repeat: result, config, requests: 1, files: [['original', 'original']], runs: [{ code: 0, stdout: custom.join('\n') }] }),
  ];
  const wrong = [
    () => assertSchedule({ events: [normal[0], normal[5], ...normal.slice(1, 5), ...normal.slice(6)], timedOut: false }, { credo: true, failures: [] }),
    () => assertSchedule({ events: [normal[0], normal[1], normal[3], normal[2], ...normal.slice(4)], timedOut: false }, { credo: true, failures: [] }),
    () => assertOutcomes({ events: both, output: output.split('\n')[0] + '\n', signal: null, code: 2 }, ['format', 'compile']),
    () => assertInterrupted({ interrupted: true, code: 2, timedOut: false, disconnected: ['format', 'compile'], events: [start('format'), start('compile'), start('leaf')] }),
    () => assertInit({ first: result, repeat: result, config, requests: 1, files: [['original', 'rewritten']], runs: [{ code: 0, stdout: custom.join('\n') }] }),
  ];
  good.forEach(check => check());
  if (bad) wrong.forEach(check => assert.throws(check, assert.AssertionError));
  console.log(bad ? 'observer rejected all mutations' : 'observer accepted controls');
  process.exitCode = bad ? 1 : 0;
}

function request(url, data) {
  return new Promise((resolve, reject) => {
    const req = http.request(url, { method: 'POST' }, res => {
      let text = '';
      res.setEncoding('utf8');
      res.on('data', chunk => { text += chunk; });
      res.on('end', () => resolve(Number(text)));
      res.on('error', reject);
    });
    req.on('error', reject);
    req.end(JSON.stringify(data));
  });
}

async function worker(args) {
  if (args[0] === 'phx.new') {
    const app = args[1];
    fs.mkdirSync(path.join(app, 'config'), { recursive: true });
    fs.writeFileSync(path.join(app, 'mix.exs'), process.env.FIX_CREDO ? '[{:credo, "~> 1.7"}]\n' : '[]\n');
    for (const env of ['dev', 'test']) fs.writeFileSync(path.join(app, 'config', env + '.exs'), '  hostname: "localhost",\n');
    return;
  }
  if (args[0] === 'deps.get') return;
  const name = args[0];
  const command = `${process.env.MIX_ENV ? 'MIX_ENV=' + process.env.MIX_ENV + ' ' : ''}mix ${args.join(' ')}`;
  if (name !== 'leaf' && command !== calls[name]) throw new Error(`unexpected check invocation: ${command}`);
  const url = process.env.FIX_CHECKS;
  if (!url) return;
  const leaf = process.env.FIX_INTERRUPT && name === 'format' ? cp.spawn(process.execPath, [__filename, '--mix', 'leaf'], { stdio: 'ignore' }) : null;
  const leafExit = leaf && once(leaf, 'exit');
  const event = phase => ({ name, phase, command, pid: process.pid });
  if (leafExit) {
    const reap = async () => { await leafExit; process.exit(130); };
    process.once('SIGINT', reap);
    process.once('SIGTERM', reap);
  }
  const status = await request(url, event('start'));
  console.log(`fixture outcome ${name} ${status}`);
  await request(url, { ...event('finish'), status });
  process.exitCode = status;
}

async function server(handler) {
  const srv = http.createServer(handler);
  srv.listen(0, '127.0.0.1');
  await once(srv, 'listening');
  return { url: `http://127.0.0.1:${srv.address().port}`, close: () => new Promise(resolve => { srv.close(resolve); srv.closeAllConnections(); }) };
}

function run(command, args, cwd, env) {
  const child = cp.spawn(command, args, { cwd, env, detached: true, stdio: ['ignore', 'pipe', 'pipe'] });
  const chunks = [];
  let stdout = '';
  child.stdout.on('data', data => { stdout += data; chunks.push(data); });
  child.stderr.on('data', data => chunks.push(data));
  const send = sig => { try { process.kill(-child.pid, sig); } catch (err) { if (err.code !== 'ESRCH') throw err; } };
  return { send, done: once(child, 'close').then(([code, signal]) => ({ code, signal, stdout, output: Buffer.concat(chunks).toString() })) };
}

async function observeMake(f, { failures = [], interrupt = false } = {}) {
  const events = [], arrivals = new Map(), live = new Set(), disconnected = [];
  let proc, interrupted = false, timedOut = false, closeBarrier;
  const closed = new Promise(resolve => { closeBarrier = resolve; });
  const hub = await server((req, res) => {
    let text = '';
    req.on('data', chunk => { text += chunk; });
    req.on('end', () => {
      const evt = JSON.parse(text);
      events.push(evt);
      const { name, pid, phase } = evt;
      if (phase !== 'start') {
        live.delete(pid);
        if (phase === 'finish' && name === 'format' && failures.includes('format')) {
          const [pending, status] = arrivals.get('compile');
          pending.end(String(status));
        }
        res.end('0');
        return;
      }
      live.add(pid);
      const code = failures.includes(name) ? (name === 'compile' ? 23 : 17) : 0;
      if (name === 'format' || name === 'compile' || name === 'leaf') {
        arrivals.set(name, [res, code]);
        if (interrupt) res.once('close', () => {
          live.delete(pid);
          disconnected.push(name);
          if (disconnected.length === 3) closeBarrier();
        });
        if (interrupt && arrivals.size === 3) {
          interrupted = true;
          proc.send('SIGINT');
        } else if (!interrupt && arrivals.size >= 2) {
          for (const [check, [response, status]] of arrivals) {
            if (check === 'compile' && failures.includes('format')) continue;
            if (!response.writableEnded) response.end(String(status));
          }
        }
      } else res.end(String(code));
    });
  });
  proc = run('make', ['check'], f.app, { ...f.env, FIX_CHECKS: hub.url, ...(interrupt && { FIX_INTERRUPT: '1' }) });
  const watchdog = setTimeout(() => {
    timedOut = true;
    closeBarrier();
    proc.send('SIGKILL');
    for (const pid of live) { try { process.kill(pid, 'SIGKILL'); } catch (err) { if (err.code !== 'ESRCH') throw err; } }
  }, 8000); // Deadlock diagnostic only; no elapsed-time assertion can pass a run.
  try {
    const result = await proc.done;
    if (interrupt && interrupted) await closed;
    return { ...result, events: [...events], timedOut, interrupted, disconnected: [...disconnected] };
  } finally {
    clearTimeout(watchdog);
    for (const pid of live) { try { process.kill(pid, 'SIGKILL'); } catch (err) { if (err.code !== 'ESRCH') throw err; } }
    await hub.close();
  }
}

function command(f, program, args, cwd = f.root, env = f.env) {
  const r = cp.spawnSync(program, args, { cwd, env, encoding: 'utf8' });
  assert.ifError(r.error);
  assert.equal(r.status, 0, `${program} ${args.join(' ')}\n${r.stdout}\n${r.stderr}`);
  return r.stdout;
}

async function generate(f, commands = recipe, env = f.env) {
  const menu = await server((req, res) => {
    if (req.url !== '/elixir-phoenix-liveview.json') res.writeHead(404);
    res.end(JSON.stringify({ starting_points: [{ commands }] }));
  });
  try {
    return await run(f.bin, ['generate', '--menu', menu.url, 'elixir-phoenix-liveview', 'app', 'target'], f.root, env).done;
  } finally { await menu.close(); }
}

async function observeInit(f) {
  const makefile = `.PHONY: project-first project-ordered producer\nproject-first:\n\t@printf '%s\\n' 'project-first: start' 'project-first: finish'\nproject-ordered: producer\n\t@test -f .ordered\n\t@printf '%s\\n' 'consumer: start' 'consumer: finish'\nproducer:\n\t@printf '%s\\n' 'producer: start'\n\t@: > .ordered\n\t@printf '%s\\n' 'producer: finish'\n`;
  const fixtures = { Makefile: makefile, '.gitignore': '/.ordered\n', 'README.md': '# Project\n\nRun `make project-first` and then `make project-ordered`.\n' };
  const repo = path.join(f.root, 'existing');
  fs.mkdirSync(repo);
  for (const [name, text] of Object.entries(fixtures)) fs.writeFileSync(path.join(repo, name), text);
  command(f, 'git', ['init', '-q'], repo);
  command(f, 'git', ['config', 'user.name', 'Fixture'], repo);
  command(f, 'git', ['config', 'user.email', 'fixture@example.invalid'], repo);
  command(f, 'git', ['add', '.'], repo);
  command(f, 'git', ['commit', '-qm', 'fixture'], repo);
  const runCustom = () => run('make', ['project-first', 'project-ordered'], repo, f.env).done;
  const before = await runCustom();
  if (fs.existsSync(path.join(repo, '.ordered'))) fs.unlinkSync(path.join(repo, '.ordered'));
  const credentials = path.join(f.env.HOME, '.kogen', 'credentials');
  fs.mkdirSync(credentials, { recursive: true });
  fs.writeFileSync(path.join(credentials, 'chatgpt.json'), JSON.stringify({ client_id: 'oaiapp_fixture', access_token: 'fake-access', refresh_token: 'fake-refresh', expires_at: 4102444800 }));
  let requests = 0;
  const provider = await server((req, res) => {
    req.resume();
    req.on('end', () => {
      requests += 1;
      res.setHeader('Content-Type', 'text/event-stream');
      const item = { type: 'function_call', id: 'fc_1', call_id: 'call_1', name: 'submit_configuration', status: 'completed', arguments: JSON.stringify({ setup: [], fix: [], checks, protect: [] }) };
      for (const event of [{ type: 'response.output_item.done', output_index: 0, item }, { type: 'response.completed', response: { usage: { input_tokens: 100, input_tokens_details: { cached_tokens: 0 }, output_tokens: 20, output_tokens_details: { reasoning_tokens: 5 } } } }]) res.write(`data: ${JSON.stringify(event)}\n\n`);
      res.end();
    });
  });
  try {
    const env = { ...f.env, KOGEN_PROVIDER_URL: provider.url, KOGEN_NODE: process.execPath, KOGEN_CUCUMBER: process.env.KOGEN_CUCUMBER };
    const first = await run(f.bin, [repo], f.root, env).done;
    const filename = path.join(repo, '.kogen/project.yaml');
    const config = fs.existsSync(filename) ? fs.readFileSync(filename, 'utf8') : '';
    const repeat = await run(f.bin, [repo], f.root, env).done;
    const after = await runCustom();
    return { first, repeat, config, requests, runs: [before, after], files: Object.entries(fixtures).filter(([name]) => name !== '.gitignore').map(([name, text]) => [text, fs.readFileSync(path.join(repo, name), 'utf8')]) };
  } finally { await provider.close(); }
}

if (require.main === module) {
  if (process.argv[2] === '--mix') worker(process.argv.slice(3)).catch(err => { console.error(err); process.exitCode = 1; });
  else observerControl(process.argv[2] === 'bad');
} else {
  const { Given, When, Then, AfterAll, After } = require('@cucumber/cucumber');
  const step = 'setup-parallel-generated-checks: ';
  let build;
  Given(step + 'the standalone Setup command is built', { timeout: 100000 }, function () {
    if (!build) {
      build = fs.mkdtempSync(path.join(os.tmpdir(), 'setup-check-cli-'));
      command({ root: process.cwd(), env: process.env }, 'go', ['build', '-o', path.join(build, 'kogen-setup'), './cmd/kogen-setup']);
    }
    const root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'setup-check-')));
    const fake = path.join(root, 'bin');
    fs.mkdirSync(fake);
    fs.writeFileSync(path.join(fake, 'mix'), '#!/bin/sh\nexec "$FIX_NODE" "$FIX_DRIVER" --mix "$@"\n', { mode: 0o755 });
    const env = {
      PATH: `${fake}${path.delimiter}${process.env.PATH}`, HOME: path.join(root, 'home'), LANG: 'C',
      FIX_NODE: process.execPath, FIX_DRIVER: __filename,
      GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1', GIT_TERMINAL_PROMPT: '0',
      GIT_AUTHOR_NAME: 'Fixture', GIT_AUTHOR_EMAIL: 'fixture@example.invalid', GIT_COMMITTER_NAME: 'Fixture', GIT_COMMITTER_EMAIL: 'fixture@example.invalid',
    };
    fs.mkdirSync(env.HOME);
    this.f = { root, bin: path.join(build, 'kogen-setup'), env, app: path.join(root, 'target', 'app') };
  });
  After(function () { if (this.f) fs.rmSync(this.f.root, { recursive: true, force: true }); });
  AfterAll(function () { if (build) fs.rmSync(build, { recursive: true, force: true }); });
  Given(step + 'the platform Make and shell are available', function () {
    if (process.platform === 'darwin') this.f.env.PATH = `/usr/bin${path.delimiter}${this.f.env.PATH}`;
    this.f.makeVersion = command(this.f, 'make', ['--version']).split('\n')[0];
    assert.match(this.f.makeVersion, /^GNU Make\s/);
    command(this.f, '/bin/sh', ['-c', ':']);
  });
  Given(step + 'Setup has generated a Phoenix app {string} Credo', { timeout: 25000 }, async function (condition) {
    this.f.credo = condition === 'with';
    if (this.f.credo) this.f.env.FIX_CREDO = '1';
    const result = await generate(this.f);
    assert.equal(result.code, 0, result.output);
    assert.deepEqual(JSON.parse(result.stdout), { exit: 0, path: this.f.app, error: null });
  });
  When(step + 'I run plain make check with failures {string}', { timeout: 20000 }, async function (failures) {
    this.failures = failures ? failures.split(' ') : [];
    this.run = await observeMake(this.f, { failures: this.failures });
    if (this.f.makeVersion) this.run.output += `\nMake used: ${this.f.makeVersion}\n`;
  });
  Then(step + 'the independent checks overlap and the original commands respect their dependencies', function () {
    assertSchedule(this.run, { credo: this.f.credo, failures: this.failures });
  });
  Then(step + 'make waits and reports each outcome and returns the aggregate result', function () {
    assertOutcomes(this.run, this.failures);
  });
  When(step + 'I interrupt make check after both independent checks and a descendant are active', { timeout: 20000 }, async function () {
    this.interruption = await observeMake(this.f, { interrupt: true });
  });
  Then(step + 'the interrupted run fails and leaves no check or descendant running', function () {
    assertInterrupted(this.interruption);
  });
  When(step + 'Setup initializes and reopens an existing project with custom checks', { timeout: 50000 }, async function () {
    this.init = await observeInit(this.f);
  });
  Then(step + 'the project keeps its own checks and its declared order', function () { assertInit(this.init); });
  When(step + 'Setup generates from a local recipe with real Mix checks', { timeout: 110000 }, async function () {
    const env = { ...this.f.env, PATH: process.env.PATH };
    const commands = ['mix new {{app}}', 'cd {{app}}', `mkdir -p config && printf '%s\\n' '[' '  hostname: "localhost",' '  timeout: 5000' ']' > config/dev.exs && cp config/dev.exs config/test.exs`];
    this.realGen = await generate(this.f, commands, env);
    if (this.realGen.code === 0) this.realRun = await run('make', ['check'], this.f.app, env).done;
  });
  Then(step + 'the generated project passes real formatting compilation and ExUnit', function () {
    assert.equal(this.realGen.code, 0, this.realGen.output);
    assert.equal(this.realRun.code, 0, this.realRun.output);
    for (const r of [this.realGen, this.realRun]) assert.match(r.output, /(?:2 passed \(1 doctest, 1 test\)|1 doctest, 1 test, 0 failures)/);
    assert.equal(command(this.f, 'git', ['rev-list', '--count', 'HEAD'], this.f.app).trim(), '1');
  });
}
