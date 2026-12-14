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

function checkSuccess(stdout, status, appDir) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 0, 'exit in ' + stdout);
  assert.equal(value.error, null, 'error in ' + stdout);
  assert.equal(typeof value.path, 'string', 'path in ' + stdout);
  assert.equal(fs.realpathSync(value.path), fs.realpathSync(appDir), 'path in ' + stdout);
  assert.equal(status, 0, 'process exit status');
}

function checkFailure(stdout, status, error) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 1, 'exit in ' + stdout);
  assert.equal(value.path, null, 'path in ' + stdout);
  assert.equal(value.error, error, 'error in ' + stdout);
  assert.equal(status, 1, 'process exit status');
}

function checkMarker(appDir) {
  const file = path.join(appDir, 'ran.marker');
  assert.ok(fs.existsSync(file), 'the run command did not run: no ' + file);
  assert.equal(fs.readFileSync(file, 'utf8'), 'ran\n', 'marker content');
}

function checkNoTarget(target) {
  assert.ok(!fs.existsSync(target), 'the target directory exists: ' + target);
}

if (require.main === module) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'sgnrr-observer-'));
  fs.mkdirSync(path.join(tmp, 'other'));
  fs.mkdirSync(path.join(tmp, 'target'));
  fs.writeFileSync(path.join(tmp, 'ran.marker'), 'ran\n');
  fs.writeFileSync(path.join(tmp, 'other', 'ran.marker'), 'x\n');
  const accepts = (check) => { try { check(); return true; } catch (_) { return false; } };
  const okChecks = [
    () => checkSuccess(JSON.stringify({ exit: 0, path: tmp, error: null }), 0, tmp),
    () => checkFailure(JSON.stringify({ exit: 1, path: null, error: 'invalid run_ready' }), 1, 'invalid run_ready'),
    () => checkFailure(JSON.stringify({ exit: 1, path: null, error: 'invalid run_ready url' }), 1, 'invalid run_ready url'),
    () => checkMarker(tmp),
    () => checkNoTarget(path.join(tmp, 'missing')),
  ];
  const badChecks = [
    () => checkSuccess(JSON.stringify({ exit: 1, path: null, error: 'invalid run_ready' }), 1, tmp),
    () => checkSuccess(JSON.stringify({ exit: 0, path: tmp + '/other', error: null }), 0, tmp),
    () => checkSuccess(JSON.stringify({ exit: 0, path: tmp, error: null }), 1, tmp),
    () => checkFailure(JSON.stringify({ exit: 0, path: null, error: 'invalid run_ready' }), 0, 'invalid run_ready'),
    () => checkFailure(JSON.stringify({ exit: 1, path: tmp, error: 'invalid run_ready' }), 1, 'invalid run_ready'),
    () => checkFailure(JSON.stringify({ exit: 1, path: null, error: 'invalid run_ready' }), 1, 'invalid run_ready url'),
    () => checkFailure(JSON.stringify({ exit: 1, path: null, error: 'invalid run_ready url' }), 1, 'invalid run_ready'),
    () => checkFailure(JSON.stringify({ exit: 1, path: null, error: 'invalid run_ready' }), 0, 'invalid run_ready'),
    () => checkMarker(path.join(tmp, 'other')),
    () => checkMarker(path.join(tmp, 'missing')),
    () => checkNoTarget(path.join(tmp, 'target')),
  ];
  const accepted = okChecks.every(accepts);
  const allRejected = badChecks.every((check) => !accepts(check));
  fs.rmSync(tmp, { recursive: true, force: true });
  if (process.argv[2] === 'good') {
    console.log(accepted ? 'accepted' : 'rejected');
    process.exitCode = accepted ? 0 : 1;
  } else {
    console.log(allRejected ? 'rejected' : 'accepted');
    process.exitCode = allRejected ? 1 : 0;
  }
} else {
  const { Given, When, Then, After } = require('@cucumber/cucumber');
  const P = 'setup-generate-null-run-ready: ';

  const NAMED = { create: 'mkdir {{app}}', build: 'true', test: 'true', run: 'echo ran > ran.marker' };
  const FOUR = ['mkdir {{app}}', 'cd {{app}} && true', 'cd {{app}} && true', 'cd {{app}} && echo ran > ran.marker'];

  const cleanup = [];
  process.on('exit', () => {
    for (const dir of cleanup) fs.rmSync(dir, { recursive: true, force: true });
  });

  let binary;
  function ensureBuilt() {
    if (binary) return;
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'setup-generate-null-run-ready-'));
    cleanup.push(dir);
    const target = path.join(dir, 'kogen-setup');
    const built = cp.spawnSync('go', ['build', '-o', target, './cmd/kogen-setup'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(built.status, 0, `go build ./cmd/kogen-setup: ${built.error || ''}\n${built.stdout}\n${built.stderr}`);
    binary = target;
  }

  function fresh(world) {
    if (!world.sh) {
      const root = fs.mkdtempSync(path.join(os.tmpdir(), 'sgnrr-run-'));
      cleanup.push(root);
      world.sh = { root, server: null };
    }
    return world.sh;
  }

  After(function () {
    if (this.sh && this.sh.server) this.sh.server.close();
  });

  Given(P + 'kogen-setup is built', { timeout: 110000 }, function () {
    ensureBuilt();
  });

  Given(P + 'a menu server serves a {word} recipe whose run_ready is:', function (form, declaration) {
    const sh = fresh(this);
    assert.ok(form === 'named' || form === 'four-string', 'not named or four-string: ' + form);
    const commands = form === 'named' ? JSON.stringify(NAMED) : JSON.stringify(FOUR);
    const text = declaration.trim();
    const entry = text === 'omitted' ? `{"commands":${commands}}` : `{"commands":${commands},"run_ready":${text}}`;
    const body = `{"starting_points":[${entry}]}`;
    return new Promise((resolve, reject) => {
      const server = http.createServer((req, res) => {
        if (req.url !== '/generators/demo.json') {
          res.statusCode = 404;
          res.end('not found');
          return;
        }
        res.setHeader('content-type', 'application/json');
        res.end(body);
      });
      server.on('error', reject);
      server.listen(0, '127.0.0.1', () => {
        sh.server = server;
        sh.menu = `http://127.0.0.1:${server.address().port}/generators/`;
        resolve();
      });
    });
  });

  When(P + 'generate runs with --menu for stack {string} and app {string}', { timeout: 100000 }, function (stack, app) {
    const sh = fresh(this);
    assert.ok(sh.menu, 'no menu server was started');
    sh.target = path.join(sh.root, 'target');
    sh.appDir = path.join(sh.target, app);
    const env = {
      PATH: process.env.PATH,
      HOME: path.join(sh.root, 'home'),
      GIT_CONFIG_GLOBAL: '/dev/null',
      GIT_CONFIG_NOSYSTEM: '1',
    };
    fs.mkdirSync(env.HOME, { recursive: true });
    return new Promise((resolve, reject) => {
      const child = cp.spawn(binary, ['generate', '--menu', sh.menu, stack, app, sh.target], { cwd: sh.root, env });
      let stdout = '';
      const timer = setTimeout(() => child.kill('SIGKILL'), 90000);
      child.stdout.on('data', (chunk) => { stdout += chunk; });
      child.stderr.resume();
      child.on('error', reject);
      child.on('close', (status) => {
        clearTimeout(timer);
        sh.run = { stdout, status };
        resolve();
      });
    });
  });

  Then(P + 'the result is one JSON object reporting exit 0 and the generated app path', function () {
    checkSuccess(this.sh.run.stdout, this.sh.run.status, this.sh.appDir);
  });

  Then(P + 'the run command ran in the generated app', function () {
    checkMarker(this.sh.appDir);
  });

  Then(P + 'the result is one JSON object with exit 1, a null path and the error {string}', function (error) {
    checkFailure(this.sh.run.stdout, this.sh.run.status, error);
  });

  Then(P + 'no target directory was created', function () {
    checkNoTarget(this.sh.target);
  });
}
