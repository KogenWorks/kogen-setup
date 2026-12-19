const assert = require('node:assert/strict');
const fs = require('node:fs');
const http = require('node:http');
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

function checkSuccessResult(stdout, status, appDir, loggedCommands, expectedCommands) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 0, 'exit in ' + stdout);
  assert.equal(value.error, null, 'error in ' + stdout);
  assert.equal(typeof value.path, 'string', 'path in ' + stdout);
  assert.equal(fs.realpathSync(value.path), fs.realpathSync(appDir), 'path in ' + stdout);
  assert.equal(status, 0, 'process exit status');
  assert.deepEqual(loggedCommands, expectedCommands, `recorded commands differ: got ${JSON.stringify(loggedCommands)}, want ${JSON.stringify(expectedCommands)}`);
}

function checkAllowedCharsError(message) {
  assert.equal(typeof message, 'string', 'error must be a string');
  assert.ok(message.trim().length > 0, 'error must be non-empty');
  assert.ok(
    !message.includes('^[a-z][a-z0-9_]*$'),
    'error still reports the retired lowercase-only pattern: ' + message,
  );
  const namesCharClass = /A-Z/.test(message) && /a-z/.test(message) && /0-9/.test(message);
  const namesCharWords = /letter/i.test(message) && /(digit|number)/i.test(message);
  assert.ok(
    namesCharClass || namesCharWords,
    'error does not state which characters are allowed: ' + message,
  );
}

function checkUnsafeRefusal(item) {
  const { name, stdout, status, targetExists, logExists } = item;
  const value = parseResult(stdout);
  assert.equal(status, 2, `unsafe name ${JSON.stringify(name)}: expected process exit 2, got ${status}`);
  assert.equal(value.exit, 2, `unsafe name ${JSON.stringify(name)}: expected JSON exit 2 in ${stdout}`);
  assert.equal(value.path, null, `unsafe name ${JSON.stringify(name)}: expected null path in ${stdout}`);
  checkAllowedCharsError(value.error);
  assert.equal(logExists, false, `unsafe name ${JSON.stringify(name)}: expected no command to run`);
  assert.equal(targetExists, false, `unsafe name ${JSON.stringify(name)}: expected no target directory to be created`);
}

function checkGeneratorRefusal(stdout, stderr, status, expectedError, loggedCommands, appName) {
  const value = parseResult(stdout);
  assert.notEqual(status, 0, 'expected non-zero process exit');
  assert.notEqual(value.exit, 0, 'expected non-zero JSON exit in ' + stdout);
  assert.equal(value.exit, status, 'JSON exit does not match process exit');
  assert.equal(value.path, null, 'expected null path in ' + stdout);
  assert.equal(typeof value.error, 'string', 'expected error string in ' + stdout);
  assert.ok(value.error.trim().length > 0, 'expected non-empty error in ' + stdout);
  assert.ok(
    stderr.includes(expectedError),
    `stderr does not contain generator error ${JSON.stringify(expectedError)}: ${JSON.stringify(stderr)}`,
  );
  assert.ok(
    loggedCommands.includes(`create ${appName}`),
    `expected stand-in generator to run create for ${JSON.stringify(appName)}, logged: ${JSON.stringify(loggedCommands)}`,
  );
}

// ---- observer controls ----

if (require.main === module) {
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'ganbs-observer-'));
  const goodLog = ['create ProbeApp', 'build ProbeApp', 'test ProbeApp', 'run ProbeApp'];
  const good = [
    () => checkSuccessResult(JSON.stringify({ exit: 0, path: tmp, error: null }), 0, tmp, goodLog, goodLog),
    () => checkAllowedCharsError('app name must match ^[A-Za-z0-9][A-Za-z0-9_-]*$'),
    () => checkAllowedCharsError('invalid app name: only ASCII letters, digits, underscores and hyphens are allowed'),
    () => checkUnsafeRefusal({
      name: 'Bad Name',
      stdout: JSON.stringify({ exit: 2, path: null, error: 'app name must match ^[A-Za-z0-9][A-Za-z0-9_-]*$' }),
      status: 2,
      targetExists: false,
      logExists: false,
    }),
    () => checkGeneratorRefusal(
      JSON.stringify({ exit: 1, path: null, error: 'create: fake-gen create RejectMe exited 3' }),
      'swift-gen: invalid app name RejectMe\ncreate: fake-gen create RejectMe exited 3\n',
      1,
      'swift-gen: invalid app name RejectMe',
      ['create RejectMe'],
      'RejectMe',
    ),
  ];
  const bad = [
    () => checkSuccessResult(JSON.stringify({ exit: 2, path: null, error: 'app name must match ^[a-z][a-z0-9_]*$' }), 2, tmp, [], goodLog),
    () => checkSuccessResult(JSON.stringify({ exit: 0, path: tmp, error: null }), 0, tmp, ['create probe_app'], goodLog),
    () => checkAllowedCharsError('app name must match ^[a-z][a-z0-9_]*$'),
    () => checkAllowedCharsError('invalid app name'),
    () => checkUnsafeRefusal({
      name: 'Bad Name',
      stdout: JSON.stringify({ exit: 2, path: null, error: 'app name must match ^[A-Za-z0-9][A-Za-z0-9_-]*$' }),
      status: 2,
      targetExists: true,
      logExists: false,
    }),
    () => checkUnsafeRefusal({
      name: 'Bad;Name',
      stdout: JSON.stringify({ exit: 2, path: null, error: 'app name must match ^[A-Za-z0-9][A-Za-z0-9_-]*$' }),
      status: 2,
      targetExists: false,
      logExists: true,
    }),
    () => checkGeneratorRefusal(
      JSON.stringify({ exit: 1, path: null, error: 'create: fake-gen create RejectMe exited 3' }),
      'create: fake-gen create RejectMe exited 3\n',
      1,
      'swift-gen: invalid app name RejectMe',
      ['create RejectMe'],
      'RejectMe',
    ),
    () => checkGeneratorRefusal(
      JSON.stringify({ exit: 2, path: null, error: 'app name must match ^[a-z][a-z0-9_]*$' }),
      'swift-gen: invalid app name RejectMe\n',
      2,
      'swift-gen: invalid app name RejectMe',
      [],
      'RejectMe',
    ),
  ];

  const mode = process.argv[2];
  try {
    if (mode === 'good') {
      for (const fn of good) fn();
      process.stdout.write('accepted\n');
      process.exit(0);
    } else if (mode === 'bad') {
      for (let i = 0; i < bad.length; i += 1) {
        let threw = false;
        try {
          bad[i]();
        } catch {
          threw = true;
        }
        if (!threw) {
          process.stderr.write(`bad case ${i} unexpectedly passed\n`);
          process.exit(2);
        }
      }
      process.stdout.write('rejected\n');
      process.exit(1);
    } else {
      process.stderr.write('usage: node generate-app-name-by-safety-only__generate.js good|bad\n');
      process.exit(2);
    }
  } finally {
    fs.rmSync(tmp, { recursive: true, force: true });
  }
} else {
  const { Given, When, Then, After } = require('@cucumber/cucumber');
  const P = 'generate-app-name-by-safety-only: ';

  let builtBin = null;
  let buildDir = null;

  function ensureBinary() {
    if (builtBin && fs.existsSync(builtBin)) {
      return builtBin;
    }
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'ganbs-bin-'));
    const binPath = path.join(buildDir, 'kogen-setup');
    const r = cp.spawnSync('go', ['build', '-o', binPath, './cmd/kogen-setup'], {
      cwd: process.cwd(),
      encoding: 'utf8',
    });
    assert.equal(r.status, 0, `go build failed: ${r.stderr || r.stdout}`);
    builtBin = binPath;
    return builtBin;
  }

  function ensureState(world) {
    if (!world.ganbs) {
      const root = fs.mkdtempSync(path.join(os.tmpdir(), 'ganbs-work-'));
      const bin = path.join(root, 'bin');
      fs.mkdirSync(bin, { recursive: true });
      const shim = [
        '#!/bin/sh',
        'printf \'%s\\n\' "$*" >> "$FAKE_GEN_LOG"',
        'if [ "$1" = "create" ]; then',
        '  if [ -n "$FAKE_GEN_REJECT" ] && [ "$2" = "$FAKE_GEN_REJECT" ]; then',
        '    printf \'%s\\n\' "$FAKE_GEN_ERROR" >&2',
        '    exit 3',
        '  fi',
        '  mkdir -p "$2"',
        'fi',
      ].join('\n') + '\n';
      const shimPath = path.join(bin, 'fake-gen');
      fs.writeFileSync(shimPath, shim, { mode: 0o755 });
      world.ganbs = {
        root,
        bin,
        server: null,
        menuPrefix: null,
        runs: 0,
        last: null,
        unsafeRuns: [],
      };
    }
    return world.ganbs;
  }

  function readLogLines(logPath) {
    if (!fs.existsSync(logPath)) {
      return [];
    }
    const text = fs.readFileSync(logPath, 'utf8');
    if (text.length === 0) {
      return [];
    }
    return text.replace(/\n$/, '').split('\n');
  }

  function spawnAsync(bin, args, options) {
    return new Promise((resolve, reject) => {
      const child = cp.spawn(bin, args, options);
      let stdout = '';
      let stderr = '';
      child.stdout.setEncoding('utf8');
      child.stderr.setEncoding('utf8');
      child.stdout.on('data', (chunk) => { stdout += chunk; });
      child.stderr.on('data', (chunk) => { stderr += chunk; });
      child.on('error', reject);
      child.on('close', (code) => {
        resolve({ stdout, stderr, status: code });
      });
    });
  }

  async function runGenerate(world, stack, appName, extraEnv) {
    const st = ensureState(world);
    const bin = ensureBinary();
    st.runs += 1;
    const runDir = path.join(st.root, `run-${st.runs}`);
    fs.mkdirSync(runDir, { recursive: true });
    const target = path.join(runDir, 'target');
    const logPath = path.join(runDir, 'commands.log');
    const env = {
      ...process.env,
      PATH: `${st.bin}:${process.env.PATH || ''}`,
      FAKE_GEN_LOG: logPath,
      ...(extraEnv || {}),
    };
    const r = await spawnAsync(
      bin,
      ['generate', '--menu', st.menuPrefix, stack, appName, target],
      { cwd: runDir, env },
    );
    return {
      name: appName,
      stdout: r.stdout || '',
      stderr: r.stderr || '',
      status: r.status,
      target,
      appDir: path.join(target, appName),
      targetExists: fs.existsSync(target),
      logExists: fs.existsSync(logPath),
      loggedCommands: readLogLines(logPath),
    };
  }

  After(async function () {
    const st = this.ganbs;
    if (!st) return;
    if (st.server) {
      await new Promise((resolve) => st.server.close(resolve));
      st.server = null;
    }
    fs.rmSync(st.root, { recursive: true, force: true });
    this.ganbs = null;
  });

  Given(P + 'kogen-setup is built with a stand-in generator on PATH', { timeout: 60000 }, function () {
    ensureBinary();
    ensureState(this);
  });

  Given(P + 'a local menu server serves {string} with stand-in generator commands', async function (stack) {
    const st = ensureState(this);
    const body = JSON.stringify({
      starting_points: [
        {
          commands: {
            create: 'fake-gen create {{app}}',
            build: 'fake-gen build {{app}}',
            test: 'fake-gen test {{app}}',
            run: 'fake-gen run {{app}}',
          },
        },
      ],
    });
    const server = http.createServer((req, res) => {
      if (req.method === 'GET' && req.url === `/generators/${stack}.json`) {
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end(body);
        return;
      }
      res.writeHead(404);
      res.end('not found');
    });
    await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
    st.server = server;
    st.menuPrefix = `http://127.0.0.1:${server.address().port}/generators/`;
  });

  When(P + 'generate runs for stack {string} and app {string}', { timeout: 30000 }, async function (stack, appName) {
    const st = ensureState(this);
    st.last = await runGenerate(this, stack, appName);
  });

  When(P + 'generate runs for stack {string} with each unsafe app name:', { timeout: 30000 }, async function (stack, table) {
    const st = ensureState(this);
    st.unsafeRuns = [];
    for (const row of table.raw()) {
      st.unsafeRuns.push(await runGenerate(this, stack, row[0]));
    }
  });

  When(
    P + 'generate runs for stack {string} and app {string} with the generator rejecting {string} with {string}',
    { timeout: 30000 },
    async function (stack, appName, rejectName, rejectError) {
      const st = ensureState(this);
      st.last = await runGenerate(this, stack, appName, {
        FAKE_GEN_REJECT: rejectName,
        FAKE_GEN_ERROR: rejectError,
      });
    },
  );

  Then(P + 'generation succeeds and the recorded commands are:', function (table) {
    const st = this.ganbs;
    assert.ok(st && st.last, 'generate did not run');
    const expected = table.raw().map((row) => row[0]);
    checkSuccessResult(st.last.stdout, st.last.status, st.last.appDir, st.last.loggedCommands, expected);
  });

  Then(
    P + 'every unsafe name is refused with a message saying which characters are allowed, no command ran, and no target directory was created',
    function () {
      const st = this.ganbs;
      assert.ok(st && st.unsafeRuns.length > 0, 'no unsafe runs recorded');
      for (const item of st.unsafeRuns) {
        checkUnsafeRefusal(item);
      }
    },
  );

  Then(P + 'generation fails non-zero and prints the generator error {string}', function (expectedError) {
    const st = this.ganbs;
    assert.ok(st && st.last, 'generate did not run');
    checkGeneratorRefusal(
      st.last.stdout,
      st.last.stderr,
      st.last.status,
      expectedError,
      st.last.loggedCommands,
      st.last.name,
    );
  });
}
