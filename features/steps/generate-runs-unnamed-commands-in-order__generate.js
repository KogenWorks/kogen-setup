const assert = require('node:assert/strict');
const cp = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const net = require('node:net');
const os = require('node:os');
const path = require('node:path');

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
  assert.equal(status, 0, 'process exit status; stdout ' + stdout);
}

function checkFailure(stdout, status, mention) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 1, 'exit in ' + stdout);
  assert.equal(value.path, null, 'path in ' + stdout);
  assert.equal(typeof value.error, 'string', 'error in ' + stdout);
  assert.ok(value.error.includes(mention), `error does not name ${mention}: ${stdout}`);
  assert.equal(status, 1, 'process exit status; stdout ' + stdout);
}

function checkLog(actual, expected) {
  assert.deepEqual(actual, expected, `recorded commands differ: got ${JSON.stringify(actual)}, want ${JSON.stringify(expected)}`);
}

function checkServerStopped(pidText, alive, expired, portErr) {
  assert.match(pidText, /^\d+$/, 'readiness server never recorded its pid: ' + JSON.stringify(pidText));
  assert.equal(alive, false, 'readiness server process is still alive: pid ' + pidText);
  assert.equal(expired, false, 'readiness server expired on its own instead of being stopped on readiness');
  assert.equal(portErr, null, 'loopback port is still in use: ' + portErr);
}

if (require.main === module) {
  const tmp = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'grucio-observer-')));
  const app = path.join(tmp, 'halcyon');
  const other = path.join(tmp, 'other');
  fs.mkdirSync(app);
  fs.mkdirSync(other);
  const accepts = (fn) => { try { fn(); return true; } catch (_) { return false; } };
  const json = (exit, p, error) => JSON.stringify({ exit, path: p, error });
  const expectedLog = [
    'fake-install hex phx_new --force in ' + tmp,
    'fake-create halcyon --no-html --no-assets --database sqlite3 --no-mailer in ' + tmp,
    'fake-deps get in ' + app,
  ];
  const okChecks = [
    () => checkSuccess(json(0, app, null), 0, app),
    () => checkFailure(json(1, null, 'app directory ' + app + ': no such file'), 1, app),
    () => checkLog(expectedLog, expectedLog.slice()),
    () => checkServerStopped('12345', false, false, null),
  ];
  const badChecks = [
    () => checkSuccess(json(1, null, 'failed'), 1, app),
    () => checkSuccess(json(0, other, null), 0, app),
    () => checkSuccess(json(0, app, 'err'), 0, app),
    () => checkSuccess(json(0, app, null), 1, app),
    () => checkFailure(json(0, null, app), 0, app),
    () => checkFailure(json(1, app, app), 1, app),
    () => checkFailure(json(1, null, 'other error'), 1, app),
    () => checkFailure(json(1, null, app), 2, app),
    () => checkLog(['fake-install hex phx_new --force --database sqlite3 --no-mailer in ' + tmp], expectedLog),
    () => checkLog(expectedLog.slice(0, 2), expectedLog),
    () => checkServerStopped('', false, false, null),
    () => checkServerStopped('12345', true, false, null),
    () => checkServerStopped('12345', false, true, null),
    () => checkServerStopped('12345', false, false, 'EADDRINUSE'),
  ];
  const accepted = okChecks.every(accepts);
  const allRejected = badChecks.every((fn) => !accepts(fn));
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
  const P = 'generate-runs-unnamed-commands-in-order: ';

  const FAKE_SHIM = `#!/bin/sh
name=$(basename "$0")
if [ "$#" -gt 0 ]; then
  printf '%s %s in %s\\n' "$name" "$*" "$(pwd -P)" >> "$FAKE_LOG_DIR/commands.log"
else
  printf '%s in %s\\n' "$name" "$(pwd -P)" >> "$FAKE_LOG_DIR/commands.log"
fi
if [ "$name" = fake-create ]; then
  mkdir -p "$1"
fi
exit 0
`;

  const READY_SERVER_JS = `const fs = require('node:fs');
const http = require('node:http');
const port = Number(process.argv[2]);
const pidFile = process.argv[3];
const expiredFile = process.argv[4];
fs.writeFileSync(pidFile, String(process.pid));
const server = http.createServer((req, res) => {
  res.writeHead(200, { 'content-type': 'text/plain' });
  res.end('ok');
});
server.listen(port, '127.0.0.1');
setTimeout(() => {
  fs.writeFileSync(expiredFile, 'expired\\n');
  server.close(() => process.exit(0));
}, 3000);
`;

  let binary;
  let toolsDir;
  const cleanupDirs = [];
  process.on('exit', () => {
    for (const d of cleanupDirs) fs.rmSync(d, { recursive: true, force: true });
  });

  function ensureBuilt() {
    if (binary) return;
    const dir = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'generate-runs-unnamed-commands-in-order-')));
    cleanupDirs.push(dir);
    const target = path.join(dir, 'kogen-setup');
    const built = cp.spawnSync('go', ['build', '-o', target, './cmd/kogen-setup'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(built.status, 0, `go build ./cmd/kogen-setup: ${built.error || ''}\n${built.stdout}\n${built.stderr}`);
    toolsDir = path.join(dir, 'fakebin');
    fs.mkdirSync(toolsDir);
    for (const tool of ['fake-install', 'fake-create', 'fake-deps', 'fake-build', 'fake-test', 'fake-run']) {
      fs.writeFileSync(path.join(toolsDir, tool), FAKE_SHIM, { mode: 0o755 });
    }
    binary = target;
  }

  function fresh(world) {
    if (!world.st) {
      const root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'grucio-run-')));
      cleanupDirs.push(root);
      world.st = { root, server: null, routes: {} };
    }
    return world.st;
  }

  function freePort() {
    return new Promise((resolve, reject) => {
      const srv = net.createServer();
      srv.on('error', reject);
      srv.listen(0, '127.0.0.1', () => {
        const port = srv.address().port;
        srv.close((err) => (err ? reject(err) : resolve(port)));
      });
    });
  }

  function checkPortFree(port) {
    return new Promise((resolve) => {
      const srv = net.createServer();
      srv.on('error', (err) => resolve(err.code || err.message));
      srv.listen(port, '127.0.0.1', () => {
        srv.close(() => resolve(null));
      });
    });
  }

  function isPidAlive(pid) {
    try {
      process.kill(pid, 0);
      return true;
    } catch (err) {
      return err.code === 'EPERM';
    }
  }

  function startMenuServer(world, routes) {
    const st = fresh(world);
    st.routes = routes;
    return new Promise((resolve, reject) => {
      const server = http.createServer((req, res) => {
        const body = st.routes[req.url];
        if (!body) {
          res.statusCode = 404;
          res.end('not found');
          return;
        }
        res.setHeader('content-type', 'application/json');
        res.end(JSON.stringify(body));
      });
      server.on('error', reject);
      server.listen(0, '127.0.0.1', () => {
        st.server = server;
        st.menu = `http://127.0.0.1:${server.address().port}/generators/`;
        resolve();
      });
    });
  }

  function runGenerate(st, stack, app, targetName, extraFlags) {
    const logDir = path.join(st.root, 'log-' + targetName);
    fs.mkdirSync(logDir, { recursive: true });
    const target = path.join(st.root, targetName);
    const appDir = path.join(target, app);
    const home = path.join(st.root, 'home-' + targetName);
    fs.mkdirSync(home, { recursive: true });
    const args = ['generate', '--menu', st.menu, stack, app, target];
    if (extraFlags && extraFlags.length > 0) {
      args.push('--', ...extraFlags);
    }
    const env = {
      PATH: toolsDir + path.delimiter + process.env.PATH,
      HOME: home,
      FAKE_LOG_DIR: logDir,
      GIT_CONFIG_GLOBAL: '/dev/null',
      GIT_CONFIG_NOSYSTEM: '1',
      GIT_CEILING_DIRECTORIES: st.root,
    };
    return new Promise((resolve, reject) => {
      const child = cp.spawn(binary, args, { cwd: st.root, env });
      let stdout = '';
      let stderr = '';
      child.stdout.on('data', (chunk) => { stdout += chunk; });
      child.stderr.on('data', (chunk) => { stderr += chunk; });
      child.on('error', reject);
      child.on('close', (status) => {
        const logFile = path.join(logDir, 'commands.log');
        const log = fs.existsSync(logFile) ? fs.readFileSync(logFile, 'utf8').split('\n').filter(Boolean) : [];
        resolve({ stdout, stderr, status, target, appDir, log });
      });
    });
  }

  After(async function () {
    if (this.st && this.st.server) {
      await new Promise((resolve) => this.st.server.close(resolve));
    }
  });

  Given(P + 'kogen-setup is built with stand-in generator commands on PATH', { timeout: 110000 }, function () {
    ensureBuilt();
  });

  Given(P + 'a local menu server serves {string} with four unnamed commands whose first does not create the app', function (stack) {
    return startMenuServer(this, {
      [`/generators/${stack}.json`]: {
        starting_points: [
          {
            commands: [
              'fake-install hex phx_new --force',
              'fake-create {{app}} --no-html --no-assets',
              'cd {{app}}',
              'fake-deps get',
            ],
          },
        ],
      },
    });
  });

  Given(P + 'a local menu server serves {string} with four unnamed commands that each enter the app folder themselves', function (stack) {
    return startMenuServer(this, {
      [`/generators/${stack}.json`]: {
        starting_points: [
          {
            commands: [
              'fake-create {{app}}',
              '(cd {{app}} && fake-build)',
              '(cd {{app}} && fake-test)',
              '(cd {{app}} && fake-run)',
            ],
          },
        ],
      },
    });
  });

  Given(P + 'a local menu server serves named recipes for {string} with run_ready and {string} without creating the app', async function (readyStack, missingStack) {
    const st = fresh(this);
    const port = await freePort();
    const serverScript = path.join(st.root, 'ready-server.js');
    const pidFile = path.join(st.root, 'ready.pid');
    const expiredFile = path.join(st.root, 'ready.expired');
    fs.writeFileSync(serverScript, READY_SERVER_JS);
    st.readyPort = port;
    st.pidFile = pidFile;
    st.expiredFile = expiredFile;
    st.readyStack = readyStack;
    st.missingStack = missingStack;
    const nodeBin = process.execPath;
    const runCmd = `fake-run && '${nodeBin}' '${serverScript}' ${port} '${pidFile}' '${expiredFile}'`;
    await startMenuServer(this, {
      [`/generators/${readyStack}.json`]: {
        starting_points: [
          {
            commands: {
              create: 'fake-create {{app}}',
              build: 'fake-build',
              test: 'fake-test',
              run: runCmd,
            },
            run_ready: {
              url: `http://127.0.0.1:${port}/`,
              body: 'ok',
            },
          },
        ],
      },
      [`/generators/${missingStack}.json`]: {
        starting_points: [
          {
            commands: {
              create: 'fake-install only',
              build: 'fake-build',
              test: 'fake-test',
              run: 'fake-run',
            },
          },
        ],
      },
    });
  });

  When(P + 'generate runs for stack {string} and app {string} with extra flags {string} {string} {string}', { timeout: 100000 }, async function (stack, app, f1, f2, f3) {
    const st = fresh(this);
    st.app = app;
    st.run = await runGenerate(st, stack, app, 'target', [f1, f2, f3]);
  });

  When(P + 'generate runs for stack {string} and app {string}', { timeout: 100000 }, async function (stack, app) {
    const st = fresh(this);
    st.app = app;
    st.run = await runGenerate(st, stack, app, 'target', []);
  });

  When(P + 'generate runs for both named recipes with app {string}', { timeout: 100000 }, async function (app) {
    const st = fresh(this);
    st.app = app;
    st.readyRun = await runGenerate(st, st.readyStack, app, 'target-ready', []);
    st.missingRun = await runGenerate(st, st.missingStack, app, 'target-missing', []);
  });

  Then(P + 'generate exits 0 and returns the app path', function () {
    checkSuccess(this.st.run.stdout, this.st.run.status, this.st.run.appDir);
  });

  Then(P + 'the recorded commands ran in order with the last inside the app folder and caller flags only on the creating command', function () {
    const target = fs.realpathSync(this.st.run.target);
    const appDir = fs.realpathSync(this.st.run.appDir);
    checkLog(this.st.run.log, [
      `fake-install hex phx_new --force in ${target}`,
      `fake-create ${this.st.app} --no-html --no-assets --database sqlite3 --no-mailer in ${target}`,
      `fake-deps get in ${appDir}`,
    ]);
  });

  Then(P + 'all four commands ran from the target folder in order', function () {
    const target = fs.realpathSync(this.st.run.target);
    const appDir = fs.realpathSync(this.st.run.appDir);
    checkLog(this.st.run.log, [
      `fake-create ${this.st.app} in ${target}`,
      `fake-build in ${appDir}`,
      `fake-test in ${appDir}`,
      `fake-run in ${appDir}`,
    ]);
    assert.ok(!fs.existsSync(path.join(appDir, 'Makefile')), 'unexpected Phoenix Makefile in non-Phoenix app');
    assert.ok(!fs.existsSync(path.join(appDir, '.git')), 'unexpected .git directory in non-Phoenix app');
  });

  Then(P + 'the ready named recipe exited 0 with build, test and run inside the app folder', function () {
    const r = this.st.readyRun;
    checkSuccess(r.stdout, r.status, r.appDir);
    const target = fs.realpathSync(r.target);
    const appDir = fs.realpathSync(r.appDir);
    checkLog(r.log, [
      `fake-create ${this.st.app} in ${target}`,
      `fake-build in ${appDir}`,
      `fake-test in ${appDir}`,
      `fake-run in ${appDir}`,
    ]);
  });

  Then(P + 'the readiness server was stopped after answering ready', async function () {
    const pidText = fs.existsSync(this.st.pidFile) ? fs.readFileSync(this.st.pidFile, 'utf8').trim() : '';
    const alive = /^\d+$/.test(pidText) ? isPidAlive(Number(pidText)) : false;
    const expired = fs.existsSync(this.st.expiredFile);
    const portErr = await checkPortFree(this.st.readyPort);
    checkServerStopped(pidText, alive, expired, portErr);
  });

  Then(P + 'the missing-directory run failed before build ran', function () {
    const r = this.st.missingRun;
    checkFailure(r.stdout, r.status, r.appDir);
    const target = fs.realpathSync(r.target);
    checkLog(r.log, [`fake-install only in ${target}`]);
  });
}
