const assert = require('node:assert/strict');
const cp = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');

const DURATION_RE = /\b1(?:\.0+)?s\b|\b1 second\b/i;

function parseResult(stdout) {
  const value = JSON.parse(stdout);
  assert.ok(value !== null && typeof value === 'object' && !Array.isArray(value), 'stdout is not one JSON object: ' + stdout);
  assert.deepEqual(Object.keys(value).sort(), ['error', 'exit', 'path'], 'JSON keys differ: ' + stdout);
  return value;
}

function checkTimeoutFailure(run, address, targetExists, appExists) {
  assert.ok(!run.hung, `generate did not return after the 1s fetch time (hung past safety cap); stderr: ${run.stderr}`);
  assert.ok(run.elapsedMs >= 800, `generate returned too early (${run.elapsedMs}ms) before the 1s fetch time passed: ${run.stdout}`);
  assert.ok(run.status !== 0, `expected non-zero exit status, got ${run.status}; stdout: ${run.stdout}`);
  const value = parseResult(run.stdout);
  assert.equal(value.exit, run.status, `JSON exit ${value.exit} differs from process exit ${run.status}: ${run.stdout}`);
  assert.equal(value.path, null, 'expected null path on timeout: ' + run.stdout);
  assert.equal(typeof value.error, 'string', 'expected string error on timeout: ' + run.stdout);
  assert.ok(value.error.includes(address), `JSON error does not name address ${address}: ${run.stdout}`);
  assert.ok(DURATION_RE.test(value.error), `JSON error does not name the 1s time waited: ${run.stdout}`);
  assert.ok(run.stderr.includes(address), `stderr does not name address ${address}: ${run.stderr}`);
  assert.ok(DURATION_RE.test(run.stderr), `stderr does not name the 1s time waited: ${run.stderr}`);
  assert.ok(!appExists, 'app folder was created on timeout');
  assert.ok(!targetExists, 'target directory was created on timeout');
}

function checkSuccess(run, appDir, appIsDir) {
  assert.ok(!run.hung, `generate hung on a normal menu; stderr: ${run.stderr}`);
  assert.equal(run.status, 0, `expected exit 0, got ${run.status}; stdout: ${run.stdout}; stderr: ${run.stderr}`);
  const value = parseResult(run.stdout);
  assert.equal(value.exit, 0, 'JSON exit in ' + run.stdout);
  assert.equal(value.error, null, 'JSON error in ' + run.stdout);
  assert.equal(value.path, appDir, 'JSON path in ' + run.stdout);
  assert.ok(appIsDir, 'expected app directory to exist at ' + appDir);
}

if (require.main === module) {
  const addr = 'http://127.0.0.1:12345/generators/sample-stack.json';
  const app = '/t/target/my_app';
  const json = (exit, p, error) => JSON.stringify({ exit, path: p, error });
  const accepts = (fn) => { try { fn(); return true; } catch (_) { return false; } };
  const okTimeout = {
    hung: false,
    elapsedMs: 1020,
    status: 1,
    stdout: json(1, null, `fetch ${addr}: did not answer after 1s`) + '\n',
    stderr: `fetch ${addr}: did not answer after 1s\n`,
  };
  const okSuccess = {
    hung: false,
    elapsedMs: 80,
    status: 0,
    stdout: json(0, app, null) + '\n',
    stderr: '',
  };
  const okChecks = [
    () => checkTimeoutFailure(okTimeout, addr, false, false),
    () => checkSuccess(okSuccess, app, true),
  ];
  const badChecks = [
    () => checkTimeoutFailure({ ...okTimeout, hung: true }, addr, false, false),
    () => checkTimeoutFailure({ ...okTimeout, elapsedMs: 100 }, addr, false, false),
    () => checkTimeoutFailure({ ...okTimeout, status: 0, stdout: json(0, null, `fetch ${addr}: did not answer after 1s`) }, addr, false, false),
    () => checkTimeoutFailure({ ...okTimeout, stdout: json(1, app, `fetch ${addr}: did not answer after 1s`) }, addr, false, false),
    () => checkTimeoutFailure({ ...okTimeout, stdout: json(1, null, 'menu did not answer after 1s'), stderr: 'menu did not answer after 1s\n' }, addr, false, false),
    () => checkTimeoutFailure({ ...okTimeout, stdout: json(1, null, `fetch ${addr}: context deadline exceeded`), stderr: `fetch ${addr}: context deadline exceeded\n` }, addr, false, false),
    () => checkTimeoutFailure({ ...okTimeout, stderr: 'wrong\n' }, addr, false, false),
    () => checkTimeoutFailure(okTimeout, addr, false, true),
    () => checkTimeoutFailure(okTimeout, addr, true, false),
    () => checkSuccess({ ...okSuccess, hung: true }, app, true),
    () => checkSuccess({ ...okSuccess, status: 1, stdout: json(1, null, 'err') }, app, true),
    () => checkSuccess({ ...okSuccess, stdout: json(0, '/other', null) }, app, true),
    () => checkSuccess(okSuccess, app, false),
  ];
  const accepted = okChecks.every(accepts);
  const allRejected = badChecks.every((fn) => !accepts(fn));
  if (process.argv[2] === 'good') {
    console.log(accepted ? 'accepted' : 'rejected');
    process.exitCode = accepted ? 0 : 1;
  } else {
    console.log(allRejected ? 'rejected' : 'accepted');
    process.exitCode = allRejected ? 1 : 0;
  }
} else {
  const { Given, When, Then, After } = require('@cucumber/cucumber');
  const P = 'generate-gives-up-on-silent-menu: ';
  const STACK = 'sample-stack';
  const APP = 'my_app';
  const TIMEOUT_LITERAL = /\b30\s*\*\s*time\.Second\b|\btime\.Second\s*\*\s*30\b|\b30000\s*\*\s*time\.Millisecond\b/g;

  let cachedBinary = null;

  function ensureBuilt() {
    if (cachedBinary) return cachedBinary;
    const buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'generate-menu-timeout-build-'));
    process.on('exit', () => fs.rmSync(buildDir, { recursive: true, force: true }));
    const targetBin = path.join(buildDir, 'kogen-setup');
    const generateDir = path.resolve('generate');
    const replace = {};
    for (const entry of fs.readdirSync(generateDir)) {
      if (!entry.endsWith('.go') || entry.endsWith('_test.go')) continue;
      const srcPath = path.join(generateDir, entry);
      const src = fs.readFileSync(srcPath, 'utf8');
      if (TIMEOUT_LITERAL.test(src)) {
        TIMEOUT_LITERAL.lastIndex = 0;
        const patched = src.replace(TIMEOUT_LITERAL, '1 * time.Second');
        const dstPath = path.join(buildDir, entry);
        fs.writeFileSync(dstPath, patched, 'utf8');
        replace[srcPath] = dstPath;
      }
      TIMEOUT_LITERAL.lastIndex = 0;
    }
    const args = ['build'];
    if (Object.keys(replace).length > 0) {
      const overlayPath = path.join(buildDir, 'overlay.json');
      fs.writeFileSync(overlayPath, JSON.stringify({ Replace: replace }), 'utf8');
      args.push('-overlay', overlayPath);
    }
    args.push('-o', targetBin, './cmd/kogen-setup');
    const built = cp.spawnSync('go', args, { encoding: 'utf8' });
    assert.equal(built.status, 0, `go ${args.join(' ')}: ${built.error || ''}\n${built.stdout}\n${built.stderr}`);
    cachedBinary = targetBin;
    return cachedBinary;
  }

  function state(world) {
    if (!world.gsm) {
      const root = fs.mkdtempSync(path.join(os.tmpdir(), 'gsm-run-'));
      world.gsm = {
        root,
        target: path.join(root, 'target'),
        appDir: path.join(root, 'target', APP),
        server: null,
        menu: null,
        address: null,
        run: null,
      };
    }
    return world.gsm;
  }

  function startServer(world, handler) {
    const gsm = state(world);
    return new Promise((resolve, reject) => {
      const server = http.createServer(handler);
      server.on('error', reject);
      server.listen(0, '127.0.0.1', () => {
        gsm.server = server;
        gsm.menu = `http://127.0.0.1:${server.address().port}/generators/`;
        gsm.address = `${gsm.menu}${STACK}.json`;
        resolve();
      });
    });
  }

  After(function () {
    const gsm = this.gsm;
    if (!gsm) return;
    if (gsm.server) {
      gsm.server.closeAllConnections();
      gsm.server.close();
    }
    fs.rmSync(gsm.root, { recursive: true, force: true });
  });

  Given(P + 'a local menu server that accepts connections and never writes', function () {
    return startServer(this, () => {});
  });

  Given(P + 'a local menu server that sends headers and part of the body and then nothing', function () {
    return startServer(this, (req, res) => {
      res.writeHead(200, { 'content-type': 'application/json', 'content-length': '1000' });
      res.write('{"starting_points":[');
    });
  });

  Given(P + 'a local menu server that answers with a valid recipe', function () {
    const body = JSON.stringify({
      starting_points: [{ commands: ['mkdir {{app}}', 'true', 'true', 'true'] }],
    });
    return startServer(this, (req, res) => {
      if (req.url !== `/generators/${STACK}.json`) {
        res.statusCode = 404;
        res.end('not found');
        return;
      }
      res.setHeader('content-type', 'application/json');
      res.end(body);
    });
  });

  When(P + 'generate runs against that menu with an injected 1s fetch time', { timeout: 60000 }, function () {
    const gsm = state(this);
    const bin = ensureBuilt();
    const home = path.join(gsm.root, 'home');
    fs.mkdirSync(home, { recursive: true });
    const env = { PATH: process.env.PATH, HOME: home };
    return new Promise((resolve, reject) => {
      const started = Date.now();
      const child = cp.spawn(bin, ['generate', '--menu', gsm.menu, STACK, APP, gsm.target], { cwd: gsm.root, env });
      let stdout = '';
      let stderr = '';
      let hung = false;
      child.stdout.on('data', (chunk) => { stdout += chunk; });
      child.stderr.on('data', (chunk) => { stderr += chunk; });
      const cap = setTimeout(() => {
        hung = true;
        child.kill('SIGKILL');
      }, 5000);
      child.on('error', (err) => {
        clearTimeout(cap);
        reject(err);
      });
      child.on('close', (status) => {
        clearTimeout(cap);
        gsm.run = { status, stdout, stderr, elapsedMs: Date.now() - started, hung };
        resolve();
      });
    });
  });

  Then(P + 'generate exits non-zero, names the menu address and the time waited, and creates no app folder', function () {
    const gsm = state(this);
    checkTimeoutFailure(gsm.run, gsm.address, fs.existsSync(gsm.target), fs.existsSync(gsm.appDir));
  });

  Then(P + 'generate exits 0 and creates the app folder', function () {
    const gsm = state(this);
    const isDir = fs.existsSync(gsm.appDir) && fs.statSync(gsm.appDir).isDirectory();
    checkSuccess(gsm.run, gsm.appDir, isDir);
  });
}
