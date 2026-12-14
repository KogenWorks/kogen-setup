const assert = require('node:assert/strict');
const cp = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');

function checkResult(stdout, status, appDir) {
  const value = JSON.parse(stdout);
  assert.ok(value !== null && typeof value === 'object' && !Array.isArray(value), 'stdout is not one JSON object: ' + stdout);
  assert.deepEqual(Object.keys(value).sort(), ['error', 'exit', 'path'], 'JSON keys differ: ' + stdout);
  assert.equal(value.exit, 0, 'exit in ' + stdout);
  assert.equal(value.error, null, 'error in ' + stdout);
  assert.equal(value.path, appDir, 'path in ' + stdout);
  assert.equal(status, 0, 'process exit status; stdout ' + stdout);
}

function checkRequests(actual, expected) {
  assert.deepEqual(actual, expected, 'request paths received by the menu server');
}

if (require.main === module) {
  const accepts = (check) => { try { check(); return true; } catch (_) { return false; } };
  const json = (exit, p, error) => JSON.stringify({ exit, path: p, error });
  const good = [
    () => checkResult(json(0, '/t/demo', null), 0, '/t/demo'),
    () => checkRequests(['/generators/go-cli.json'], ['/generators/go-cli.json']),
  ];
  const bad = [
    () => checkResult(json(1, null, 'fetch'), 1, '/t/demo'),
    () => checkResult(json(0, '/t/other', null), 0, '/t/demo'),
    () => checkResult(json(0, '/t/demo', 'x'), 0, '/t/demo'),
    () => checkResult(json(0, '/t/demo', null), 1, '/t/demo'),
    () => checkResult('{"exit":0,"path":"/t/demo","error":null,"extra":1}', 0, '/t/demo'),
    () => checkRequests(['/generatorsgo-cli.json'], ['/generators/go-cli.json']),
    () => checkRequests(['/generators//go-cli.json'], ['/generators/go-cli.json']),
    () => checkRequests([], ['/generators/go-cli.json']),
    () => checkRequests(['/generators/go-cli.json', '/generators/go-cli.json'], ['/generators/go-cli.json']),
  ];
  const mode = process.argv[2];
  if (mode === 'good') {
    if (!good.every(accepts)) { console.log('wrongly rejected'); process.exit(1); }
    console.log('accepted');
  } else if (mode === 'bad') {
    if (bad.some(accepts)) { console.log('wrongly accepted'); process.exit(0); }
    console.log('rejected');
    process.exit(1);
  } else {
    console.log('usage: good|bad');
    process.exit(2);
  }
} else {
  const { Given, When, Then, After } = require('@cucumber/cucumber');
  const world = {};

  Given('setup-generate-menu-url-trailing-slash: kogen-setup is built', { timeout: -1 }, async function () {
    if (!world.binary) {
      const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'setup-generate-menu-url-trailing-slash-'));
      const target = path.join(dir, 'kogen-setup');
      const built = cp.spawnSync('go', ['build', '-o', target, './cmd/kogen-setup'], { encoding: 'utf8' });
      assert.equal(built.status, 0, `go build ./cmd/kogen-setup: ${built.error || ''}\n${built.stdout}\n${built.stderr}`);
      world.binary = target;
    }
  });

  When('setup-generate-menu-url-trailing-slash: generate runs with the menu prefix {string} for stack {string} and app {string}', { timeout: -1 }, async function (prefix, stack, app) {
    const requests = [];
    const server = http.createServer((req, res) => {
      requests.push(req.url);
      if (req.url !== '/generators/' + stack + '.json') {
        res.statusCode = 404;
        res.end('not found');
        return;
      }
      res.setHeader('content-type', 'application/json');
      res.end(JSON.stringify({ starting_points: [{ commands: ['mkdir ' + app, 'true', 'true', 'true'] }] }));
    });
    await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
    this.server = server;
    this.requests = requests;
    const root = fs.mkdtempSync(path.join(os.tmpdir(), 'setup-generate-menu-url-trailing-slash-run-'));
    this.root = root;
    this.target = path.join(root, 'target');
    this.app = app;
    const menu = 'http://127.0.0.1:' + server.address().port + prefix;
    this.result = await new Promise((resolve) => {
      const child = cp.spawn(world.binary, ['generate', '-menu', menu, stack, app, this.target], { cwd: root, env: process.env });
      let stdout = '';
      child.stdout.on('data', (chunk) => { stdout += chunk; });
      child.stderr.resume();
      child.on('close', (status) => resolve({ stdout, status }));
    });
  });

  Then('setup-generate-menu-url-trailing-slash: the result is one JSON object reporting exit 0 and the generated app path', { timeout: -1 }, async function () {
    checkResult(this.result.stdout, this.result.status, path.join(this.target, this.app));
  });

  Then('setup-generate-menu-url-trailing-slash: the menu server received exactly one request, for the path {string}', { timeout: -1 }, async function (expected) {
    checkRequests(this.requests, [expected]);
  });

  After({ timeout: -1 }, async function () {
    if (this.server) await new Promise((resolve) => this.server.close(resolve));
    if (this.root) fs.rmSync(this.root, { recursive: true, force: true });
  });
}
