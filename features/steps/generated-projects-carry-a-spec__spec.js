'use strict';
const assert = require('node:assert/strict');
const cp = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const net = require('node:net');
const os = require('node:os');
const path = require('node:path');

const P = 'generated-projects-carry-a-spec: ';
const ADDRESS = '127.0.0.1:8080';

const temporary = [];
process.on('exit', () => { for (const dir of temporary) fs.rmSync(dir, { recursive: true, force: true }); });

function tmp(prefix) {
  const dir = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'gpcs-' + prefix + '-')));
  temporary.push(dir);
  return dir;
}

function write(root, rel, content, mode = 0o644) {
  const file = path.join(root, rel);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, content);
  fs.chmodSync(file, mode);
}

const read = (root, rel) => fs.readFileSync(path.join(root, rel), 'utf8');

function tree(dir, prefix = '') {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    if (entry.name === '.git') return [];
    const rel = prefix + entry.name;
    return entry.isDirectory() ? tree(path.join(dir, entry.name), rel + '/') : [rel];
  });
}

// Every child runs asynchronously in its own process group, so that the servers of this
// process keep answering and nothing is left behind.
function run(command, args, options = {}) {
  return new Promise((resolve, reject) => {
    const child = cp.spawn(command, args, { cwd: options.cwd, env: options.env, detached: true, stdio: ['ignore', 'pipe', 'pipe'] });
    const kill = () => { try { process.kill(-child.pid, 'SIGKILL'); } catch (_) { /* already gone */ } };
    let stdout = '';
    let stderr = '';
    let timedOut = false;
    const timer = setTimeout(() => { timedOut = true; kill(); }, options.timeout || 60000);
    child.stdout.on('data', (chunk) => { stdout += chunk; });
    child.stderr.on('data', (chunk) => { stderr += chunk; });
    child.on('error', reject);
    child.on('exit', kill);
    child.on('close', (status) => { clearTimeout(timer); resolve({ status, stdout, stderr, timedOut }); });
  });
}

const show = (r) => `status ${r.status}, timed out ${r.timedOut}\n${r.stdout}${r.stderr}`;

function assertSpecProject(app, row, name) {
  for (const rel of ['spec/README.md', 'spec/app.feature', 'spec/check.sh', row.testFile]) {
    assert.ok(fs.existsSync(path.join(app, rel)), `${name}: ${rel} is missing`);
  }
  assert.ok(fs.statSync(path.join(app, 'spec/check.sh')).mode & 0o100, `${name}: spec/check.sh is not executable`);
  const readme = read(app, 'spec/README.md');
  for (const part of ['.feature', 'sh spec/check.sh', 'spec/app.feature', 'Quint']) {
    assert.ok(readme.includes(part), `${name}: spec/README.md does not say ${part}: ${readme}`);
  }
  const feature = read(app, 'spec/app.feature');
  assert.match(feature, /^Feature:/m, `${name}: spec/app.feature has no Feature: line`);
  assert.equal((feature.match(/^\s*Scenario:/gm) || []).length, 1, `${name}: spec/app.feature must hold one Scenario:`);
  assert.ok(!tree(app).some((f) => f.endsWith('.qnt')), `${name}: a Quint file was created`);
  const body = read(app, row.testFile);
  for (const rel of [row.testFile, 'spec/check.sh']) {
    assert.doesNotMatch(read(app, rel), /\{\{[a-z_]+\}\}/, `${name}: ${rel} has an unresolved placeholder`);
  }
  for (const part of row.mentions) assert.ok(body.includes(part), `${name}: ${row.testFile} does not mention ${part}:\n${body}`);
}

function checksOf(yaml) {
  const unquote = (v) => (v.startsWith("'") ? v.slice(1, -1).split("''").join("'") : v.startsWith('"') ? JSON.parse(v) : v);
  return [...yaml.matchAll(/- name: *(.+)\n\s+run: *(.+)/g)].map((m) => `${unquote(m[1])}=${unquote(m[2])}`);
}

function assertChecks(yaml, expected, name) {
  assert.deepEqual(checksOf(yaml), expected, `${name}: configured checks differ:\n${yaml}`);
}

if (require.main === module) {
  const row = { testFile: 'spec/test.txt', mentions: ['wanted'] };
  const good = () => {
    const app = tmp('control');
    write(app, 'spec/README.md', 'spec/app.feature, *.feature, sh spec/check.sh, Quint\n');
    write(app, 'spec/app.feature', 'Feature: x\n  Scenario: y\n');
    write(app, 'spec/check.sh', '#!/bin/sh\n', 0o755);
    write(app, row.testFile, 'wanted\n');
    return app;
  };
  const config = "  checks:\n    - name: spec\n      run: 'sh spec/check.sh'\n";
  const accepts = (check) => { try { check(); return true; } catch (_) { return false; } };
  const mutations = [
    (app) => fs.rmSync(path.join(app, 'spec/README.md')),
    (app) => fs.chmodSync(path.join(app, 'spec/check.sh'), 0o644),
    (app) => write(app, 'spec/app.feature', 'Feature: x\n'),
    (app) => write(app, 'spec/model.qnt', 'module m {}\n'),
    (app) => write(app, row.testFile, 'wanted {{module}}\n'),
    (app) => write(app, row.testFile, 'other\n'),
  ];
  const acceptedGood = accepts(() => assertSpecProject(good(), row, 'good')) && accepts(() => assertChecks(config, ['spec=sh spec/check.sh'], 'good'));
  const rejectedBad = mutations.every((mutate) => {
    const app = good();
    mutate(app);
    return !accepts(() => assertSpecProject(app, row, 'bad'));
  }) && !accepts(() => assertChecks(config, [], 'bad')) && !accepts(() => assertChecks(config, ['spec=./spec/check.sh'], 'bad'));
  if (process.argv[2] === 'good') {
    console.log(acceptedGood ? 'accepted' : 'rejected');
    process.exitCode = acceptedGood ? 0 : 1;
  } else {
    console.log(rejectedBad ? 'rejected' : 'accepted');
    process.exitCode = rejectedBad ? 1 : 0;
  }
} else {
  steps();
}

function steps() {
  const { Given, Then, After } = require('@cucumber/cucumber');

  let binary;
  async function build() {
    if (binary) return binary;
    const target = path.join(tmp('bin'), 'kogen-setup');
    const r = await run('go', ['build', '-o', target, './cmd/kogen-setup'], { cwd: process.cwd(), env: process.env, timeout: 100000 });
    assert.equal(r.status, 0, 'go build ./cmd/kogen-setup: ' + show(r));
    binary = target;
    return binary;
  }

  // Stand-ins record the command spec/check.sh runs; SPEC_EXIT makes it fail.
  let standIns;
  function recorders() {
    if (standIns) return standIns;
    standIns = tmp('standins');
    for (const tool of ['go', 'cargo', 'uv', 'mix', 'node']) {
      write(standIns, tool, `#!/bin/sh\necho "${tool} $* @ $(pwd -P)" >> "\${SPEC_LOG:-/dev/null}"\nexit \${SPEC_EXIT:-0}\n`, 0o755);
    }
    return standIns;
  }

  function serve(world, handler) {
    return new Promise((resolve) => {
      const server = http.createServer(handler);
      world.servers = (world.servers || []).concat(server);
      server.listen(0, '127.0.0.1', () => resolve(`http://127.0.0.1:${server.address().port}`));
    });
  }

  After(async function () {
    for (const server of this.servers || []) {
      server.closeAllConnections();
      await new Promise((resolve) => server.close(resolve));
    }
    this.servers = [];
  });

  // generate runs the built program against a local menu. seed holds the files the
  // stand-in generator creates.
  async function generate(world, stack, app, shape, seed = {}) {
    const root = tmp('gen');
    fs.mkdirSync(path.join(root, 'seed'));
    for (const [rel, content] of Object.entries(seed)) write(path.join(root, 'seed'), rel, content);
    const create = `mkdir -p {{app}} && cp -R '${path.join(root, 'seed')}/.' {{app}}`;
    const commands = shape === 'named' ? { create, build: 'true', test: 'true', run: 'true' } : [create, 'cd {{app}}', 'true'];
    const menu = await serve(world, (req, res) => {
      res.end(JSON.stringify({ starting_points: [{ commands }] }));
    });
    write(root, 'home/.gitconfig', '[user]\n name = Fixture\n email = fixture@example.invalid\n[commit]\n gpgsign = false\n');
    // Generation runs the real tools except mix, which make check calls for Phoenix.
    const only = tmp('mix');
    write(only, 'mix', '#!/bin/sh\nexit 0\n', 0o755);
    const env = { ...process.env, HOME: path.join(root, 'home'), GIT_CONFIG_GLOBAL: path.join(root, 'home/.gitconfig'), GIT_CONFIG_NOSYSTEM: '1', PATH: only + path.delimiter + process.env.PATH };
    for (const key of ['GIT_DIR', 'GIT_WORK_TREE', 'MAKEFLAGS', 'MFLAGS', 'MAKELEVEL', 'MIX_ENV', 'MIX_BUILD_PATH']) delete env[key];
    const r = await run(await build(), ['generate', '--menu', menu + '/generators/', stack, app, path.join(root, 'target')], { cwd: root, env });
    assert.equal(r.status, 0, `generate ${stack} ${app} (${shape}): ${show(r)}`);
    return path.join(root, 'target', app);
  }

  async function check(app, extra = {}, timeout = 60000, front = []) {
    const env = { ...process.env, ...extra };
    delete env.NODE_TEST_CONTEXT;
    env.PATH = [...front, path.dirname(process.execPath), process.env.PATH].join(path.delimiter);
    return run('sh', ['spec/check.sh'], { cwd: app, env, timeout });
  }

  async function passes(app, name, ...rest) {
    const r = await check(app, ...rest);
    assert.ok(r.status === 0 && !r.timedOut, `${name}: spec/check.sh should pass: ${show(r)}`);
  }

  async function fails(app, name, ...rest) {
    const r = await check(app, ...rest);
    assert.ok(r.status !== 0 && !r.timedOut, `${name}: spec/check.sh should fail promptly: ${show(r)}`);
    return r;
  }

  Given(P + 'kogen-setup is built', { timeout: 110000 }, async function () {
    await build();
  });

  function seedFor(layout, mixModule, app) {
    const seed = {};
    if (mixModule !== '-') seed['mix.exs'] = `defmodule ${mixModule}.MixProject do\nend\n`;
    const web = `lib/${app}_web/controllers/`;
    if (layout === 'page controller') {
      seed[web + 'page_controller.ex'] = '';
      seed[web + 'error_json.ex'] = '';
      seed[`lib/${app}.ex`] = '';
    }
    if (layout === 'error JSON controller') {
      seed[web + 'error_json.ex'] = '';
      seed[`lib/${app}.ex`] = '';
    }
    if (layout === 'plain Mix') seed[`lib/${app}.ex`] = '';
    return seed;
  }

  Then(P + 'named and unnamed recipes write these specs:', { timeout: 110000 }, async function (table) {
    this.projects = [];
    for (const h of table.hashes()) {
      const row = { testFile: h['test file'], mentions: h.mentions.split(' ; ') };
      for (const shape of ['named', 'unnamed']) {
        const name = `${h.stack} ${h.layout} ${shape}`;
        const app = await generate(this, h.stack, h.app, shape, seedFor(h.layout, h['mix.exs module'], h.app));
        assertSpecProject(app, row, name);
        const log = path.join(tmp('log'), 'commands.log');
        await passes(app, name, { SPEC_LOG: log }, 30000, [recorders()]);
        assert.deepEqual(fs.readFileSync(log, 'utf8').trim().split('\n'), [`${h.command} @ ${app}`], `${name}: command run by spec/check.sh`);
        this.projects.push({ name, app, stack: h.stack, shape });
      }
    }
  });

  Then(P + 'each of those checks needs the README, a Feature and Scenario line and a passing command, under any feature file name', { timeout: 110000 }, async function () {
    assert.ok(this.projects && this.projects.length, 'no generated project');
    for (const { name, app, shape } of this.projects) {
      if (shape !== 'unnamed') continue;
      const front = [recorders()];
      const readme = read(app, 'spec/README.md');
      const feature = read(app, 'spec/app.feature');
      write(app, 'spec/README.md', '');
      await fails(app, name + ' with an empty README', {}, 30000, front);
      write(app, 'spec/README.md', readme);
      write(app, 'spec/app.feature', '  Scenario: y\n');
      await fails(app, name + ' without a Feature: line', {}, 30000, front);
      write(app, 'spec/app.feature', 'Feature: x\n');
      await fails(app, name + ' without a Scenario: line', {}, 30000, front);
      write(app, 'spec/app.feature', feature);
      await fails(app, name + ' with a failing command', { SPEC_EXIT: '1' }, 30000, front);
      fs.rmSync(path.join(app, 'spec/app.feature'));
      write(app, 'spec/orders.feature', 'Feature: Orders\n    Scenario: Creates an order\n');
      await passes(app, name + ' with app.feature replaced', {}, 30000, front);
    }
  });

  Then(P + 'the unnamed Phoenix generation committed its spec', async function () {
    const phoenix = (this.projects || []).filter((p) => p.stack === 'elixir-phoenix-liveview' && p.shape === 'unnamed');
    assert.ok(phoenix.length, 'no unnamed Phoenix project');
    for (const { name, app } of phoenix) {
      const r = await run('git', ['ls-tree', '-r', '--name-only', 'HEAD'], { cwd: app, env: process.env });
      for (const rel of ['spec/README.md', 'spec/app.feature', 'spec/check.sh', 'spec/app_spec_test.exs']) {
        assert.ok(r.stdout.split('\n').includes(rel), `${name}: ${rel} is not in the initial commit: ${show(r)}`);
      }
    }
  });

  Then(P + 'these stacks get no spec directory: {string}', { timeout: 60000 }, async function (stacks) {
    for (const stack of stacks.split(', ')) {
      for (const shape of ['named', 'unnamed']) {
        const app = await generate(this, stack, 'probe', shape);
        assert.ok(!fs.existsSync(path.join(app, 'spec')), `${stack} ${shape}: has a spec directory`);
      }
    }
  });

  Given(P + 'a generated {string} project', { timeout: 110000 }, async function (stack) {
    this.app = await generate(this, stack, 'demo', 'unnamed');
  });

  function goModule(app, main) {
    write(app, 'go.mod', 'module example.com/demo\n\ngo 1.22\n');
    write(app, 'main.go', main);
  }

  async function freeAddress() {
    for (;;) {
      const port = 20000 + Math.floor(Math.random() * 20000);
      const free = await new Promise((resolve) => {
        const server = net.createServer();
        server.once('error', () => resolve(false));
        server.listen(port, '127.0.0.1', () => server.close(() => resolve(true)));
      });
      if (free) return `127.0.0.1:${port}`;
    }
  }

  const service = (address, body) => `package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(${JSON.stringify(body)})) })
	log.Fatal(http.ListenAndServe("${address}", nil))
}
`;

  Then(P + 'with the address moved to a free port its check passes only for its own starter answering {string}', { timeout: 110000 }, async function (body) {
    const app = this.app;
    const address = await freeAddress();
    let moved = 0;
    for (const rel of tree(path.join(app, 'spec'))) {
      const text = read(app, 'spec/' + rel);
      if (!text.includes(ADDRESS)) continue;
      fs.writeFileSync(path.join(app, 'spec', rel), text.split(ADDRESS).join(address));
      moved++;
    }
    assert.ok(moved, `the go-service check does not name ${ADDRESS}`);
    const env = { GOFLAGS: '', GOTOOLCHAIN: 'local' };
    goModule(app, service(address, body));
    await passes(app, 'starter', env);
    goModule(app, service(address, 'nope'));
    await fails(app, 'wrong body', env);
    goModule(app, 'package main\n\nfunc main() {}\n');
    await fails(app, 'starter that exits at once', env, 40000);
    goModule(app, service(address, body));
    const bystander = http.createServer((req, res) => res.end(body));
    this.servers = (this.servers || []).concat(bystander);
    const [host, port] = address.split(':');
    await new Promise((resolve, reject) => { bystander.once('error', reject); bystander.listen(Number(port), host, resolve); });
    await fails(app, 'occupied address', env);
  });

  const cli = (body) => `package main

import "os"

func main() {
	help := len(os.Args) > 1 && os.Args[1] == "--help"
	_ = help
	${body}
}
`;

  Then(P + 'its check passes only when the CLI and its --help exit 0 and print to standard output', { timeout: 110000 }, async function () {
    const env = { GOFLAGS: '', GOTOOLCHAIN: 'local' };
    goModule(this.app, cli('os.Stdout.WriteString("usage\\n")\n\tos.Stderr.WriteString("log\\n")'));
    await passes(this.app, 'stdout', env);
    goModule(this.app, cli('os.Stderr.WriteString("usage\\n")'));
    await fails(this.app, 'stderr only', env);
    goModule(this.app, cli('os.Stdout.WriteString("usage\\n")\n\tif help {\n\t\tos.Exit(1)\n\t}'));
    await fails(this.app, '--help exits 1', env);
  });

  const astro = (body) => `#!/usr/bin/env node
const fs = require('node:fs');
const path = require('node:path');
const args = process.argv.slice(2);
const i = args.findIndex((a) => a === '--outDir' || a.startsWith('--outDir='));
const out = i < 0 ? '' : path.resolve(args[i].includes('=') ? args[i].slice(9) : args[i + 1]);
if (args[0] !== 'build' || !process.env.ASTRO_TELEMETRY_DISABLED) process.exit(2);
if (!out.startsWith(path.resolve('.astro') + path.sep)) process.exit(3);
fs.mkdirSync(out, { recursive: true });
fs.writeFileSync(path.join(out, 'index.html'), ${JSON.stringify(body)});
fs.appendFileSync('built.log', out + '\\n');
`;

  // The installed command is reachable directly, through npx and through package.json scripts.
  function installed(app, tool, body, scripts) {
    write(app, 'node_modules/.bin/' + tool, body, 0o755);
    write(app, 'package.json', JSON.stringify({ name: 'demo', private: true, scripts }) + '\n');
  }

  async function astroRun(app, html, expect, name) {
    installed(app, 'astro', astro(html), { build: 'astro build' });
    fs.rmSync(path.join(app, 'built.log'), { force: true });
    await expect(app, name);
    assert.ok(fs.existsSync(path.join(app, 'built.log')), `${name}: the build did not reach index.html`);
    const out = read(app, 'built.log').trim().split('\n')[0];
    assert.ok(!fs.existsSync(out), `${name}: the temporary build directory ${out} was left behind`);
  }

  Then(P + 'its check accepts "Astro" in the built body and removes the temporary build', { timeout: 110000 }, async function () {
    await astroRun(this.app, '<html><head></head><body><h1>Astro</h1></body></html>', passes, 'Astro in body');
  });

  Then(P + 'its check rejects "Astro" found only in the built head', { timeout: 110000 }, async function () {
    await astroRun(this.app, '<html><head><title>Astro</title></head><body><p>x</p></body></html>', fails, 'Astro in head only');
  });

  const next = (mode, heading) => `#!/usr/bin/env node
const http = require('node:http');
const fs = require('node:fs');
const args = process.argv.slice(2);
if (!process.env.NEXT_TELEMETRY_DISABLED) process.exit(2);
fs.appendFileSync('next.log', args[0] + '\\n');
if (args[0] === 'build') {
  const mocked = Object.values(require(process.env.NEXT_FONT_GOOGLE_MOCKED_RESPONSES));
  if (!mocked.length || !mocked.every((css) => typeof css === 'string' && css)) process.exit(3);
  process.exit(0);
}
if (args[0] !== 'start' || ${JSON.stringify(mode)} === 'exit') process.exit(1);
const flag = args.findIndex((a) => a === '-p' || a === '--port');
const joined = args.find((a) => a.startsWith('--port='));
const port = flag >= 0 ? args[flag + 1] : joined ? joined.slice(7) : process.env.PORT;
http.createServer((req, res) => {
  res.writeHead(200, { 'content-type': 'text/html' });
  res.end('<html><body><h1>' + ${JSON.stringify(heading)} + '</h1></body></html>');
}).listen(Number(port), '127.0.0.1');
`;

  async function nextRun(app, mode, heading, expect, name) {
    installed(app, 'next', next(mode, heading), { build: 'next build', start: 'next start' });
    fs.rmSync(path.join(app, 'next.log'), { force: true });
    await expect(app, name, {}, 20000);
    assert.deepEqual(read(app, 'next.log').trim().split('\n'), ['build', 'start'], `${name}: next must be built and then started`);
  }

  Then(P + 'its check passes offline with mocked starter fonts and telemetry disabled', { timeout: 110000 }, async function () {
    await nextRun(this.app, 'serve', 'To get started', passes, 'starter page');
  });

  Then(P + 'its check fails on a page without "To get started"', { timeout: 110000 }, async function () {
    await nextRun(this.app, 'serve', 'Something else', fails, 'other page');
  });

  Then(P + 'its check fails promptly when the server exits early', { timeout: 110000 }, async function () {
    await nextRun(this.app, 'exit', '', fails, 'early exit');
  });

  Then(P + 'the Django and console script spec tests accept a working starter and reject a broken one', { timeout: 110000 }, async function () {
    const front = tmp('uv');
    write(front, 'uv', '#!/bin/sh\n[ "$1 $2 $3" = "run --locked python" ] || exit 9\nshift 3\nexec python3 "$@"\n', 0o755);
    const env = { PYTHONDONTWRITEBYTECODE: '1' };

    const wsgi = (status, body) => `def application(environ, start_response):\n    ok = environ["PATH_INFO"] == "/"\n    start_response("${status}" if ok else "404 Not Found", [("Content-Type", "text/plain")])\n    return [b"${body}"]\n`;
    const django = await generate(this, 'python-django', 'demo', 'unnamed', { 'site_settings/__init__.py': '', 'site_settings/wsgi.py': wsgi('200 OK', 'welcome') });
    // The WSGI packages are the one the starter holds and any the generated test names.
    const named = [...read(django, 'spec/test_spec.py').matchAll(/\b([A-Za-z_]\w*)\.wsgi\b/g)].map((m) => m[1]);
    for (const [label, ok, status, body] of [['root', true, '200 OK', 'welcome'], ['status 404', false, '404 Not Found', 'welcome'], ['empty body', false, '200 OK', '']]) {
      for (const pkg of new Set(['site_settings', ...named])) {
        write(django, pkg + '/__init__.py', '');
        write(django, pkg + '/wsgi.py', wsgi(status, body));
      }
      await (ok ? passes : fails)(django, `python-django: ${label}`, env, 30000, [front]);
    }

    const scripts = await generate(this, 'python-scripts-workers', 'demo', 'unnamed');
    write(scripts, 'pyproject.toml', '[project]\nname = "demo"\n\n[project.scripts]\ngpcs-demo = "gpcs_demo:main"\n');
    for (const [label, ok, line, code] of [['greeting', true, 'Hello from demo!', 0], ['other output', false, 'bye', 0], ['non-zero exit', false, 'Hello from demo!', 1]]) {
      write(scripts, 'gpcs_demo.py', `def main():\n    print("${line}")\n    raise SystemExit(${code})\n`);
      write(front, 'gpcs-demo', `#!/bin/sh\necho "${line}"\nexit ${code}\n`, 0o755);
      await (ok ? passes : fails)(scripts, `python-scripts-workers: ${label}`, env, 30000, [front]);
    }
  });

  // Init runs the built program on a fixture repository with the model stubbed on loopback.
  async function initFixture(world, files, executable = []) {
    const base = tmp('init');
    const repo = path.join(base, 'repo');
    const bin = path.join(base, 'bin');
    fs.mkdirSync(repo);
    fs.mkdirSync(path.join(base, 'cucumber'));
    write(base, 'home/.kogen/credentials/chatgpt.json', JSON.stringify({ client_id: 'oaiapp_fixture', access_token: 'fake-access', refresh_token: 'fake-refresh', expires_at: Math.floor(Date.now() / 1000) + 3600 }), 0o600);
    write(bin, 'node', '#!/bin/sh\n[ -n "$KOGEN_ACCEPTANCE_REPORT" ] && echo \'{}\' > "$KOGEN_ACCEPTANCE_REPORT"\nexit 0\n', 0o755);
    write(bin, 'npm', '#!/bin/sh\ncase "$1" in\nci|install) exit 0 ;;\nrun) exec sh spec/check.sh ;;\ntest) exec sh spec/check.sh ;;\nesac\nexit 3\n', 0o755);
    const env = { ...process.env };
    for (const key of Object.keys(env)) {
      if (key.startsWith('GIT_') || key.startsWith('KOGEN_') || key.startsWith('MAKE') || key === 'MFLAGS') delete env[key];
    }
    Object.assign(env, { HOME: path.join(base, 'home'), PATH: bin + path.delimiter + process.env.PATH, KOGEN_NODE: path.join(bin, 'node'), KOGEN_CUCUMBER: path.join(base, 'cucumber'), GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1' });
    const git = async (...args) => {
      const r = await run('git', args, { cwd: repo, env });
      assert.equal(r.status, 0, `git ${args.join(' ')}: ${show(r)}`);
      return r.stdout;
    };
    await git('init', '-q');
    await git('config', 'user.name', 'Fixture');
    await git('config', 'user.email', 'fixture@example.invalid');
    await git('config', 'commit.gpgsign', 'false');
    for (const [rel, content] of Object.entries(files)) write(repo, rel, content, executable.includes(rel) ? 0o755 : 0o644);
    await git('add', '-A');
    await git('commit', '-qm', 'fixture');

    let requests = 0;
    const url = await serve(world, (req, res) => {
      req.resume();
      req.on('end', () => {
        requests++;
        const item = { type: 'function_call', id: 'fc_1', call_id: 'call_1', name: 'submit_configuration', arguments: JSON.stringify({ setup: [], fix: [], checks: [], protect: [] }), status: 'completed' };
        const usage = { input_tokens: 100, input_tokens_details: { cached_tokens: 0 }, output_tokens: 20, output_tokens_details: { reasoning_tokens: 5 } };
        res.writeHead(200, { 'content-type': 'text/event-stream' });
        res.end(`data: ${JSON.stringify({ type: 'response.output_item.done', output_index: 0, item })}\n\ndata: ${JSON.stringify({ type: 'response.completed', response: { usage } })}\n\n`);
      });
    });
    const head = await git('rev-parse', 'HEAD');
    const r = await run(await build(), [repo], { cwd: base, env: { ...env, KOGEN_PROVIDER_URL: url } });
    assert.equal(r.status, 0, 'Init: ' + show(r));
    const result = JSON.parse(r.stdout);
    return { report: r.stderr, config: result.configuration.content, requests, unchanged: (await git('rev-parse', 'HEAD')) === head, status: await git('status', '--porcelain') };
  }

  const SHEBANG = { sh: '#!/bin/sh\n', none: '', 'env sh': '#!/usr/bin/env sh\n', bash: '#!/usr/bin/env bash\n[[ 1 == 1 ]] || exit 1\n', 'failing sh': '#!/bin/sh\necho broken >&2\nexit 1\n' };
  const RECIPE = '\tsh spec/check.sh\n';
  const WRAPPERS = {
    none: {},
    'Makefile targets spec and verify': { Makefile: 'all-verify:\n' + RECIPE + 'spec:\n' + RECIPE },
    'package.json script spec': { 'package.json': JSON.stringify({ name: 'fixture', scripts: { spec: 'sh spec/check.sh' } }) + '\n' },
    'package.json script test': { 'package.json': JSON.stringify({ name: 'fixture', scripts: { test: 'sh spec/check.sh' } }) + '\n' },
    'Makefile replay with a Quint model': { Makefile: 'spec:\n' + RECIPE, 'spec/model.qnt': 'module counter {}\n' },
  };

  Then(P + 'Init on a fresh repository tracking spec\\/README.md and spec\\/check.sh configures these checks:', { timeout: 115000 }, async function (table) {
    for (const h of table.hashes()) {
      const name = `${h.script} ${h.mode} ${h.wrapper}`;
      const body = SHEBANG[h.script] + (h.script === 'failing sh' || h.script === 'bash' ? '' : 'echo "1 passed"\n');
      const files = { 'spec/README.md': '# Specification\n', 'spec/check.sh': body, ...WRAPPERS[h.wrapper] };
      const r = await initFixture(this, files, h.mode === 'executable' ? ['spec/check.sh'] : []);
      assert.equal(r.requests, 1, `${name}: model requests`);
      assertChecks(r.config, h.checks === '-' ? [] : h.checks.split(' ; '), name + '\n' + r.report);
      if (h.script === 'failing sh') assert.ok(r.report.includes('spec (sh spec/check.sh) failed with status 1'), `${name}: report does not say it was left out:\n${r.report}`);
    }
  });

  async function established(world, checks, extra) {
    const config = 'version: 1\ncommands:\n  setup: []\n  fix: []\n  checks:' + checks + '\n';
    const files = { 'spec/README.md': '# Specification\n', 'spec/check.sh': '#!/bin/sh\necho "1 passed"\n', '.kogen/project.yaml': config, ...extra };
    const r = await initFixture(world, files);
    assert.equal(r.requests, 0, 'model requests');
    assert.ok(r.unchanged && r.status === '', 'Init wrote to an established repository: ' + r.status);
    return r;
  }

  Then(P + 'an established repository configuring {string} gets no detected-check note', { timeout: 60000 }, async function (command) {
    const r = await established(this, `\n    - name: spec\n      run: ${command}`, { Makefile: 'spec:\n' + RECIPE });
    assert.ok(!r.report.includes('detected check'), 'spurious note:\n' + r.report);
  });

  Then(P + 'an established repository not configuring it gets the note naming {string} and {string}', { timeout: 60000 }, async function (name, command) {
    const r = await established(this, ' []', {});
    const note = `Note: detected check ${name} (${command}) is not in the configured checks`;
    assert.ok(r.report.split('\n').includes(note), `missing ${note}:\n${r.report}`);
  });
}
