const assert = require('node:assert/strict');
const fs = require('node:fs');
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

function checkInterrupted(stdout, status, code) {
  const value = parseResult(stdout);
  assert.equal(value.exit, code, 'JSON exit in ' + stdout);
  assert.equal(status, code, 'process exit status; stdout ' + stdout);
  assert.equal(value.path, null, 'path in ' + stdout);
  assert.equal(typeof value.error, 'string', 'error in ' + stdout);
}

function checkOrdinaryFailure(stdout, status, mention) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 1, 'JSON exit in ' + stdout);
  assert.equal(status, 1, 'process exit status; stdout ' + stdout);
  assert.equal(value.path, null, 'path in ' + stdout);
  assert.equal(typeof value.error, 'string', 'error in ' + stdout);
  assert.ok(value.error.includes(mention), `error does not name ${mention}: ${stdout}`);
}

function checkNotCreated(exists, target) {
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
  const accepts = (check) => { try { check(); return true; } catch (_) { return false; } };
  const json = (exit, p, error) => JSON.stringify({ exit, path: p, error });
  const limit = 'time' + 'out';
  const timer = 'set' + 'Timeout';
  const okRegistrations = ['Given("a", { timeout: -1 }, async function () {});', 'After({ timeout: -1 }, async function () {});'].join('\n');
  const okChecks = [
    () => checkInterrupted(json(130, null, 'interrupted by SIGINT'), 130, 130),
    () => checkInterrupted(json(143, null, 'interrupted by SIGTERM'), 143, 143),
    () => checkOrdinaryFailure(json(1, null, 'fetch http://x/y.json: 500 Internal Server Error'), 1, '500'),
    () => checkNotCreated(false, '/t'),
    () => checkNoTimeLimits(okRegistrations),
  ];
  const badChecks = [
    () => checkInterrupted(json(1, null, 'fetch x: context canceled'), 1, 130),
    () => checkInterrupted(json(130, null, 'interrupted by SIGINT'), 1, 130),
    () => checkInterrupted(json(130, null, 'interrupted by SIGINT'), 130, 143),
    () => checkInterrupted(json(130, '/t/app', 'interrupted by SIGINT'), 130, 130),
    () => checkInterrupted(json(130, null, null), 130, 130),
    () => checkOrdinaryFailure(json(130, null, 'interrupted by SIGINT'), 130, '500'),
    () => checkOrdinaryFailure(json(1, null, 'fetch x: 500'), 0, '500'),
    () => checkOrdinaryFailure(json(1, '/t/app', 'fetch x: 500'), 1, '500'),
    () => checkOrdinaryFailure(json(1, null, 'fetch x: 404'), 1, '500'),
    () => checkNotCreated(true, '/t'),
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
  const P = 'setup-generator-interrupt-during-fetch: ';
  const STACK = 'demo';
  const APP = 'my_app';
  const CHUNK = ' '.repeat(1024 * 1024);
  const CHUNKS = 32;

  let binary;
  function ensureBuilt() {
    if (binary) return;
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'setup-generator-interrupt-during-fetch-'));
    process.on('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
    const target = path.join(dir, 'kogen-setup');
    const built = cp.spawnSync('go', ['build', '-o', target, './cmd/kogen-setup'], { encoding: 'utf8' });
    assert.equal(built.status, 0, `go build ./cmd/kogen-setup: ${built.error || ''}\n${built.stdout}\n${built.stderr}`);
    binary = target;
  }

  function fresh(world) {
    if (!world.sgif) {
      const root = fs.mkdtempSync(path.join(os.tmpdir(), 'sgif-run-'));
      const events = {};
      const sg = { root, events, server: null, helper: null };
      for (const name of ['accepted', 'sent', 'started']) events[name] = new Promise((resolve) => { sg[name] = resolve; });
      world.sgif = sg;
    }
    return world.sgif;
  }

  function serve(world, handler) {
    const sg = fresh(world);
    return new Promise((resolve, reject) => {
      const server = http.createServer((req, res) => handler(req, res, sg));
      server.on('error', reject);
      server.listen(0, '127.0.0.1', () => {
        sg.server = server;
        sg.menu = `http://127.0.0.1:${server.address().port}/generators/`;
        resolve();
      });
    });
  }

  function runGenerate(world, signal, event) {
    const sg = fresh(world);
    assert.ok(sg.menu, 'no menu server was started');
    sg.target = path.join(sg.root, 'target');
    const home = path.join(sg.root, 'home');
    fs.mkdirSync(home, { recursive: true });
    const env = { PATH: process.env.PATH, HOME: home };
    return new Promise((resolve, reject) => {
      const child = cp.spawn(binary, ['generate', '--menu', sg.menu, STACK, APP, sg.target], { cwd: sg.root, env });
      let stdout = '';
      child.stdout.on('data', (chunk) => { stdout += chunk; });
      child.stderr.resume();
      child.on('error', reject);
      child.on('close', (status, killedBy) => {
        sg.run = { stdout, status, killedBy };
        resolve();
      });
      if (signal) sg.events[event].then(() => child.kill(signal));
    });
  }

  After({ timeout: -1 }, function () {
    const sg = this.sgif;
    if (!sg) return;
    if (sg.helper) sg.helper.kill('SIGKILL');
    if (sg.server) {
      sg.server.closeAllConnections();
      sg.server.close();
    }
    fs.rmSync(sg.root, { recursive: true, force: true });
  });

  Given(P + 'kogen-setup is built', { timeout: -1 }, function () {
    ensureBuilt();
  });

  Given(P + 'a menu server accepts the request and withholds the response headers', { timeout: -1 }, function () {
    return serve(this, (req, res, sg) => { sg.accepted(); });
  });

  Given(P + 'a menu server sends the response headers and the first part of the body and then withholds the rest', { timeout: -1 }, function () {
    return serve(this, async (req, res, sg) => {
      res.writeHead(200, { 'content-type': 'application/json' });
      for (let i = 0; i < CHUNKS && !res.destroyed; i++) await new Promise((resolve) => res.write(CHUNK, resolve));
      sg.sent();
    });
  });

  Given(P + 'a menu server answers with status {int} and the body {string}', { timeout: -1 }, function (status, body) {
    return serve(this, (req, res) => {
      res.statusCode = status;
      res.setHeader('content-type', 'application/json');
      res.end(body);
    });
  });

  Given(P + 'a menu server sends part of the body and closes the connection', { timeout: -1 }, function () {
    return serve(this, (req, res) => {
      res.writeHead(200, { 'content-type': 'application/json', 'content-length': '1000' });
      res.write('{"starting_points":[', () => res.destroy());
    });
  });

  Given(P + 'a menu server serves a create command that signals when it starts and then keeps running', { timeout: -1 }, function () {
    const sg = fresh(this);
    const fifo = path.join(sg.root, 'started');
    const made = cp.spawnSync('mkfifo', [fifo], { encoding: 'utf8' });
    assert.equal(made.status, 0, `mkfifo: ${made.error || ''}${made.stderr}`);
    sg.helper = cp.spawn('cat', [fifo]);
    sg.helper.stdout.on('data', () => sg.started());
    const file = { starting_points: [{ commands: { create: `echo started > '${fifo}'; exec tail -f /dev/null`, build: 'true', test: 'true', run: 'true' } }] };
    return serve(this, (req, res) => {
      res.setHeader('content-type', 'application/json');
      res.end(JSON.stringify(file));
    });
  });

  When(P + 'generate runs', { timeout: -1 }, function () {
    return runGenerate(this, null, null);
  });

  When(P + 'generate runs and {word} is sent once the server has accepted the request', { timeout: -1 }, function (signal) {
    return runGenerate(this, signal, 'accepted');
  });

  When(P + 'generate runs and {word} is sent once the server has sent the first part of the body', { timeout: -1 }, function (signal) {
    return runGenerate(this, signal, 'sent');
  });

  When(P + 'generate runs and {word} is sent once the create command has started', { timeout: -1 }, function (signal) {
    return runGenerate(this, signal, 'started');
  });

  When(P + 'the existing generate, cmd and contract Go tests run', { timeout: -1 }, function () {
    this.sgifGoTest = cp.spawnSync('go', ['test', '-count=1', './generate', './cmd/kogen-setup', './contract'], { encoding: 'utf8', env: { ...process.env, GOFLAGS: '-trimpath' } });
  });

  Then(P + 'the process status and the single JSON result report exit {int} with no output path', { timeout: -1 }, function (code) {
    checkInterrupted(this.sgif.run.stdout, this.sgif.run.status, code);
  });

  Then(P + 'the process status and the single JSON result report exit 1 with an error naming {string}', { timeout: -1 }, function (mention) {
    checkOrdinaryFailure(this.sgif.run.stdout, this.sgif.run.status, mention);
  });

  Then(P + 'no target directory was created', { timeout: -1 }, function () {
    checkNotCreated(fs.existsSync(this.sgif.target), this.sgif.target);
  });

  Then(P + 'the Go tests pass', { timeout: -1 }, function () {
    assert.equal(this.sgifGoTest.status, 0, `go test ./generate ./cmd/kogen-setup ./contract: ${this.sgifGoTest.error || ''}\n${this.sgifGoTest.stdout}\n${this.sgifGoTest.stderr}`);
  });

  Then(P + 'every step and hook registration in this step file sets its own timeout of -1', { timeout: -1 }, function () {
    checkNoTimeLimits(fs.readFileSync(__filename, 'utf8'));
  });
}
