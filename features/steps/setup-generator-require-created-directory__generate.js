const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');
const http = require('node:http');

const NO_DEADLINE = { timeout: -1 };

const DEADLINES = new RegExp(
  ['set' + 'Timeout', 'SIG' + 'KILL', '\\.ki' + 'll\\(', 'time' + 'out:\\s*(?!-1\\b)\\S'].join('|'),
);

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

function checkRejection(stdout, status, appDir) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 1, 'exit in ' + stdout);
  assert.equal(value.path, null, 'path in ' + stdout);
  assert.equal(typeof value.error, 'string', 'error in ' + stdout);
  assert.ok(value.error.includes(appDir), `error does not name ${appDir}: ${stdout}`);
  assert.equal(status, 1, 'process exit status');
}

function checkFailure(stdout, status, mention) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 1, 'exit in ' + stdout);
  assert.equal(value.path, null, 'path in ' + stdout);
  assert.equal(typeof value.error, 'string', 'error in ' + stdout);
  assert.ok(value.error.includes(mention), `error does not name ${mention}: ${stdout}`);
  assert.equal(status, 1, 'process exit status');
}

function checkLog(actual, expected) {
  assert.deepEqual(actual, expected, 'recorded commands differ');
}

function checkNoDeadlines(source) {
  const found = DEADLINES.exec(source);
  assert.equal(found, null, 'the driver sets a deadline: ' + (found && found[0]));
}

if (require.main === module) {
  const app = '/t/target/my_app';
  const accepts = (check) => { try { check(); return true; } catch (_) { return false; } };
  const okChecks = [
    () => checkSuccess(JSON.stringify({ exit: 0, path: app, error: null }), 0, app),
    () => checkRejection(JSON.stringify({ exit: 1, path: null, error: 'missing output directory: ' + app }), 1, app),
    () => checkFailure(JSON.stringify({ exit: 1, path: null, error: 'create: exit 7 exited 7' }), 1, 'exit 7'),
    () => checkLog(['create', 'build'], ['create', 'build']),
    () => checkNoDeadlines(fs.readFileSync(__filename, 'utf8')),
  ];
  const badChecks = [
    () => checkSuccess(JSON.stringify({ exit: 1, path: null, error: 'x' }), 1, app),
    () => checkSuccess(JSON.stringify({ exit: 0, path: '/t/other', error: null }), 0, app),
    () => checkSuccess(JSON.stringify({ exit: 0, path: app, error: null }), 1, app),
    () => checkRejection(JSON.stringify({ exit: 0, path: null, error: app }), 0, app),
    () => checkRejection(JSON.stringify({ exit: 1, path: app, error: app }), 1, app),
    () => checkRejection(JSON.stringify({ exit: 1, path: null, error: 'missing output directory' }), 1, app),
    () => checkRejection(JSON.stringify({ exit: 1, path: null, error: app }), 2, app),
    () => checkFailure(JSON.stringify({ exit: 1, path: null, error: 'create' }), 1, 'exit 7'),
    () => checkFailure(JSON.stringify({ exit: 1, path: app, error: 'exit 7' }), 1, 'exit 7'),
    () => checkLog(['create'], ['create', 'build']),
    () => checkLog(['create', 'build', 'test'], ['create', 'build']),
    () => checkNoDeadlines('set' + 'Timeout(() => {}, 1)'),
    () => checkNoDeadlines('child.ki' + 'll()'),
    () => checkNoDeadlines('step(text, { time' + 'out: 5000 }, fn)'),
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
  const P = 'setup-generator-require-created-directory: ';

  let binary;
  function ensureBuilt() {
    if (binary) return;
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'setup-generator-require-created-directory-'));
    process.on('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
    const target = path.join(dir, 'kogen-setup');
    const built = cp.spawnSync('go', ['build', '-o', target, './cmd/kogen-setup'], { encoding: 'utf8' });
    assert.equal(built.status, 0, `go build ./cmd/kogen-setup: ${built.error || ''}\n${built.stdout}\n${built.stderr}`);
    binary = target;
  }

  function fresh(world) {
    if (!world.sh) {
      const root = fs.mkdtempSync(path.join(os.tmpdir(), 'sgrcd-run-'));
      process.on('exit', () => fs.rmSync(root, { recursive: true, force: true }));
      world.sh = {
        root,
        server: null,
        target: path.join(root, 'target'),
        log: path.join(root, 'commands.log'),
      };
    }
    return world.sh;
  }

  function lines(text) {
    return text.split('\n').map((l) => l.trim()).filter(Boolean);
  }

  function serve(sh, commands) {
    const file = { starting_points: [{ name: 'Local recipe', commands }] };
    return new Promise((resolve, reject) => {
      const server = http.createServer((req, res) => {
        if (!/^\/generators\/[a-z-]+\.json$/.test(req.url)) {
          res.statusCode = 404;
          res.end('not found');
          return;
        }
        res.setHeader('content-type', 'application/json');
        res.end(JSON.stringify(file));
      });
      server.on('error', reject);
      server.listen(0, '127.0.0.1', () => {
        sh.server = server;
        sh.menu = `http://127.0.0.1:${server.address().port}/generators/`;
        resolve();
      });
    });
  }

  After(function () {
    if (this.sh && this.sh.server) this.sh.server.close();
  });

  Given(P + 'kogen-setup is built', NO_DEADLINE, function () {
    ensureBuilt();
  });

  Given(P + 'a menu server serves a {word} recipe with commands:', NO_DEADLINE, function (shape, text) {
    const sh = fresh(this);
    const commands = lines(text).map((l) => l.split('<log>').join(sh.log).split('<target>').join(sh.target));
    assert.equal(commands.length, 4, 'a recipe holds four commands, got ' + commands.length);
    if (shape === 'list') return serve(sh, commands);
    assert.equal(shape, 'named', 'not one of list and named: ' + shape);
    const [create, build, test, run] = commands;
    return serve(sh, { create, build, test, run });
  });

  When(P + 'generate runs with --menu for stack {string} and app {string}', NO_DEADLINE, function (stack, app) {
    const sh = fresh(this);
    assert.ok(sh.menu, 'no menu server was started');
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
      child.stdout.on('data', (chunk) => { stdout += chunk; });
      child.stderr.resume();
      child.on('error', reject);
      child.on('close', (status) => {
        sh.run = { stdout, status };
        resolve();
      });
    });
  });

  Then(P + 'the result is one JSON object with exit 1, a null path and an error naming the app directory', NO_DEADLINE, function () {
    checkRejection(this.sh.run.stdout, this.sh.run.status, this.sh.appDir);
  });

  Then(P + 'the result is one JSON object with exit 1, a null path and an error naming {string}', NO_DEADLINE, function (mention) {
    checkFailure(this.sh.run.stdout, this.sh.run.status, mention);
  });

  Then(P + 'the result is one JSON object reporting exit 0 and the generated app path', NO_DEADLINE, function () {
    checkSuccess(this.sh.run.stdout, this.sh.run.status, this.sh.appDir);
  });

  Then(P + 'the commands that ran are exactly:', NO_DEADLINE, function (text) {
    const ran = fs.existsSync(this.sh.log) ? lines(fs.readFileSync(this.sh.log, 'utf8')) : [];
    checkLog(ran, lines(text));
  });

  Then(P + 'no command ran', NO_DEADLINE, function () {
    checkLog(fs.existsSync(this.sh.log) ? lines(fs.readFileSync(this.sh.log, 'utf8')) : [], []);
  });

  Then(P + 'the app directory exists', NO_DEADLINE, function () {
    assert.ok(fs.statSync(this.sh.appDir, { throwIfNoEntry: false })?.isDirectory(), 'no directory at ' + this.sh.appDir);
  });

  Then(P + 'the app directory does not exist', NO_DEADLINE, function () {
    assert.ok(!fs.existsSync(this.sh.appDir), 'something exists at ' + this.sh.appDir);
  });

  Then(P + 'this driver sets no deadline on a scenario or a child process', NO_DEADLINE, function () {
    checkNoDeadlines(fs.readFileSync(__filename, 'utf8'));
  });
}
