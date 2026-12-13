const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');
const http = require('node:http');

const ORDINALS = ['first', 'second', 'third', 'fourth'];

function parseResult(stdout) {
  const value = JSON.parse(stdout);
  assert.ok(value !== null && typeof value === 'object' && !Array.isArray(value), 'stdout is not one JSON object: ' + stdout);
  assert.deepEqual(Object.keys(value).sort(), ['error', 'exit', 'path'], 'JSON keys differ: ' + stdout);
  return value;
}

function checkLog(actual, expected) {
  assert.deepEqual(actual, expected, 'recorded commands differ');
}

function checkSuccess(stdout, status, appDir) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 0, 'exit in ' + stdout);
  assert.equal(value.error, null, 'error in ' + stdout);
  assert.equal(typeof value.path, 'string', 'path in ' + stdout);
  assert.equal(fs.realpathSync(value.path), fs.realpathSync(appDir), 'path in ' + stdout);
  assert.equal(status, 0, 'process exit status');
}

function checkFailure(stdout, status, mention) {
  const value = parseResult(stdout);
  assert.equal(typeof value.exit, 'number');
  assert.notEqual(value.exit, 0, 'exit in ' + stdout);
  assert.equal(value.path, null, 'path in ' + stdout);
  assert.equal(typeof value.error, 'string', 'error in ' + stdout);
  assert.ok(value.error.includes(mention), `error does not name ${mention}: ${stdout}`);
  assert.equal(status, value.exit, 'process exit status differs from the JSON exit');
}

function checkFiles(actual, expected) {
  assert.deepEqual(actual, expected, 'files under the target directory differ');
}

function listFiles(dir, prefix) {
  const found = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const relative = prefix ? prefix + '/' + entry.name : entry.name;
    found.push(relative);
    if (entry.isDirectory()) found.push(...listFiles(path.join(dir, entry.name), relative));
  }
  return found.sort();
}

if (require.main === module) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'shsmca-observer-'));
  fs.mkdirSync(path.join(tmp, 'other'));
  const good = ['cargo new my_app --bin in ' + tmp, 'cargo build in ' + tmp + '/my_app'];
  const tree = ['my_app', 'my_app/Cargo.toml', 'my_app/src', 'my_app/src/main.rs'];
  const accepts = (check) => { try { check(); return true; } catch (_) { return false; } };
  const okChecks = [
    () => checkLog(good, good.slice()),
    () => checkSuccess(JSON.stringify({ exit: 0, path: tmp, error: null }), 0, tmp),
    () => checkFailure(JSON.stringify({ exit: 1, path: null, error: 'build: exit 7 exited 7' }), 1, 'exit 7'),
    () => checkFiles(tree, tree.slice()),
  ];
  const badChecks = [
    () => checkLog(['cargo new my_app --bin in ' + tmp, 'cargo build in ' + tmp], good),
    () => checkLog(good.slice(0, 1), good),
    () => checkLog(good.concat('git init in ' + tmp + '/my_app'), good),
    () => checkSuccess(JSON.stringify({ exit: 1, path: null, error: 'x' }), 1, tmp),
    () => checkSuccess(JSON.stringify({ exit: 0, path: tmp + '/other', error: null }), 0, tmp),
    () => checkFailure(JSON.stringify({ exit: 0, path: null, error: 'exit 7' }), 0, 'exit 7'),
    () => checkFailure(JSON.stringify({ exit: 1, path: null, error: 'build' }), 1, 'exit 7'),
    () => checkFailure(JSON.stringify({ exit: 1, path: tmp, error: 'exit 7' }), 1, 'exit 7'),
    () => checkFiles(tree.concat('my_app/Makefile'), tree),
    () => checkFiles(tree.concat('my_app/.git'), tree),
    () => checkFiles(tree.concat('my_app/config/dev.exs'), tree),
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
  const P = 'setup-honor-stack-menu-command-arrays: ';

  const FAKE_TOOL = `#!/bin/sh
name=$(basename "$0")
echo "$name $* in $(pwd -P)" >> "$FAKE_LOG_DIR/commands.log"
if [ "$name" = cargo ]; then
  if [ "$1" = new ]; then
    mkdir -p "$2/src" && echo '[package]' > "$2/Cargo.toml" && echo 'fn main() {}' > "$2/src/main.rs"
    exit $?
  fi
  [ -f Cargo.toml ] || { echo "no Cargo.toml in $(pwd)" >&2; exit 1; }
fi
exit 0
`;

  const PUBLISHED = {
    profile_id: 'rust-cli',
    reviewed_on: '2026-10-18',
    evidence_status: 'documentation-reviewed; commands not executed',
    starting_points: [
      {
        name: 'Cargo binary package',
        when: 'A new Rust CLI needs a new directory.',
        commands: ['cargo new {{app}} --bin', '(cd {{app}} && cargo build)', '(cd {{app}} && cargo test)', '(cd {{app}} && cargo run)'],
        steps: ['Install the chosen Rust toolchain.'],
        command_details: [{ run: 'cargo new project --bin', cwd: '/path/to/workspace (existing local source parent)', purpose: 'Generate the executable package baseline.' }],
        notes: ['A Cargo package is not a full framework application.'],
      },
      {
        name: 'Cargo in an existing directory',
        when: 'An existing source directory has no Cargo.toml and must become a package.',
        steps: ['Inspect existing files and parent VCS before initialization.'],
        command_details: [{ run: 'cargo init --bin', cwd: '/path/to/workspace/project', purpose: 'Initialize a binary package in place.' }],
      },
    ],
  };

  let binary;
  let toolsDir;
  function ensureBuilt() {
    if (binary) return;
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'setup-honor-stack-menu-command-arrays-'));
    process.on('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
    const target = path.join(dir, 'kogen-setup');
    const built = cp.spawnSync('go', ['build', '-o', target, './cmd/kogen-setup'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(built.status, 0, `go build ./cmd/kogen-setup: ${built.error || ''}\n${built.stdout}\n${built.stderr}`);
    toolsDir = path.join(dir, 'fakebin');
    fs.mkdirSync(toolsDir);
    for (const tool of ['cargo', 'git', 'make']) fs.writeFileSync(path.join(toolsDir, tool), FAKE_TOOL, { mode: 0o755 });
    binary = target;
  }

  function fresh(world) {
    if (!world.sh) {
      const root = fs.mkdtempSync(path.join(os.tmpdir(), 'shsmca-run-'));
      process.on('exit', () => fs.rmSync(root, { recursive: true, force: true }));
      world.sh = { root, server: null };
    }
    return world.sh;
  }

  function serve(world, file) {
    const sh = fresh(world);
    return new Promise((resolve, reject) => {
      const server = http.createServer((req, res) => {
        if (req.url !== '/generators/rust-cli.json') {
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

  function commandLog(sh) {
    const file = path.join(sh.logDir, 'commands.log');
    return fs.existsSync(file) ? fs.readFileSync(file, 'utf8').split('\n').filter(Boolean) : [];
  }

  Given(P + 'kogen-setup is built and fake cargo, git and make come first on the PATH', { timeout: 110000 }, function () {
    ensureBuilt();
  });

  Given(P + 'a menu server serves the unmodified {string} entry', function (id) {
    assert.equal(id, 'rust-cli', 'no local copy of the published ' + id + ' generator file');
    return serve(this, PUBLISHED);
  });

  Given(P + 'a menu server serves the {string} entry with its {word} command replaced by {string}', function (id, ordinal, replacement) {
    assert.equal(id, 'rust-cli', 'no local copy of the published ' + id + ' generator file');
    const index = ORDINALS.indexOf(ordinal);
    assert.ok(index >= 0, 'not one of first, second, third and fourth: ' + ordinal);
    const file = JSON.parse(JSON.stringify(PUBLISHED));
    file.starting_points[0].commands[index] = replacement;
    return serve(this, file);
  });

  When(P + 'generate runs with --menu for stack {string} and app {string}', { timeout: 100000 }, function (stack, app) {
    const sh = fresh(this);
    assert.ok(sh.menu, 'no menu server was started');
    sh.logDir = path.join(sh.root, 'log');
    fs.mkdirSync(sh.logDir);
    sh.target = path.join(sh.root, 'target');
    sh.appDir = path.join(sh.target, app);
    const env = {
      PATH: toolsDir + path.delimiter + process.env.PATH,
      HOME: path.join(sh.root, 'home'),
      FAKE_LOG_DIR: sh.logDir,
      GIT_CONFIG_GLOBAL: '/dev/null',
      GIT_CONFIG_NOSYSTEM: '1',
      GIT_CEILING_DIRECTORIES: sh.root,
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

  Then(P + 'the recorded commands are, with <target> standing for the target directory:', function (text) {
    const target = fs.realpathSync(this.sh.target);
    const expected = text.split('\n').map((l) => l.trim()).filter(Boolean).map((l) => l.split('<target>').join(target));
    checkLog(commandLog(this.sh), expected);
  });

  Then(P + 'no command was recorded', function () {
    checkLog(commandLog(this.sh), []);
  });

  Then(P + 'no target directory was created', function () {
    assert.ok(!fs.existsSync(this.sh.target), 'the target directory exists: ' + this.sh.target);
  });

  Then(P + 'the result is one JSON object reporting exit 0 and the generated app path', function () {
    checkSuccess(this.sh.run.stdout, this.sh.run.status, this.sh.appDir);
  });

  Then(P + 'the result is one JSON object with a non-zero exit and an error naming {string}', function (mention) {
    checkFailure(this.sh.run.stdout, this.sh.run.status, mention);
  });

  Then(P + 'the files under the target directory are exactly:', function (text) {
    assert.ok(fs.existsSync(this.sh.target), 'the target directory does not exist: ' + this.sh.target);
    checkFiles(listFiles(this.sh.target, ''), text.split('\n').map((l) => l.trim()).filter(Boolean).sort());
  });
}
