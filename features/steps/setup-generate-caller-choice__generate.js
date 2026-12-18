const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');

// ---- pure checks, shared by the steps and the observer controls ----

function parseResult(stdout) {
  const value = JSON.parse(stdout);
  assert.ok(value !== null && typeof value === 'object' && !Array.isArray(value), 'stdout is not one JSON object: ' + stdout);
  assert.deepEqual(Object.keys(value).sort(), ['error', 'exit', 'path'], 'JSON keys differ: ' + stdout);
  return value;
}

function checkSuccessResult(stdout, status, appDir) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 0, 'exit in ' + stdout);
  assert.equal(value.error, null, 'error in ' + stdout);
  assert.equal(typeof value.path, 'string', 'path in ' + stdout);
  assert.equal(fs.realpathSync(value.path), fs.realpathSync(appDir), 'path in ' + stdout);
  assert.equal(status, 0, 'process exit status');
}

function checkFailureResult(stdout, status, expectedExit, mention) {
  const value = parseResult(stdout);
  assert.equal(value.exit, expectedExit, `JSON exit in ${stdout}: got ${value.exit}, want ${expectedExit}`);
  assert.equal(status, expectedExit, `process exit: got ${status}, want ${expectedExit}`);
  assert.equal(value.path, null, 'path in ' + stdout);
  assert.equal(typeof value.error, 'string', 'error in ' + stdout);
  assert.notEqual(value.error.trim(), '', 'error is blank in ' + stdout);
  if (mention) {
    assert.ok(value.error.includes(mention), `error does not name ${mention}: ${stdout}`);
  }
}

function checkArgv(actual, expected) {
  assert.deepEqual(actual, expected, `argv mismatch: got ${JSON.stringify(actual)}, want ${JSON.stringify(expected)}`);
}

function checkList(actual, expected, what) {
  assert.deepEqual(actual, expected, what + ' differ');
}

function checkConfig(name, text) {
  const host = text.split('\n').filter((l) => /^\s*hostname:/.test(l));
  const port = text.split('\n').filter((l) => /^\s*port:/.test(l) && /PGPORT/.test(l));
  assert.equal(host.length, 1, `${name}: one hostname line, got ${JSON.stringify(host)}`);
  assert.match(host[0], /PGHOST/, `${name}: hostname does not read PGHOST`);
  assert.match(host[0], /"localhost"/, `${name}: hostname default is not "localhost"`);
  assert.equal(port.length, 1, `${name}: one port line reading PGPORT, got ${JSON.stringify(port)}`);
  assert.match(port[0], /"5432"|\b5432\b/, `${name}: port default is not 5432`);
}

function checkCommitCount(count, expected) {
  assert.equal(count, expected, `git commits in the app: got ${count}, want ${expected}`);
}

function checkReadme(text) {
  assert.ok(!/reads the\s+`commands`\s+of the first entry of\s+`starting_points`/m.test(text), 'README still says generate reads only the first entry of starting_points');
  assert.ok(text.includes('--starting-point'), 'README does not document --starting-point');
  assert.ok(text.includes('-- '), 'README does not document -- for extra generator flags');
}

function checkUsage(stdout, status) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 2, 'usage exit in ' + stdout);
  assert.equal(status, 2, 'usage process exit');
  assert.equal(value.path, null, 'usage path in ' + stdout);
  assert.equal(typeof value.error, 'string', 'usage error in ' + stdout);
  assert.ok(value.error.startsWith('usage: kogen-setup generate '), 'usage prefix missing: ' + value.error);
  assert.ok(value.error.includes('--starting-point'), 'usage missing --starting-point: ' + value.error);
  assert.ok(value.error.includes('-- '), 'usage missing --: ' + value.error);
}

// ---- observer controls ----

if (require.main === module) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'sgcc-observer-'));
  const goodConfig = '  hostname: System.get_env("PGHOST", "localhost"),\n  port: String.to_integer(System.get_env("PGPORT", "5432")),\n';
  const goodReadme = 'Use `generate [--menu <prefix>] [--starting-point <n>] <stack> <app> <dir> [-- <generator-flag>...]`.\n';
  const badReadme = 'Generation fetches `https://stack.menu/generators/<stack>.json` and reads the\n`commands` of the first entry of `starting_points`.\n';
  const goodUsage = JSON.stringify({ exit: 2, path: null, error: 'usage: kogen-setup generate [--menu <prefix>] [--starting-point <n>] <stack> <app> <dir> [-- <generator-flag>...]' });
  const badUsage = JSON.stringify({ exit: 2, path: null, error: 'usage: kogen-setup generate <stack> <app> <dir>' });

  const good = [
    () => checkSuccessResult(JSON.stringify({ exit: 0, path: tmp, error: null }), 0, tmp),
    () => checkFailureResult(JSON.stringify({ exit: 2, path: null, error: 'starting point 3 out of range' }), 2, 2, ''),
    () => checkFailureResult(JSON.stringify({ exit: 1, path: null, error: 'mix phx.new my_app --bad-flag exited 1' }), 1, 1, 'mix phx.new'),
    () => checkArgv(['my_app', '--name=a b', "--x='y'"], ['my_app', '--name=a b', "--x='y'"]),
    () => checkList(['a', 'b'], ['a', 'b'], 'commands'),
    () => checkConfig('dev.exs', goodConfig),
    () => checkCommitCount(1, 1),
    () => checkReadme(goodReadme),
    () => checkUsage(goodUsage, 2),
  ];
  const bad = [
    () => checkSuccessResult(JSON.stringify({ exit: 1, path: null, error: 'fail' }), 1, tmp),
    () => checkFailureResult(JSON.stringify({ exit: 1, path: null, error: 'out of range' }), 1, 2, ''),
    () => checkFailureResult(JSON.stringify({ exit: 1, path: null, error: 'boom' }), 1, 1, 'mix phx.new'),
    () => checkArgv(['my_app', '--name=a', 'b', '--x=y'], ['my_app', '--name=a b', "--x='y'"]),
    () => checkList(['a'], ['a', 'b'], 'commands'),
    () => checkConfig('test.exs', '  hostname: "localhost",\n'),
    () => checkCommitCount(0, 1),
    () => checkReadme(badReadme),
    () => checkUsage(badUsage, 2),
  ];
  const accepts = (check) => { try { check(); return true; } catch (_) { return false; } };
  const ok = good.every(accepts);
  const allRejected = bad.every((check) => !accepts(check));
  fs.rmSync(tmp, { recursive: true, force: true });
  if (process.argv[2] === 'good') {
    console.log(ok ? 'accepted' : 'rejected');
    process.exitCode = ok ? 0 : 1;
  } else {
    console.log(allRejected ? 'rejected' : 'accepted');
    process.exitCode = allRejected ? 1 : 0;
  }
} else {
  const { Given, When, Then, After } = require('@cucumber/cucumber');
  const P = 'setup-generate-caller-choice: ';

  const FAKE_CREATE = `#!/bin/sh
if [ -n "$FAKE_MARKER" ]; then
  echo ran > "$FAKE_LOG_DIR/$FAKE_MARKER"
fi
"$NODE_BIN" -e '
  const fs = require("node:fs");
  fs.appendFileSync(process.env.FAKE_LOG_DIR + "/argv.jsonl", JSON.stringify(process.argv.slice(1)) + "\\n");
' -- "$@"
mkdir -p "$1"
exit 0
`;

  const FAKE_MIX = `#!/bin/sh
log="$FAKE_LOG_DIR/commands.log"
if [ -n "$MIX_ENV" ]; then echo "MIX_ENV=$MIX_ENV mix $*" >> "$log"; else echo "mix $*" >> "$log"; fi
case "$1" in
phx.new)
  for arg in "$@"; do
    if [ "$arg" = "--bad-flag" ]; then
      echo "unknown option --bad-flag" >&2
      exit 1
    fi
  done
  app="$2"
  mkdir -p "$app/config" "$app/lib" || exit 1
  printf 'defmodule App.MixProject do\\n  use Mix.Project\\n  defp deps do\\n    [{:phoenix, "~> 1.8"}]\\n  end\\nend\\n' > "$app/mix.exs"
  for env in dev test; do
    printf 'import Config\\n\\nconfig :%s, App.Repo,\\n  username: "postgres",\\n  password: "postgres",\\n  hostname: "localhost",\\n  database: "%s_%s",\\n  pool_size: 10\\n' "$app" "$app" "$env" > "$app/config/$env.exs"
  done
  printf '/_build/\\n/deps/\\n' > "$app/.gitignore"
  ;;
deps.get)
  [ -f mix.exs ] || { echo "no mix.exs in $(pwd)" >&2; exit 1; }
  ;;
esac
exit 0
`;

  const FAKE_MAKE = `#!/bin/sh
echo "make $*" >> "$FAKE_LOG_DIR/commands.log"
exec "$REAL_MAKE" "$@"
`;

  const SERVER = `
const http = require('node:http');
const routes = JSON.parse(process.argv[1]);
const server = http.createServer((req, res) => {
  if (!Object.prototype.hasOwnProperty.call(routes, req.url)) { res.statusCode = 404; res.end('not found'); return; }
  res.setHeader('content-type', 'application/json');
  res.end(JSON.stringify(routes[req.url]));
});
server.listen(0, '127.0.0.1', () => console.log(server.address().port));
`;

  let binary;
  let toolsDir;
  let realMake;

  function ensureBuilt() {
    if (binary) return;
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'setup-generate-caller-choice-'));
    process.on('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
    const target = path.join(dir, 'kogen-setup');
    const built = cp.spawnSync('go', ['build', '-o', target, './cmd/kogen-setup'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(built.status, 0, `go build ./cmd/kogen-setup: ${built.error || ''}\n${built.stdout}\n${built.stderr}`);
    const real = cp.spawnSync('sh', ['-c', 'command -v make'], { encoding: 'utf8' });
    assert.equal(real.status, 0, 'make is not installed');
    realMake = real.stdout.trim();
    toolsDir = path.join(dir, 'fakebin');
    fs.mkdirSync(toolsDir);
    fs.writeFileSync(path.join(toolsDir, 'fake-create'), FAKE_CREATE, { mode: 0o755 });
    fs.writeFileSync(path.join(toolsDir, 'mix'), FAKE_MIX, { mode: 0o755 });
    fs.writeFileSync(path.join(toolsDir, 'make'), FAKE_MAKE, { mode: 0o755 });
    binary = target;
  }

  function fresh(world) {
    if (!world.sgcc) {
      const root = fs.mkdtempSync(path.join(os.tmpdir(), 'sgcc-run-'));
      process.on('exit', () => fs.rmSync(root, { recursive: true, force: true }));
      world.sgcc = { root, runs: 0, server: null, invalidRuns: [] };
    }
    return world.sgcc;
  }

  function startServer(world, routes) {
    const sg = fresh(world);
    if (sg.server) sg.server.kill();
    const server = cp.spawn(process.execPath, ['-e', SERVER, JSON.stringify(routes)], { stdio: ['ignore', 'pipe', 'inherit'] });
    process.on('exit', () => server.kill());
    sg.server = server;
    return new Promise((resolve, reject) => {
      let out = '';
      server.on('error', reject);
      server.stdout.on('data', (chunk) => {
        out += chunk;
        const m = /^(\d+)\n/.exec(out);
        if (m) {
          sg.menu = `http://127.0.0.1:${m[1]}/generators/`;
          resolve();
        }
      });
    });
  }

  After(function () {
    if (this.sgcc && this.sgcc.server) {
      this.sgcc.server.stdout.destroy();
      this.sgcc.server.kill();
    }
  });

  function runGenerate(world, cliArgs, appName) {
    const sg = fresh(world);
    sg.runs += 1;
    const logDir = path.join(sg.root, 'log' + sg.runs);
    fs.mkdirSync(logDir);
    const target = path.join(sg.root, 'target' + sg.runs);
    const appDir = appName ? path.join(target, appName) : null;
    const resolved = cliArgs.map((a) => (a === '<menu>' ? sg.menu : a === '<target>' ? target : a));
    const env = {
      PATH: toolsDir + path.delimiter + process.env.PATH,
      HOME: path.join(sg.root, 'home'),
      FAKE_LOG_DIR: logDir,
      NODE_BIN: process.execPath,
      REAL_MAKE: realMake,
      GIT_AUTHOR_NAME: 'Test', GIT_AUTHOR_EMAIL: 'test@example.com',
      GIT_COMMITTER_NAME: 'Test', GIT_COMMITTER_EMAIL: 'test@example.com',
      GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1',
      GIT_CEILING_DIRECTORIES: sg.root,
    };
    fs.mkdirSync(env.HOME, { recursive: true });
    const r = cp.spawnSync(binary, ['generate', ...resolved], { cwd: sg.root, env, encoding: 'utf8', timeout: 90000 });
    assert.ok(!r.error, 'running kogen-setup: ' + r.error);
    sg.logDir = logDir;
    sg.target = target;
    sg.appDir = appDir;
    sg.run = r;
    sg.env = env;
    return { run: r, logDir, target, appDir };
  }

  function readArgvLines(logDir) {
    const file = path.join(logDir, 'argv.jsonl');
    if (!fs.existsSync(file)) return [];
    return fs.readFileSync(file, 'utf8').split('\n').filter(Boolean).map((line) => JSON.parse(line));
  }

  function readCommandLog(logDir) {
    const file = path.join(logDir, 'commands.log');
    return fs.existsSync(file) ? fs.readFileSync(file, 'utf8').split('\n').filter(Boolean) : [];
  }

  Given(P + 'kogen-setup is built with fake generator tools on PATH', { timeout: 110000 }, function () {
    ensureBuilt();
  });

  Given(P + 'a menu server serves {string} with two starting points writing distinct markers', function (stack) {
    const doc = {
      starting_points: [
        {
          name: 'First',
          commands: {
            create: 'FAKE_MARKER=sp1.marker fake-create {{app}} --base-one',
            build: 'true',
            test: 'true',
            run: 'true',
          },
        },
        {
          name: 'Second',
          commands: {
            create: 'FAKE_MARKER=sp2.marker fake-create {{app}} --base-two',
            build: 'true',
            test: 'true',
            run: 'true',
          },
        },
      ],
    };
    return startServer(this, { ['/generators/' + stack + '.json']: doc });
  });

  Given(P + 'a menu server serves {string} with a second starting point lacking commands', function (stack) {
    const doc = {
      starting_points: [
        {
          name: 'First',
          commands: {
            create: 'FAKE_MARKER=sp1.marker fake-create {{app}}',
            build: 'true',
            test: 'true',
            run: 'true',
          },
        },
        {
          name: 'Second without commands',
        },
      ],
    };
    return startServer(this, { ['/generators/' + stack + '.json']: doc });
  });

  Given(P + 'a menu server serves {string} with a Phoenix list starting point', function (stack) {
    const doc = {
      starting_points: [
        {
          name: 'Phoenix',
          commands: [
            'mix phx.new {{app}} --database postgres --install',
            'cd {{app}}',
            'mix deps.get',
          ],
        },
      ],
    };
    return startServer(this, { ['/generators/' + stack + '.json']: doc });
  });

  When(P + 'generate runs with --starting-point {int} for stack {string} and app {string} and extra flags {string} and {string}', { timeout: 100000 }, function (sp, stack, app, flag1, flag2) {
    runGenerate(this, ['--starting-point', String(sp), '--menu', '<menu>', stack, app, '<target>', '--', flag1, flag2], app);
  });

  When(P + 'generate runs with --starting-point {int} for stack {string} and app {string}', { timeout: 100000 }, function (sp, stack, app) {
    runGenerate(this, ['--starting-point', String(sp), '--menu', '<menu>', stack, app, '<target>'], app);
  });

  When(P + 'generate runs with default options for stack {string} and app {string}', { timeout: 100000 }, function (stack, app) {
    runGenerate(this, ['--menu', '<menu>', stack, app, '<target>'], app);
  });

  When(P + 'generate runs for stack {string} and app {string} with extra flags:', { timeout: 100000 }, function (stack, app, table) {
    const flags = table.raw().map((row) => row[0]);
    runGenerate(this, ['--menu', '<menu>', stack, app, '<target>', '--', ...flags], app);
  });

  When(P + 'generate runs with invalid --starting-point values {string}, {string} and {string} for stack {string} and app {string}', { timeout: 100000 }, function (v1, v2, v3, stack, app) {
    const sg = fresh(this);
    sg.invalidRuns = [];
    for (const val of [v1, v2, v3]) {
      const outcome = runGenerate(this, ['--starting-point', val, '--menu', '<menu>', stack, app, '<target>'], app);
      sg.invalidRuns.push({ val, ...outcome });
    }
  });

  When(P + 'generate runs with no arguments', { timeout: 100000 }, function () {
    runGenerate(this, [], null);
  });

  Then(P + 'the result is one JSON object reporting exit 0 and the generated app path', function () {
    checkSuccessResult(this.sgcc.run.stdout, this.sgcc.run.status, this.sgcc.appDir);
  });

  Then(P + 'starting point 2\'s marker exists and starting point 1\'s marker is absent', function () {
    assert.ok(fs.existsSync(path.join(this.sgcc.logDir, 'sp2.marker')), 'starting point 2 marker is missing');
    assert.ok(!fs.existsSync(path.join(this.sgcc.logDir, 'sp1.marker')), 'starting point 1 marker should not exist');
  });

  Then(P + 'starting point 1\'s marker exists and starting point 2\'s marker is absent', function () {
    assert.ok(fs.existsSync(path.join(this.sgcc.logDir, 'sp1.marker')), 'starting point 1 marker is missing');
    assert.ok(!fs.existsSync(path.join(this.sgcc.logDir, 'sp2.marker')), 'starting point 2 marker should not exist');
  });

  Then(P + 'the create command received the literal arguments:', function (table) {
    const expected = table.raw().map((row) => row[0]);
    const calls = readArgvLines(this.sgcc.logDir);
    assert.equal(calls.length, 1, `expected 1 fake-create call, got ${calls.length}`);
    checkArgv(calls[0], expected);
  });

  Then(P + 'every invalid starting-point run exited 2 with a JSON error, created no target and ran no command', function () {
    assert.equal(this.sgcc.invalidRuns.length, 3, 'expected 3 invalid runs');
    for (const item of this.sgcc.invalidRuns) {
      checkFailureResult(item.run.stdout, item.run.status, 2, '');
      assert.ok(!fs.existsSync(item.target), `target was created for --starting-point ${item.val}`);
      assert.deepEqual(readArgvLines(item.logDir), [], `command ran for --starting-point ${item.val}`);
      assert.ok(!fs.existsSync(path.join(item.logDir, 'sp1.marker')), `sp1 ran for --starting-point ${item.val}`);
      assert.ok(!fs.existsSync(path.join(item.logDir, 'sp2.marker')), `sp2 ran for --starting-point ${item.val}`);
    }
  });

  Then(P + 'the result is one JSON object with exit {int} and an error naming {string}', function (code, mention) {
    checkFailureResult(this.sgcc.run.stdout, this.sgcc.run.status, code, mention);
  });

  Then(P + 'no target directory was created and no command ran', function () {
    assert.ok(!fs.existsSync(this.sgcc.target), 'target directory was created: ' + this.sgcc.target);
    assert.deepEqual(readArgvLines(this.sgcc.logDir), [], 'a command ran');
    assert.deepEqual(readCommandLog(this.sgcc.logDir), [], 'a command was logged');
  });

  Then(P + 'the generated app has no Git commit', function () {
    const r = cp.spawnSync('git', ['-C', this.sgcc.appDir, 'rev-list', '--all', '--count'], { env: this.sgcc.env, encoding: 'utf8' });
    checkCommitCount(r.status === 0 ? parseInt(r.stdout, 10) : 0, 0);
  });

  Then(P + 'the generated app has exactly one Git commit', function () {
    const r = cp.spawnSync('git', ['-C', this.sgcc.appDir, 'rev-list', '--all', '--count'], { env: this.sgcc.env, encoding: 'utf8' });
    assert.equal(r.status, 0, 'git rev-list: ' + r.stderr);
    checkCommitCount(parseInt(r.stdout, 10), 1);
  });

  Then(P + 'the recorded Phoenix commands up to and including {string} are:', function (marker, text) {
    const log = readCommandLog(this.sgcc.logDir);
    const i = log.indexOf(marker);
    assert.ok(i >= 0, `no recorded command ${marker}; recorded: ${JSON.stringify(log)}`);
    const expected = text.split('\n').map((l) => l.trim()).filter(Boolean);
    checkList(log.slice(0, i + 1), expected, 'recorded Phoenix commands');
  });

  Then(P + 'config\\/dev.exs and config\\/test.exs read PGHOST and PGPORT with defaults {string} and {string}', function (host, port) {
    assert.equal(host, 'localhost');
    assert.equal(port, '5432');
    assert.ok(fs.existsSync(path.join(this.sgcc.appDir, 'Makefile')), 'no Makefile in ' + this.sgcc.appDir);
    for (const name of ['dev', 'test']) {
      checkConfig(name + '.exs', fs.readFileSync(path.join(this.sgcc.appDir, 'config', name + '.exs'), 'utf8'));
    }
  });

  Then(P + 'the usage error exits 2 and mentions --starting-point and --', function () {
    checkUsage(this.sgcc.run.stdout, this.sgcc.run.status);
  });

  Then(P + 'README.md documents --starting-point and -- and no longer says generate reads only the first starting point', function () {
    const text = fs.readFileSync('README.md', 'utf8');
    checkReadme(text);
  });
}
