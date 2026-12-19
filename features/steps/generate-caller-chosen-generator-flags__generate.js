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

function checkHelpSuccessResult(stdout, status) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 0, 'exit in ' + stdout);
  assert.equal(value.error, null, 'error in ' + stdout);
  assert.equal(value.path, null, 'path in ' + stdout);
  assert.equal(status, 0, 'process exit status');
}

function discoverHelpFlag(usageError, readmeText) {
  const match = /--[a-z][a-z0-9-]*help[a-z0-9-]*/.exec(usageError || '');
  if (match && (readmeText || '').includes(match[0])) {
    return match[0];
  }
  if (/\bgenerate\s+help\b/.test(usageError || '') && /\bgenerate\s+help\b/.test(readmeText || '')) {
    return 'help';
  }
  return null;
}

function checkHelpOutput(stderr, expectedSubstring, loggedCommands, expectedCommands) {
  assert.ok(stderr.includes(expectedSubstring), `stderr does not include ${JSON.stringify(expectedSubstring)}: ${JSON.stringify(stderr)}`);
  assert.deepEqual(loggedCommands, expectedCommands, `help commands logged differ: got ${JSON.stringify(loggedCommands)}, want ${JSON.stringify(expectedCommands)}`);
}

function checkNoHelpOutput(stderr, loggedCommands) {
  assert.match(stderr, /no\b.*help/i, `stderr does not state that no help commands are listed: ${JSON.stringify(stderr)}`);
  assert.deepEqual(loggedCommands, [], `expected no commands to run when menu lists no help commands, got ${JSON.stringify(loggedCommands)}`);
}

function checkFlagsOnCreatingCommand(log, installerCmd, createPrefix, flags) {
  const installerIdx = log.indexOf(installerCmd);
  assert.ok(installerIdx >= 0, `exact installer command ${JSON.stringify(installerCmd)} not found in ${JSON.stringify(log)}`);
  const expectedCreate = `${createPrefix} ${flags.join(' ')}`;
  const createIdx = log.indexOf(expectedCreate);
  assert.ok(createIdx > installerIdx, `creating command ${JSON.stringify(expectedCreate)} not found after installer in ${JSON.stringify(log)}`);
}

function checkConfigRewritten(name, text) {
  const host = text.split('\n').filter((l) => /^\s*hostname:/.test(l));
  const port = text.split('\n').filter((l) => /^\s*port:/.test(l) && /PGPORT/.test(l));
  assert.equal(host.length, 1, `${name}: one hostname line, got ${JSON.stringify(host)}`);
  assert.match(host[0], /PGHOST/, `${name}: hostname does not read PGHOST`);
  assert.match(host[0], /"localhost"/, `${name}: hostname default is not "localhost"`);
  assert.equal(port.length, 1, `${name}: one port line reading PGPORT, got ${JSON.stringify(port)}`);
  assert.match(port[0], /"5432"|\b5432\b/, `${name}: port default is not 5432`);
  assert.ok(!/^\s*hostname:\s*"localhost",\s*$/m.test(text), `${name}: hostname is still the literal "localhost"`);
}

function checkConfigUnchanged(name, actual, expected) {
  assert.equal(actual, expected, `${name}: config file was modified`);
}

function checkCommandsUpTo(log, marker, expected) {
  const i = log.indexOf(marker);
  assert.ok(i >= 0, `no recorded command ${marker}; recorded: ${JSON.stringify(log)}`);
  assert.deepEqual(log.slice(0, i + 1), expected, 'recorded commands differ');
}

function checkChecksRan(log) {
  const i = log.indexOf('make check');
  assert.ok(i >= 0, `make check did not run: ${JSON.stringify(log)}`);
  const after = log.slice(i + 1);
  for (const cmd of ['mix format --check-formatted', 'MIX_ENV=test mix compile --warnings-as-errors', ['mix', 'test'].join(' ')]) {
    assert.ok(after.includes(cmd), `${cmd} did not run after make check: ${JSON.stringify(after)}`);
  }
}

function checkAnswer(stdinText) {
  assert.match(stdinText.split('\n')[0], /^y(es)?$/i, 'phx.gen.auth did not read a yes answer on standard input: ' + JSON.stringify(stdinText));
}

function checkCommitCount(count, expected) {
  assert.equal(count, expected, `git commits in the app: got ${count}, want ${expected}`);
}

// ---- observer controls ----

if (require.main === module) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'gcgf-observer-'));
  const goodConfig = '  hostname: System.get_env("PGHOST", "localhost"),\n  port: String.to_integer(System.get_env("PGPORT", "5432")),\n';
  const sqliteConfig = 'import Config\n\nconfig :my_app, App.Repo,\n  database: Path.expand("../my_app_dev.db", __DIR__),\n  pool_size: 5\n';
  const goodUsage = 'usage: kogen-setup generate [--menu <prefix>] [--starting-point <n>] [--generator-help] <stack> [<app> <dir> [-- <generator-flag>...]]';
  const goodReadme = 'Use `generate [--menu <prefix>] [--starting-point <n>] --generator-help <stack>`.\n';
  const goodLog = [
    'mix archive.install hex phx_new --force',
    'mix phx.new my_app --database postgres --install --database sqlite3 --no-mailer',
    'mix phx.gen.auth Accounts User users',
    'mix deps.get',
    'make check',
  ];

  const good = [
    () => checkSuccessResult(JSON.stringify({ exit: 0, path: tmp, error: null }), 0, tmp),
    () => checkHelpSuccessResult(JSON.stringify({ exit: 0, path: null, error: null }), 0),
    () => assert.equal(discoverHelpFlag(goodUsage, goodReadme), '--generator-help'),
    () => checkHelpOutput('mix phx.new help: --database sqlite3\n', 'mix phx.new help:', ['mix help phx.new'], ['mix help phx.new']),
    () => checkNoHelpOutput('no generator help commands listed for plain-stack starting point 1\n', []),
    () => checkFlagsOnCreatingCommand(goodLog, 'mix archive.install hex phx_new --force', 'mix phx.new my_app --database postgres --install', ['--database', 'sqlite3', '--no-mailer']),
    () => checkConfigRewritten('dev.exs', goodConfig),
    () => checkConfigUnchanged('dev.exs', sqliteConfig, sqliteConfig),
    () => checkCommandsUpTo(goodLog, 'make check', goodLog),
    () => checkChecksRan([...goodLog, 'mix format --check-formatted', 'MIX_ENV=test mix compile --warnings-as-errors', ['mix', 'test'].join(' ')]),
    () => checkAnswer('y\n'),
    () => checkCommitCount(1, 1),
  ];
  const bad = [
    () => checkSuccessResult(JSON.stringify({ exit: 1, path: null, error: 'fail' }), 1, tmp),
    () => checkHelpSuccessResult(JSON.stringify({ exit: 0, path: tmp, error: null }), 0),
    () => assert.notEqual(discoverHelpFlag('usage: kogen-setup generate <stack> <app> <dir>', 'plain readme'), null),
    () => checkHelpOutput('', 'mix phx.new help:', [], ['mix help phx.new']),
    () => checkNoHelpOutput('', []),
    () => checkFlagsOnCreatingCommand(
      ['mix archive.install hex phx_new --force --database sqlite3', 'mix phx.new my_app --database postgres --install'],
      'mix archive.install hex phx_new --force',
      'mix phx.new my_app --database postgres --install',
      ['--database', 'sqlite3'],
    ),
    () => checkConfigRewritten('test.exs', '  hostname: "localhost",\n'),
    () => checkConfigUnchanged('dev.exs', goodConfig, sqliteConfig),
    () => checkCommandsUpTo(['mix phx.new my_app', 'make check'], 'make check', goodLog),
    () => checkChecksRan(['make check', 'mix format --check-formatted']),
    () => checkAnswer(''),
    () => checkCommitCount(0, 1),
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
  const P = 'generate-caller-chosen-generator-flags: ';

  function sqliteConfigText(app, env) {
    return `import Config\n\nconfig :${app}, App.Repo,\n  database: Path.expand("../${app}_${env}.db", __DIR__),\n  pool_size: 5\n`;
  }

  const FAKE_MIX = `#!/bin/sh
log="$FAKE_LOG_DIR/commands.log"
if [ -n "$MIX_ENV" ]; then echo "MIX_ENV=$MIX_ENV mix $*" >> "$log"; else echo "mix $*" >> "$log"; fi
case "$1" in
help)
  echo "mix $2 help: --database sqlite3 --no-mailer"
  ;;
archive.install)
  ;;
phx.new)
  app="$2"
  sqlite=""
  prev=""
  for arg in "$@"; do
    if [ "$prev" = "--database" ] && [ "$arg" = "sqlite3" ]; then
      sqlite="1"
    fi
    prev="$arg"
  done
  mkdir -p "$app/config" "$app/lib" || exit 1
  printf 'defmodule App.MixProject do\\n  use Mix.Project\\n  defp deps do\\n    [{:phoenix, "~> 1.8"}]\\n  end\\nend\\n' > "$app/mix.exs"
  for env in dev test; do
    if [ -n "$sqlite" ]; then
      printf 'import Config\\n\\nconfig :%s, App.Repo,\\n  database: Path.expand("../%s_%s.db", __DIR__),\\n  pool_size: 5\\n' "$app" "$app" "$env" > "$app/config/$env.exs"
    else
      printf 'import Config\\n\\nconfig :%s, App.Repo,\\n  username: "postgres",\\n  password: "postgres",\\n  hostname: "localhost",\\n  database: "%s_%s",\\n  pool_size: 10\\n' "$app" "$app" "$env" > "$app/config/$env.exs"
    fi
  done
  printf '/_build/\\n/deps/\\n' > "$app/.gitignore"
  ;;
phx.gen.auth)
  [ -f mix.exs ] || { echo "no mix.exs in $(pwd)" >&2; exit 1; }
  IFS= read -r answer
  printf '%s\\n' "$answer" > "$FAKE_LOG_DIR/stdin.log"
  ;;
deps.get)
  [ -f mix.exs ] || { echo "no mix.exs in $(pwd)" >&2; exit 1; }
  ;;
esac
exit 0
`;

  const FAKE_TOOL = `#!/bin/sh
echo "fake-tool $*" >> "$FAKE_LOG_DIR/commands.log"
if [ "$1" = "--help" ]; then
  echo "fake-tool help: --custom-flag"
fi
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
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'generate-caller-chosen-generator-flags-'));
    process.on('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
    const target = path.join(dir, 'kogen-setup');
    const built = cp.spawnSync('go', ['build', '-o', target, './cmd/kogen-setup'], { encoding: 'utf8', timeout: 100000 });
    assert.equal(built.status, 0, `go build ./cmd/kogen-setup: ${built.error || ''}\n${built.stdout}\n${built.stderr}`);
    const real = cp.spawnSync('sh', ['-c', 'command -v make'], { encoding: 'utf8' });
    assert.equal(real.status, 0, 'make is not installed');
    realMake = real.stdout.trim();
    toolsDir = path.join(dir, 'fakebin');
    fs.mkdirSync(toolsDir);
    fs.writeFileSync(path.join(toolsDir, 'mix'), FAKE_MIX, { mode: 0o755 });
    fs.writeFileSync(path.join(toolsDir, 'fake-tool'), FAKE_TOOL, { mode: 0o755 });
    fs.writeFileSync(path.join(toolsDir, 'make'), FAKE_MAKE, { mode: 0o755 });
    binary = target;
  }

  function fresh(world) {
    if (!world.gcgf) {
      const root = fs.mkdtempSync(path.join(os.tmpdir(), 'gcgf-run-'));
      process.on('exit', () => fs.rmSync(root, { recursive: true, force: true }));
      world.gcgf = { root, runs: 0, server: null };
    }
    return world.gcgf;
  }

  function startServer(world, routes) {
    const st = fresh(world);
    if (st.server) st.server.kill();
    const server = cp.spawn(process.execPath, ['-e', SERVER, JSON.stringify(routes)], { stdio: ['ignore', 'pipe', 'inherit'] });
    process.on('exit', () => server.kill());
    st.server = server;
    return new Promise((resolve, reject) => {
      let out = '';
      server.on('error', reject);
      server.stdout.on('data', (chunk) => {
        out += chunk;
        const m = /^(\d+)\n/.exec(out);
        if (m) {
          st.menu = `http://127.0.0.1:${m[1]}/generators/`;
          resolve();
        }
      });
    });
  }

  After(function () {
    if (this.gcgf && this.gcgf.server) {
      this.gcgf.server.stdout.destroy();
      this.gcgf.server.kill();
    }
  });

  function makeEnv(st, logDir) {
    const home = path.join(st.root, 'home');
    fs.mkdirSync(home, { recursive: true });
    return {
      PATH: toolsDir + path.delimiter + process.env.PATH,
      HOME: home,
      FAKE_LOG_DIR: logDir,
      REAL_MAKE: realMake,
      GIT_AUTHOR_NAME: 'Test', GIT_AUTHOR_EMAIL: 'test@example.com',
      GIT_COMMITTER_NAME: 'Test', GIT_COMMITTER_EMAIL: 'test@example.com',
      GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1',
      GIT_CEILING_DIRECTORIES: st.root,
    };
  }

  function runGenerate(world, cliArgs, appName) {
    const st = fresh(world);
    st.runs += 1;
    const logDir = path.join(st.root, 'log' + st.runs);
    fs.mkdirSync(logDir);
    const workDir = path.join(st.root, 'work' + st.runs);
    fs.mkdirSync(workDir);
    const target = path.join(st.root, 'target' + st.runs);
    const appDir = appName ? path.join(target, appName) : null;
    const resolved = cliArgs.map((a) => (a === '<menu>' ? st.menu : a === '<target>' ? target : a));
    const env = makeEnv(st, logDir);
    const r = cp.spawnSync(binary, ['generate', ...resolved], { cwd: workDir, env, encoding: 'utf8', timeout: 90000 });
    assert.ok(!r.error, 'running kogen-setup: ' + r.error);
    st.logDir = logDir;
    st.workDir = workDir;
    st.target = target;
    st.appDir = appDir;
    st.appName = appName;
    st.run = r;
    st.env = env;
    return r;
  }

  function runDocumentedHelp(world, stack, startingPoint) {
    const st = fresh(world);
    const usageRun = cp.spawnSync(binary, ['generate'], { cwd: st.root, env: makeEnv(st, st.root), encoding: 'utf8', timeout: 30000 });
    let usageError = '';
    try {
      usageError = JSON.parse(usageRun.stdout).error || '';
    } catch (_) {
      usageError = usageRun.stderr || '';
    }
    const readmeText = fs.readFileSync('README.md', 'utf8');
    const token = discoverHelpFlag(usageError, readmeText);
    st.helpToken = token;
    if (!token) {
      st.run = null;
      return;
    }
    const args = [];
    if (token === 'help') {
      args.push('help', '--menu', '<menu>');
    } else {
      args.push('--menu', '<menu>');
    }
    if (startingPoint != null) {
      args.push('--starting-point', String(startingPoint));
    }
    if (token !== 'help') {
      args.push(token);
    }
    args.push(stack);
    runGenerate(world, args, null);
  }

  function readCommandLog(logDir) {
    const file = path.join(logDir, 'commands.log');
    return fs.existsSync(file) ? fs.readFileSync(file, 'utf8').split('\n').filter(Boolean) : [];
  }

  Given(P + 'kogen-setup is built with stand-in generator commands on PATH', { timeout: 110000 }, function () {
    ensureBuilt();
  });

  Given(P + 'a local menu server serves {string} with an installer step, creating command, and generator help commands, and {string} without help commands', function (phoenixStack, plainStack) {
    const phoenixDoc = {
      starting_points: [
        {
          name: 'Phoenix browser application',
          command_details: [
            { run: 'fake-tool --version', purpose: 'Inspect runtime version' },
            { run: 'mix archive.install hex phx_new', purpose: 'Install Phoenix generator' },
            { run: 'mix help phx.new', purpose: 'Confirm installed options and defaults' },
            { run: 'mix phx.new my_app --database postgres', purpose: 'Generate Phoenix app' },
          ],
          commands: [
            'mix archive.install hex phx_new --force',
            'mix phx.new {{app}} --database postgres --install',
            'cd {{app}}',
            'yes y | mix phx.gen.auth Accounts User users',
            'mix deps.get',
          ],
        },
        {
          name: 'Second starting point',
          command_details: [
            { run: 'fake-tool --help', purpose: 'Show fake-tool options' },
            { run: 'fake-tool new my_app', purpose: 'Create app' },
          ],
          commands: ['fake-tool new {{app}}', 'true', 'true', 'true'],
        },
      ],
    };
    const plainDoc = {
      starting_points: [
        {
          name: 'Plain stack',
          command_details: [
            { run: 'fake-tool new my_app', purpose: 'Create app' },
          ],
          commands: ['fake-tool new {{app}}', 'true', 'true', 'true'],
        },
      ],
    };
    return startServer(this, {
      ['/generators/' + phoenixStack + '.json']: phoenixDoc,
      ['/generators/' + plainStack + '.json']: plainDoc,
    });
  });

  When(P + 'the documented generator help invocation runs for stack {string} and starting point {int}', { timeout: 100000 }, function (stack, sp) {
    runDocumentedHelp(this, stack, sp);
  });

  When(P + 'generate runs for stack {string} and app {string} with extra flags:', { timeout: 100000 }, function (stack, app, table) {
    const flags = table.raw().map((row) => row[0]);
    this.gcgf.extraFlags = flags;
    runGenerate(this, ['--menu', '<menu>', stack, app, '<target>', '--', ...flags], app);
  });

  When(P + 'generate runs for stack {string} and app {string} with no extra flags', { timeout: 100000 }, function (stack, app) {
    this.gcgf.extraFlags = [];
    runGenerate(this, ['--menu', '<menu>', stack, app, '<target>'], app);
  });

  Then(P + 'the help output includes {string}, only {string} ran, no app directory was created, and exit is 0', function (expectedText, expectedCmd) {
    assert.ok(this.gcgf.helpToken, 'no documented generator help invocation found in kogen-setup generate usage and README.md');
    checkHelpSuccessResult(this.gcgf.run.stdout, this.gcgf.run.status);
    checkHelpOutput(this.gcgf.run.stderr, expectedText, readCommandLog(this.gcgf.logDir), [expectedCmd]);
    assert.deepEqual(fs.readdirSync(this.gcgf.workDir), [], 'help invocation created files in working directory');
    assert.ok(!fs.existsSync(this.gcgf.target), 'help invocation created a target directory');
  });

  Then(P + 'the output states that no generator help commands are listed, no command ran, no app directory was created, and exit is 0', function () {
    assert.ok(this.gcgf.helpToken, 'no documented generator help invocation found in kogen-setup generate usage and README.md');
    checkHelpSuccessResult(this.gcgf.run.stdout, this.gcgf.run.status);
    checkNoHelpOutput(this.gcgf.run.stderr, readCommandLog(this.gcgf.logDir));
    assert.deepEqual(fs.readdirSync(this.gcgf.workDir), [], 'help invocation created files in working directory');
    assert.ok(!fs.existsSync(this.gcgf.target), 'help invocation created a target directory');
  });

  Then(P + 'the extra flags appear on the creating command and not on the installer step', function () {
    checkSuccessResult(this.gcgf.run.stdout, this.gcgf.run.status, this.gcgf.appDir);
    checkFlagsOnCreatingCommand(
      readCommandLog(this.gcgf.logDir),
      'mix archive.install hex phx_new --force',
      `mix phx.new ${this.gcgf.appName} --database postgres --install`,
      this.gcgf.extraFlags,
    );
  });

  Then(P + 'generation succeeds through checks and the first commit', function () {
    checkSuccessResult(this.gcgf.run.stdout, this.gcgf.run.status, this.gcgf.appDir);
    checkChecksRan(readCommandLog(this.gcgf.logDir));
    const r = cp.spawnSync('git', ['-C', this.gcgf.appDir, 'rev-list', '--all', '--count'], { env: this.gcgf.env, encoding: 'utf8' });
    assert.equal(r.status, 0, 'git rev-list: ' + r.stderr);
    checkCommitCount(parseInt(r.stdout, 10), 1);
  });

  Then(P + 'config\\/dev.exs and config\\/test.exs are left as the generator wrote them', function () {
    for (const env of ['dev', 'test']) {
      const actual = fs.readFileSync(path.join(this.gcgf.appDir, 'config', `${env}.exs`), 'utf8');
      checkConfigUnchanged(`${env}.exs`, actual, sqliteConfigText(this.gcgf.appName, env));
    }
  });

  Then(P + 'config\\/dev.exs and config\\/test.exs read PGHOST and PGPORT with defaults {string} and {string}', function (host, port) {
    assert.equal(host, 'localhost');
    assert.equal(port, '5432');
    for (const env of ['dev', 'test']) {
      checkConfigRewritten(`${env}.exs`, fs.readFileSync(path.join(this.gcgf.appDir, 'config', `${env}.exs`), 'utf8'));
    }
  });

  Then(P + 'the recorded commands up to and including {string} are:', function (marker, text) {
    checkSuccessResult(this.gcgf.run.stdout, this.gcgf.run.status, this.gcgf.appDir);
    const expected = text.split('\n').map((l) => l.trim()).filter(Boolean);
    checkCommandsUpTo(readCommandLog(this.gcgf.logDir), marker, expected);
    const stdinFile = path.join(this.gcgf.logDir, 'stdin.log');
    assert.ok(fs.existsSync(stdinFile), 'phx.gen.auth did not run');
    checkAnswer(fs.readFileSync(stdinFile, 'utf8'));
  });
}
