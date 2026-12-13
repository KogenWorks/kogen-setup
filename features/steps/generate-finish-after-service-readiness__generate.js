const assert = require('node:assert/strict');
const fs = require('node:fs');
const net = require('node:net');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');
const http = require('node:http');

function parseResult(stdout) {
  const value = JSON.parse(stdout);
  assert.ok(value !== null && typeof value === 'object' && !Array.isArray(value), 'stdout is not one JSON object: ' + stdout);
  assert.deepEqual(Object.keys(value).sort(), ['error', 'exit', 'path'], 'JSON keys differ: ' + stdout);
  return value;
}

function checkSuccess(stdout, status, appDir) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 0, 'exit in ' + stdout);
  assert.equal(value.error, null, 'error in ' + stdout);
  assert.equal(value.path, appDir, 'path in ' + stdout);
  assert.equal(status, 0, 'process exit status');
}

function checkFailure(stdout, status, mention) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 1, 'exit in ' + stdout);
  assert.equal(value.path, null, 'path in ' + stdout);
  assert.equal(typeof value.error, 'string', 'error in ' + stdout);
  assert.ok(value.error.includes(mention), `error does not name ${mention}: ${stdout}`);
  assert.equal(status, 1, 'process exit status');
}

function checkInterrupted(stdout, status, code) {
  const value = parseResult(stdout);
  assert.equal(value.exit, code, 'JSON exit in ' + stdout);
  assert.equal(status, code, 'process exit status; stdout ' + stdout);
  assert.equal(value.path, null, 'path in ' + stdout);
  assert.equal(typeof value.error, 'string', 'error in ' + stdout);
}

function checkLog(actual, expected) {
  assert.deepEqual(actual, expected, 'recorded commands differ');
}

function checkNotRun(actual, name) {
  assert.ok(!actual.includes(name), `the ${name} command ran: ${JSON.stringify(actual)}`);
}

function checkEnded(pidText, state) {
  assert.match(pidText, /^\d+$/, 'the service process never recorded its pid: ' + JSON.stringify(pidText));
  assert.ok(state === '' || state.startsWith('Z'), `service process ${pidText} is still alive (state ${state.trim()})`);
}

function checkDocumented(readme) {
  const text = readme.toLowerCase();
  for (const term of ['run_ready', '"url"', '"body"', 'loopback', 'redirect', 'prox']) {
    assert.ok(text.includes(term), `the README does not mention ${term}`);
  }
}

function checkStopped(expired) {
  assert.ok(!expired, 'the service ended on its own lifetime instead of being stopped');
}

function checkPortFree(error) {
  assert.equal(error, null, 'the loopback port is still in use: ' + error);
}

function checkAnswers(status, body) {
  assert.equal(status, 200, 'listener status');
  assert.equal(body, 'ok', 'listener body');
}

function checkNoRequests(count) {
  assert.equal(count, 0, 'requests received: ' + count);
}

function checkAbsent(exists, target) {
  assert.ok(!exists, 'the target directory exists: ' + target);
}

const REGISTRATION = /^[ \t]*(Given|When|Then|Before|After|BeforeAll|AfterAll|BeforeStep|AfterStep)\(/gm;
const OTHER_LIMIT = new RegExp('timeout\\s*:(?!\\s*-1\\b)|set' + 'Timeout\\(', 'g');

function checkNoTimeLimits(source) {
  const starts = [...source.matchAll(REGISTRATION)];
  assert.ok(starts.length > 0, 'no step or hook registration found');
  const missing = [];
  for (const m of starts) {
    const rest = source.slice(m.index);
    const end = rest.search(/,\s*(async\s+)?function\b/);
    const header = (end < 0 ? rest : rest.slice(0, end)).trim();
    if (!/\{\s*timeout\s*:\s*-1\s*\}/.test(header)) missing.push(header.split('\n')[0]);
  }
  assert.deepEqual(missing, [], 'registrations without their own { timeout: -1 }');
  assert.deepEqual(source.match(OTHER_LIMIT) || [], [], 'time limits other than -1 in the step file');
}

if (require.main === module) {
  const app = '/t/target/my_app';
  const accepts = (check) => { try { check(); return true; } catch (_) { return false; } };
  const json = (exit, p, error) => JSON.stringify({ exit, path: p, error });
  const limit = 'time' + 'out';
  const timer = 'set' + 'Timeout';
  const okRegistrations = ['Given("a", { timeout: -1 }, async function () {});', 'After({ timeout: -1 }, async function () {});'].join('\n');
  const okChecks = [
    () => checkSuccess(json(0, app, null), 0, app),
    () => checkFailure(json(1, null, 'run: exited 3'), 1, 'exited 3'),
    () => checkInterrupted(json(130, null, 'interrupted by SIGINT'), 130, 130),
    () => checkInterrupted(json(143, null, 'interrupted by SIGTERM'), 143, 143),
    () => checkLog(['create', 'build'], ['create', 'build']),
    () => checkNotRun(['create', 'build', 'test'], 'run'),
    () => checkEnded('123', ''),
    () => checkEnded('123', 'Z+'),
    () => checkDocumented('run_ready "url" "body" loopback Redirects proxies'),
    () => checkStopped(false),
    () => checkPortFree(null),
    () => checkAnswers(200, 'ok'),
    () => checkNoRequests(0),
    () => checkAbsent(false, '/t'),
    () => checkNoTimeLimits(okRegistrations),
  ];
  const badChecks = [
    () => checkSuccess(json(1, null, 'x'), 1, app),
    () => checkSuccess(json(0, '/t/other', null), 0, app),
    () => checkSuccess(json(0, app, null), 1, app),
    () => checkSuccess(json(0, app, 'x'), 0, app),
    () => checkFailure(json(0, null, 'run'), 0, 'run'),
    () => checkFailure(json(1, app, 'run'), 1, 'run'),
    () => checkFailure(json(1, null, 'build'), 1, 'run'),
    () => checkFailure(json(1, null, 'run'), 2, 'run'),
    () => checkInterrupted(json(1, null, 'context canceled'), 1, 130),
    () => checkInterrupted(json(130, null, 'interrupted by SIGINT'), 1, 130),
    () => checkInterrupted(json(130, null, 'interrupted by SIGINT'), 130, 143),
    () => checkInterrupted(json(130, app, 'interrupted by SIGINT'), 130, 130),
    () => checkLog(['create'], ['create', 'build']),
    () => checkLog(['create', 'build', 'test'], ['create', 'build']),
    () => checkNotRun(['create', 'build', 'test', 'run'], 'run'),
    () => checkEnded('', ''),
    () => checkEnded('123', 'S'),
    () => checkEnded('123', 'Sl+'),
    () => checkDocumented('run_ready "url" "body" loopback redirect'),
    () => checkDocumented('"url" "body" loopback redirect proxies'),
    () => checkDocumented('run_ready "url" "body" loopback proxies'),
    () => checkStopped(true),
    () => checkPortFree('EADDRINUSE'),
    () => checkAnswers(500, 'ok'),
    () => checkAnswers(200, 'nope'),
    () => checkNoRequests(1),
    () => checkAbsent(true, '/t'),
    () => checkNoTimeLimits('Given("a", function () {});'),
    () => checkNoTimeLimits('Given("a", { ' + limit + ': 90000 }, function () {});'),
    () => checkNoTimeLimits('Given("a", { timeout: -1 }, function () { cp.spawnSync("x", [], { ' + limit + ': 5 }); });'),
    () => checkNoTimeLimits('Given("a", { timeout: -1 }, function () { ' + timer + '(() => {}, 5); });'),
    () => checkNoTimeLimits(okRegistrations + '\nThen("b", function () {});'),
  ];
  const accepted = okChecks.every(accepts);
  const allRejected = badChecks.every((check) => !accepts(check));
  if (process.argv[2] === 'good') {
    console.log(accepted ? 'accepted' : 'rejected');
    process.exitCode = accepted ? 0 : 1;
  } else {
    console.log(allRejected ? 'rejected' : 'accepted');
    process.exitCode = allRejected ? 1 : 0;
  }
} else {
  const { Given, When, Then, After } = require('@cucumber/cucumber');
  const P = 'generate-finish-after-service-readiness: ';
  const SERVER = path.join(__dirname, 'generate-finish-after-service-readiness__server', 'server.js');

  let binary;
  function ensureBuilt() {
    if (binary) return;
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'generate-finish-after-service-readiness-'));
    process.on('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
    const target = path.join(dir, 'kogen-setup');
    const built = cp.spawnSync('go', ['build', '-o', target, './cmd/kogen-setup'], { encoding: 'utf8' });
    assert.equal(built.status, 0, `go build ./cmd/kogen-setup: ${built.error || ''}\n${built.stdout}\n${built.stderr}`);
    binary = target;
  }

  function fresh(world) {
    if (!world.gf) {
      const root = fs.mkdtempSync(path.join(os.tmpdir(), 'gfsr-run-'));
      world.gf = {
        root,
        target: path.join(root, 'target'),
        log: path.join(root, 'commands.log'),
        pids: path.join(root, 'service.pid'),
        fifo: path.join(root, 'started'),
        menuServer: null,
        listeners: [],
        helper: null,
        raw: null,
        hits: { bystander: 0 },
      };
    }
    return world.gf;
  }

  function quote(text) {
    return "'" + text.split("'").join("'\\''") + "'";
  }

  function expand(gf, text) {
    return text
      .split('<log>').join(quote(gf.log))
      .split('<pids>').join(quote(gf.pids))
      .split('<fifo>').join(quote(gf.fifo))
      .split('<node>').join(quote(process.execPath))
      .split('<server>').join(quote(SERVER))
      .split('<port>').join(String(gf.port))
      .split('<bystander-port>').join(String(gf.bystanderPort));
  }

  function lines(text) {
    return text.split('\n').map((l) => l.trim()).filter(Boolean);
  }

  function readLog(gf) {
    return fs.existsSync(gf.log) ? lines(fs.readFileSync(gf.log, 'utf8')) : [];
  }

  function freePort() {
    return new Promise((resolve, reject) => {
      const probe = net.createServer();
      probe.on('error', reject);
      probe.listen(0, '127.0.0.1', () => {
        const { port } = probe.address();
        probe.close(() => resolve(port));
      });
    });
  }

  function listenOk(gf, port, counter) {
    return new Promise((resolve, reject) => {
      const server = http.createServer((req, res) => {
        if (counter) gf.hits[counter] += 1;
        res.setHeader('content-type', 'text/plain');
        res.end('ok');
      });
      server.on('error', reject);
      server.listen(port, '127.0.0.1', () => {
        gf.listeners.push(server);
        resolve(server.address().port);
      });
    });
  }

  function serveMenu(gf, commands, shape) {
    const four = lines(expand(gf, commands));
    assert.equal(four.length, 4, 'a recipe holds four commands, got ' + four.length);
    const body = shape === 'list'
      ? JSON.stringify(four)
      : JSON.stringify({ create: four[0], build: four[1], test: four[2], run: four[3] });
    assert.ok(shape === 'list' || shape === 'named', 'not one of list and named: ' + shape);
    const ready = gf.raw === null ? '' : ',"run_ready":' + expand(gf, gf.raw);
    const file = '{"starting_points":[{"name":"Local recipe","commands":' + body + ready + '}]}';
    return new Promise((resolve, reject) => {
      const server = http.createServer((req, res) => {
        if (!/^\/generators\/[a-z-]+\.json$/.test(req.url)) {
          res.statusCode = 404;
          res.end('not found');
          return;
        }
        res.setHeader('content-type', 'application/json');
        res.end(file);
      });
      server.on('error', reject);
      server.listen(0, '127.0.0.1', () => {
        gf.menuServer = server;
        gf.menu = `http://127.0.0.1:${server.address().port}/generators/`;
        resolve();
      });
    });
  }

  function runGenerate(gf, stack, app, signal) {
    assert.ok(gf.menu, 'no menu server was started');
    gf.appDir = path.join(gf.target, app);
    const home = path.join(gf.root, 'home');
    fs.mkdirSync(home, { recursive: true });
    const env = { PATH: process.env.PATH, HOME: home };
    if (signal) {
      const made = cp.spawnSync('mkfifo', [gf.fifo], { encoding: 'utf8' });
      assert.equal(made.status, 0, `mkfifo: ${made.error || ''}${made.stderr}`);
    }
    return new Promise((resolve, reject) => {
      const child = cp.spawn(binary, ['generate', '--menu', gf.menu, stack, app, gf.target], { cwd: gf.root, env });
      let stdout = '';
      child.stdout.on('data', (chunk) => { stdout += chunk; });
      child.stderr.resume();
      child.on('error', reject);
      child.on('close', (status) => {
        gf.run = { stdout, status };
        resolve();
      });
      if (signal) {
        gf.helper = cp.spawn('cat', [gf.fifo]);
        gf.helper.stdout.on('data', () => child.kill(signal));
      }
    });
  }

  function pidText(gf) {
    return fs.existsSync(gf.pids) ? fs.readFileSync(gf.pids, 'utf8').trim() : '';
  }

  function stateOf(pid) {
    const ps = cp.spawnSync('ps', ['-o', 'stat=', '-p', pid], { encoding: 'utf8' });
    return ps.stdout.trim();
  }

  function request(port) {
    return new Promise((resolve, reject) => {
      http.get({ host: '127.0.0.1', port, path: '/', agent: false }, (res) => {
        let body = '';
        res.on('data', (chunk) => { body += chunk; });
        res.on('end', () => resolve({ status: res.statusCode, body }));
      }).on('error', reject);
    });
  }

  After({ timeout: -1 }, function () {
    const gf = this.gf;
    if (!gf) return;
    const pid = pidText(gf);
    if (/^\d+$/.test(pid) && stateOf(pid) !== '') {
      try { process.kill(Number(pid), 'SIGKILL'); } catch (_) { }
    }
    if (gf.helper) gf.helper.kill('SIGKILL');
    for (const server of [gf.menuServer, ...gf.listeners]) {
      if (!server) continue;
      server.closeAllConnections();
      server.close();
    }
    fs.rmSync(gf.root, { recursive: true, force: true });
  });

  Given(P + 'kogen-setup is built', { timeout: -1 }, function () {
    ensureBuilt();
  });

  Given(P + 'a free loopback port is chosen', { timeout: -1 }, async function () {
    const gf = fresh(this);
    gf.port = await freePort();
  });

  Given(P + 'the recipe declares run_ready:', { timeout: -1 }, function (text) {
    fresh(this).raw = text.trim();
  });

  Given(P + 'a menu server serves a {word} recipe with commands:', { timeout: -1 }, function (shape, text) {
    return serveMenu(fresh(this), text, shape);
  });

  Given(P + 'an unrelated listener answers ok on that port', { timeout: -1 }, async function () {
    const gf = fresh(this);
    assert.ok(gf.port, 'no port was chosen');
    await listenOk(gf, gf.port, null);
  });

  Given(P + 'a bystander listener answers ok on another port', { timeout: -1 }, async function () {
    const gf = fresh(this);
    gf.bystanderPort = await listenOk(gf, 0, 'bystander');
  });

  When(P + 'generate runs with --menu for stack {string} and app {string}', { timeout: -1 }, function (stack, app) {
    return runGenerate(fresh(this), stack, app, null);
  });

  When(P + 'generate runs with --menu for stack {string} and app {string} and {word} is sent once the service process has started', { timeout: -1 }, function (stack, app, signal) {
    return runGenerate(fresh(this), stack, app, signal);
  });

  Then(P + 'the result is one JSON object reporting exit 0 and the generated app path', { timeout: -1 }, function () {
    checkSuccess(this.gf.run.stdout, this.gf.run.status, this.gf.appDir);
  });

  Then(P + 'the result is one JSON object with exit 1, a null path and an error naming {string}', { timeout: -1 }, function (mention) {
    checkFailure(this.gf.run.stdout, this.gf.run.status, expand(this.gf, mention));
  });

  Then(P + 'the process status and the single JSON result report exit {int} with no output path', { timeout: -1 }, function (code) {
    checkInterrupted(this.gf.run.stdout, this.gf.run.status, code);
  });

  Then(P + 'the commands that ran are exactly:', { timeout: -1 }, function (text) {
    checkLog(readLog(this.gf), lines(text));
  });

  Then(P + 'the {word} command did not run', { timeout: -1 }, function (name) {
    checkNotRun(readLog(this.gf), name);
  });

  Then(P + 'no command ran', { timeout: -1 }, function () {
    checkLog(readLog(this.gf), []);
  });

  Then(P + 'the target directory does not exist', { timeout: -1 }, function () {
    checkAbsent(fs.existsSync(this.gf.target), this.gf.target);
  });

  Then(P + 'the service process has ended', { timeout: -1 }, function () {
    const pid = pidText(this.gf);
    checkEnded(pid, /^\d+$/.test(pid) ? stateOf(pid) : '');
  });

  Then(P + 'the service was stopped before its own lifetime ended', { timeout: -1 }, function () {
    checkStopped(fs.existsSync(this.gf.pids + '.expired'));
  });

  Then(P + 'the loopback port is free', { timeout: -1 }, async function () {
    const port = this.gf.port;
    const error = await new Promise((resolve) => {
      const probe = net.createServer();
      probe.on('error', (e) => resolve(e.code));
      probe.listen(port, '127.0.0.1', () => probe.close(() => resolve(null)));
    });
    checkPortFree(error);
  });

  Then(P + 'the unrelated listener still answers ok', { timeout: -1 }, async function () {
    const answer = await request(this.gf.port);
    checkAnswers(answer.status, answer.body);
  });

  Then(P + 'the bystander listener received no request', { timeout: -1 }, function () {
    checkNoRequests(this.gf.hits.bystander);
  });

  Then(P + 'the Setup README documents the run_ready contract', { timeout: -1 }, function () {
    checkDocumented(fs.readFileSync('README.md', 'utf8'));
  });

  Then(P + 'every step and hook registration in this step file sets its own timeout of -1', { timeout: -1 }, function () {
    checkNoTimeLimits(fs.readFileSync(__filename, 'utf8'));
  });
}
