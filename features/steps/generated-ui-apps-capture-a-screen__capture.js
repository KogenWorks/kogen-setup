const assert = require('node:assert/strict');
const cp = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');

// ---- pure checks, shared by the steps and the observer controls ----

function parseResult(stdout) {
  const value = JSON.parse(stdout);
  assert.ok(value !== null && typeof value === 'object' && !Array.isArray(value), 'stdout is not one JSON object: ' + stdout);
  assert.deepEqual(Object.keys(value).sort(), ['error', 'exit', 'path'], 'JSON keys differ: ' + stdout);
  return value;
}

function checkGenerateSuccess(stdout, status, appDir, loggedCommands, expectedCommands) {
  const value = parseResult(stdout);
  assert.equal(value.exit, 0, 'exit in ' + stdout);
  assert.equal(value.error, null, 'error in ' + stdout);
  assert.equal(typeof value.path, 'string', 'path in ' + stdout);
  assert.equal(fs.realpathSync(value.path), fs.realpathSync(appDir), 'path in ' + stdout);
  assert.equal(status, 0, 'process exit status');
  if (expectedCommands) {
    assert.deepEqual(loggedCommands, expectedCommands, `recorded commands differ: got ${JSON.stringify(loggedCommands)}, want ${JSON.stringify(expectedCommands)}`);
  }
}

function checkExecutableScript(scriptPath) {
  assert.ok(fs.existsSync(scriptPath), `missing capture script at ${scriptPath}`);
  const st = fs.statSync(scriptPath);
  assert.ok(st.isFile(), `capture script is not a regular file: ${scriptPath}`);
  assert.ok((st.mode & 0o111) !== 0, `capture script is not executable (mode ${st.mode.toString(8)}): ${scriptPath}`);
}

function countSentences(text) {
  const body = text
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line.length > 0 && !line.startsWith('#'))
    .join(' ');
  const parts = body
    .split(/[.!?](?:\s+|$)/)
    .map((s) => s.trim())
    .filter(Boolean);
  return parts.length;
}

function checkScriptsReadme(readmeText, kind) {
  assert.equal(typeof readmeText, 'string', 'README text missing');
  const trimmed = readmeText.trim();
  assert.ok(trimmed.length > 0, 'README text is empty');
  const sentences = countSentences(trimmed);
  assert.equal(sentences, 2, `README must contain two sentences, got ${sentences}: ${JSON.stringify(trimmed)}`);
  assert.match(trimmed, /acceptance/i, `README must mention acceptance steps: ${JSON.stringify(trimmed)}`);
  if (kind === 'ios') {
    assert.ok(trimmed.includes('-screen'), `iOS README must mention -screen: ${JSON.stringify(trimmed)}`);
  } else {
    assert.match(trimmed, /route/i, `web README must mention route: ${JSON.stringify(trimmed)}`);
  }
}

function checkIosCapture(run, expectedOutPath, screenName) {
  assert.equal(run.missing, false, 'scripts/capture-screen does not exist');
  assert.equal(run.status, 0, `iOS capture script exited ${run.status}: ${run.stderr}`);
  assert.ok(run.outExists, `expected output file missing: ${expectedOutPath}`);
  const launchIdx = run.calls.findIndex((args) => {
    if (args[0] !== 'simctl' || args[1] !== 'launch') return false;
    const screenIdx = args.indexOf('-screen');
    return screenIdx >= 3 && args[screenIdx + 1] === screenName && args.includes('booted');
  });
  assert.ok(launchIdx >= 0, `xcrun did not receive simctl launch with -screen ${screenName}: ${JSON.stringify(run.calls)}`);
  const shotIdx = run.calls.findIndex((args) => (
    args[0] === 'simctl'
    && args[1] === 'io'
    && args[2] === 'booted'
    && args[3] === 'screenshot'
    && args[args.length - 1] === expectedOutPath
  ));
  assert.ok(shotIdx >= 0, `xcrun did not receive simctl io booted screenshot ${expectedOutPath}: ${JSON.stringify(run.calls)}`);
  assert.ok(launchIdx < shotIdx, `xcrun launch (${launchIdx}) must happen before screenshot (${shotIdx}): ${JSON.stringify(run.calls)}`);
}

function checkSingleSentenceError(run, mustContain) {
  assert.equal(run.missing, false, 'scripts/capture-screen does not exist');
  assert.notEqual(run.status, 0, `expected non-zero exit, got 0 (stdout=${JSON.stringify(run.stdout)}, stderr=${JSON.stringify(run.stderr)})`);
  const errText = run.stderr.trim();
  assert.ok(errText.length > 0, 'stderr is empty on error');
  assert.ok(!errText.includes('\n'), `stderr must be one plain sentence, got multiple lines: ${JSON.stringify(errText)}`);
  assert.equal(countSentences(errText), 1, `stderr must be one plain sentence: ${JSON.stringify(errText)}`);
  if (mustContain) {
    assert.ok(errText.includes(mustContain), `stderr does not name ${JSON.stringify(mustContain)}: ${JSON.stringify(errText)}`);
  }
  assert.equal(run.filesWritten.length, 0, `expected no files written, got ${JSON.stringify(run.filesWritten)}`);
  assert.equal(run.calls.length, 0, `expected no tool call on invalid input, got ${JSON.stringify(run.calls)}`);
}

function hasViewport393x852(args) {
  if (args.includes('--viewport-size=393,852')) return true;
  const i = args.indexOf('--viewport-size');
  return i >= 0 && args[i + 1] === '393,852';
}

function checkBrowserCapture(run, expectedUrl, expectedOutPath) {
  assert.equal(run.missing, false, 'scripts/capture-screen does not exist');
  assert.equal(run.status, 0, `browser capture script exited ${run.status}: ${run.stderr}`);
  assert.ok(run.outExists, `expected output file missing: ${expectedOutPath}`);
  const match = run.calls.find((args) => (
    args[0] === 'playwright'
    && args[1] === 'screenshot'
    && hasViewport393x852(args)
    && args.includes(expectedUrl)
    && args[args.length - 1] === expectedOutPath
  ));
  assert.ok(
    match,
    `npx did not receive playwright screenshot with viewport 393,852, url ${expectedUrl}, out ${expectedOutPath}: ${JSON.stringify(run.calls)}`,
  );
}

function checkNoScriptsDir(appDir) {
  const scriptsDir = path.join(appDir, 'scripts');
  assert.equal(fs.existsSync(scriptsDir), false, `unexpected scripts directory at ${scriptsDir}`);
}

// ---- observer controls ----

if (require.main === module) {
  const tmp = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'guiacs-observer-')));
  const app = path.join(tmp, 'probe');
  const scriptPath = path.join(app, 'scripts', 'capture-screen');
  const nonExecPath = path.join(tmp, 'nonexec');
  const otherApp = path.join(tmp, 'go-app');
  fs.mkdirSync(path.join(app, 'scripts'), { recursive: true });
  fs.mkdirSync(otherApp, { recursive: true });
  fs.writeFileSync(scriptPath, '#!/bin/sh\n', { mode: 0o755 });
  fs.writeFileSync(nonExecPath, '#!/bin/sh\n', { mode: 0o644 });
  const outPng = path.join(tmp, 'home.png');

  const good = [
    () => checkGenerateSuccess(
      JSON.stringify({ exit: 0, path: app, error: null }),
      0,
      app,
      ['create probe', 'build probe', 'test probe', 'run probe'],
      ['create probe', 'build probe', 'test probe', 'run probe'],
    ),
    () => checkExecutableScript(scriptPath),
    () => checkScriptsReadme('The app must read the -screen launch argument. Acceptance steps call scripts/capture-screen.', 'ios'),
    () => checkScriptsReadme('The app must serve the route for each screen. Acceptance steps call scripts/capture-screen.', 'web'),
    () => checkIosCapture({
      missing: false,
      status: 0,
      stderr: '',
      outExists: true,
      calls: [
        ['simctl', 'launch', 'booted', 'com.example.probe', '-screen', 'home'],
        ['simctl', 'io', 'booted', 'screenshot', outPng],
      ],
    }, outPng, 'home'),
    () => checkSingleSentenceError({
      missing: false,
      status: 1,
      stdout: '',
      stderr: 'KOGEN_CAPTURE_DIR must be set.\n',
      filesWritten: [],
      calls: [],
    }, 'KOGEN_CAPTURE_DIR'),
    () => checkSingleSentenceError({
      missing: false,
      status: 1,
      stdout: '',
      stderr: 'Screen name must use only lowercase letters, digits, and hyphens.\n',
      filesWritten: [],
      calls: [],
    }, ''),
    () => checkBrowserCapture({
      missing: false,
      status: 0,
      stderr: '',
      outExists: true,
      calls: [['playwright', 'screenshot', '--viewport-size=393,852', 'http://127.0.0.1:3000/home', outPng]],
    }, 'http://127.0.0.1:3000/home', outPng),
    () => checkBrowserCapture({
      missing: false,
      status: 0,
      stderr: '',
      outExists: true,
      calls: [['playwright', 'screenshot', '--viewport-size', '393,852', 'http://127.0.0.1:8080/a/b', outPng]],
    }, 'http://127.0.0.1:8080/a/b', outPng),
    () => checkNoScriptsDir(otherApp),
  ];

  const bad = [
    () => checkExecutableScript(nonExecPath),
    () => checkExecutableScript(path.join(tmp, 'missing')),
    () => checkScriptsReadme('Only one sentence mentioning -screen and acceptance.', 'ios'),
    () => checkScriptsReadme('First sentence without flag. Second sentence mentions acceptance.', 'ios'),
    () => checkScriptsReadme('First sentence without path. Second sentence mentions acceptance.', 'web'),
    () => checkIosCapture({
      missing: false,
      status: 0,
      stderr: '',
      outExists: true,
      calls: [
        ['simctl', 'launch', 'booted', 'com.example.probe'],
        ['simctl', 'io', 'booted', 'screenshot', outPng],
      ],
    }, outPng, 'home'),
    () => checkIosCapture({
      missing: false,
      status: 0,
      stderr: '',
      outExists: true,
      calls: [
        ['simctl', 'io', 'booted', 'screenshot', outPng],
        ['simctl', 'launch', 'booted', 'com.example.probe', '-screen', 'home'],
      ],
    }, outPng, 'home'),
    () => checkSingleSentenceError({
      missing: false,
      status: 1,
      stdout: '',
      stderr: 'Missing capture directory.\n',
      filesWritten: [],
      calls: [],
    }, 'KOGEN_CAPTURE_DIR'),
    () => checkSingleSentenceError({
      missing: false,
      status: 0,
      stdout: '',
      stderr: '',
      filesWritten: [],
      calls: [],
    }, ''),
    () => checkSingleSentenceError({
      missing: false,
      status: 1,
      stdout: '',
      stderr: 'Bad name.\n',
      filesWritten: ['Home Page.png'],
      calls: [],
    }, ''),
    () => checkBrowserCapture({
      missing: false,
      status: 0,
      stderr: '',
      outExists: true,
      calls: [['playwright', 'screenshot', '--viewport-size=1280,720', 'http://127.0.0.1:3000/home', outPng]],
    }, 'http://127.0.0.1:3000/home', outPng),
    () => checkBrowserCapture({
      missing: false,
      status: 0,
      stderr: '',
      outExists: true,
      calls: [['playwright', 'screenshot', '--viewport-size=393,852', 'http://127.0.0.1:5173/home', outPng]],
    }, 'http://127.0.0.1:3000/home', outPng),
    () => checkNoScriptsDir(app),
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
      process.stderr.write('usage: node generated-ui-apps-capture-a-screen__capture.js good|bad\n');
      process.exit(2);
    }
  } finally {
    fs.rmSync(tmp, { recursive: true, force: true });
  }
} else {
  const { Given, When, Then, After } = require('@cucumber/cucumber');
  const P = 'generated-ui-apps-capture-a-screen: ';

  const FAKE_GEN = `#!/bin/sh
printf '%s\\n' "$*" >> "$FAKE_GEN_LOG"
if [ "$1" = "create" ]; then
  mkdir -p "$2"
fi
`;

  const FAKE_XCRUN = `#!/bin/sh
"$NODE_BIN" -e '
  const fs = require("node:fs");
  const args = process.argv.slice(1);
  fs.appendFileSync(process.env.FAKE_TOOL_LOG, JSON.stringify(args) + "\\n");
  if (args[0] === "simctl" && args[1] === "io" && args[2] === "booted" && args[3] === "screenshot" && args.length >= 5) {
    fs.writeFileSync(args[args.length - 1], "PNG");
  }
' -- "$@"
`;

  const FAKE_NPX = `#!/bin/sh
"$NODE_BIN" -e '
  const fs = require("node:fs");
  const args = process.argv.slice(1);
  fs.appendFileSync(process.env.FAKE_TOOL_LOG, JSON.stringify(args) + "\\n");
  if (args[0] === "playwright" && args[1] === "screenshot" && args.length >= 4) {
    fs.writeFileSync(args[args.length - 1], "PNG");
  }
' -- "$@"
`;

  let builtBin = null;
  const cleanupDirs = [];
  process.on('exit', () => {
    for (const d of cleanupDirs) fs.rmSync(d, { recursive: true, force: true });
  });

  function ensureBinary() {
    if (builtBin && fs.existsSync(builtBin)) return builtBin;
    const dir = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'guiacs-bin-')));
    cleanupDirs.push(dir);
    const binPath = path.join(dir, 'kogen-setup');
    const r = cp.spawnSync('go', ['build', '-o', binPath, './cmd/kogen-setup'], {
      cwd: process.cwd(),
      encoding: 'utf8',
      timeout: 100000,
    });
    assert.equal(r.status, 0, `go build failed: ${r.stderr || r.stdout}`);
    builtBin = binPath;
    return builtBin;
  }

  function ensureState(world) {
    if (!world.guiacs) {
      const root = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'guiacs-work-')));
      cleanupDirs.push(root);
      const bin = path.join(root, 'bin');
      fs.mkdirSync(bin, { recursive: true });
      fs.writeFileSync(path.join(bin, 'fake-gen'), FAKE_GEN, { mode: 0o755 });
      fs.writeFileSync(path.join(bin, 'xcrun'), FAKE_XCRUN, { mode: 0o755 });
      fs.writeFileSync(path.join(bin, 'npx'), FAKE_NPX, { mode: 0o755 });
      world.guiacs = {
        root,
        bin,
        server: null,
        menuPrefix: null,
        routes: {},
        runs: 0,
        last: null,
        iosRun: null,
        unsetRun: null,
        malformedRun: null,
        browserResults: {},
      };
    }
    return world.guiacs;
  }

  function startMenuServer(world, routes) {
    const st = ensureState(world);
    st.routes = routes;
    if (st.server) {
      return Promise.resolve();
    }
    return new Promise((resolve, reject) => {
      const server = http.createServer((req, res) => {
        const body = st.routes[req.url];
        if (!body) {
          res.writeHead(404);
          res.end('not found');
          return;
        }
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify(body));
      });
      server.on('error', reject);
      server.listen(0, '127.0.0.1', () => {
        st.server = server;
        st.menuPrefix = `http://127.0.0.1:${server.address().port}/generators/`;
        resolve();
      });
    });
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
      child.on('close', (status) => resolve({ stdout, stderr, status }));
    });
  }

  function readLines(filePath) {
    if (!fs.existsSync(filePath)) return [];
    const text = fs.readFileSync(filePath, 'utf8');
    if (!text) return [];
    return text.replace(/\n$/, '').split('\n');
  }

  function readJsonLines(filePath) {
    return readLines(filePath).map((line) => JSON.parse(line));
  }

  async function runGenerate(world, stack, appName) {
    const st = ensureState(world);
    const bin = ensureBinary();
    st.runs += 1;
    const runDir = path.join(st.root, `gen-${st.runs}`);
    fs.mkdirSync(runDir, { recursive: true });
    const target = path.join(runDir, 'target');
    const logPath = path.join(runDir, 'commands.log');
    const env = {
      ...process.env,
      PATH: `${st.bin}:${process.env.PATH || ''}`,
      FAKE_GEN_LOG: logPath,
    };
    const r = await spawnAsync(bin, ['generate', '--menu', st.menuPrefix, stack, appName, target], {
      cwd: runDir,
      env,
    });
    return {
      stack,
      appName,
      stdout: r.stdout,
      stderr: r.stderr,
      status: r.status,
      target,
      appDir: path.join(target, appName),
      loggedCommands: readLines(logPath),
    };
  }

  function runCaptureScript(world, appDir, relScript, args, opts) {
    const st = ensureState(world);
    st.runs += 1;
    const scriptPath = path.join(appDir, relScript);
    if (!fs.existsSync(scriptPath)) {
      return {
        missing: true,
        status: null,
        stdout: '',
        stderr: '',
        outPath: null,
        outExists: false,
        filesWritten: [],
        calls: [],
      };
    }
    const scratch = path.join(st.root, `cap-${st.runs}`);
    fs.mkdirSync(scratch, { recursive: true });
    const toolLog = path.join(scratch, 'tool.jsonl');
    const workDir = path.join(scratch, 'cwd');
    fs.mkdirSync(workDir, { recursive: true });
    const env = {
      PATH: `${st.bin}:${process.env.PATH || ''}`,
      NODE_BIN: process.execPath,
      FAKE_TOOL_LOG: toolLog,
    };
    let captureDir = null;
    if (opts.setCaptureDir) {
      captureDir = path.join(scratch, 'captures');
      fs.mkdirSync(captureDir, { recursive: true });
      env.KOGEN_CAPTURE_DIR = captureDir;
    }
    if (opts.appUrl !== undefined) {
      env.KOGEN_APP_URL = opts.appUrl;
    }
    const r = cp.spawnSync(scriptPath, args, {
      cwd: workDir,
      env,
      encoding: 'utf8',
      timeout: 30000,
    });
    const outPath = captureDir && args[0] ? path.join(captureDir, `${args[0]}.png`) : null;
    const filesWritten = [
      ...(captureDir ? fs.readdirSync(captureDir) : []),
      ...fs.readdirSync(workDir),
    ];
    return {
      missing: false,
      status: r.status,
      stdout: r.stdout || '',
      stderr: r.stderr || '',
      outPath,
      outExists: outPath ? fs.existsSync(outPath) : false,
      filesWritten,
      calls: readJsonLines(toolLog),
    };
  }

  function readAppReadme(appDir) {
    const scriptsReadme = path.join(appDir, 'scripts', 'README.md');
    if (fs.existsSync(scriptsReadme)) return fs.readFileSync(scriptsReadme, 'utf8');
    const rootReadme = path.join(appDir, 'README.md');
    if (fs.existsSync(rootReadme)) return fs.readFileSync(rootReadme, 'utf8');
    return null;
  }

  After(async function () {
    const st = this.guiacs;
    if (!st) return;
    if (st.server) {
      await new Promise((resolve) => st.server.close(resolve));
      st.server = null;
    }
    this.guiacs = null;
  });

  Given(P + 'kogen-setup is built with stand-in generator tools on PATH', { timeout: 110000 }, function () {
    ensureBinary();
    ensureState(this);
  });

  Given(P + 'a local menu server serves {string} with stand-in generator commands', function (stack) {
    return startMenuServer(this, {
      [`/generators/${stack}.json`]: {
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
      },
    });
  });

  Given(P + 'a local menu server serves browser stacks {string}, {string} and {string}', function (s1, s2, s3) {
    const namedRecipe = {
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
    };
    const unnamedList = {
      starting_points: [
        {
          commands: [
            'fake-gen create {{app}}',
            'cd {{app}}',
            'fake-gen build {{app}}',
          ],
        },
      ],
    };
    return startMenuServer(this, {
      [`/generators/${s1}.json`]: namedRecipe,
      [`/generators/${s2}.json`]: unnamedList,
      [`/generators/${s3}.json`]: namedRecipe,
    });
  });

  Given(P + 'generate has run for stack {string} and app {string}', { timeout: 60000 }, async function (stack, appName) {
    const st = ensureState(this);
    st.last = await runGenerate(this, stack, appName);
    checkGenerateSuccess(st.last.stdout, st.last.status, st.last.appDir, st.last.loggedCommands, null);
  });

  When(P + 'generate runs for stack {string} and app {string}', { timeout: 60000 }, async function (stack, appName) {
    const st = ensureState(this);
    st.last = await runGenerate(this, stack, appName);
  });

  When(P + '{string} runs for screen {string} with a stand-in xcrun and a fresh KOGEN_CAPTURE_DIR', { timeout: 60000 }, function (relScript, screenName) {
    const st = ensureState(this);
    st.iosRun = runCaptureScript(this, st.last.appDir, relScript, [screenName], { setCaptureDir: true });
    st.iosScreen = screenName;
  });

  When(P + '{string} runs with KOGEN_CAPTURE_DIR unset for screen {string} and with KOGEN_CAPTURE_DIR set for malformed screen {string}', { timeout: 60000 }, function (relScript, validScreen, badScreen) {
    const st = ensureState(this);
    st.unsetRun = runCaptureScript(this, st.last.appDir, relScript, [validScreen], { setCaptureDir: false });
    st.malformedRun = runCaptureScript(this, st.last.appDir, relScript, [badScreen], { setCaptureDir: true });
  });

  When(P + 'generate runs for those browser stacks and their capture scripts run with a stand-in npx', { timeout: 90000 }, async function () {
    const st = ensureState(this);
    st.browserResults = {};
    for (const stack of ['typescript-next-node', 'typescript-react-vite-browser', 'elixir-phoenix-liveview']) {
      const gen = await runGenerate(this, stack, 'probe');
      checkGenerateSuccess(gen.stdout, gen.status, gen.appDir, gen.loggedCommands, null);
      const defaultRun = runCaptureScript(this, gen.appDir, 'scripts/capture-screen', ['home'], { setCaptureDir: true });
      let overrideRun = null;
      if (stack === 'typescript-next-node') {
        overrideRun = runCaptureScript(this, gen.appDir, 'scripts/capture-screen', ['home', '/a/b'], {
          setCaptureDir: true,
          appUrl: 'http://127.0.0.1:8080',
        });
      }
      st.browserResults[stack] = { gen, defaultRun, overrideRun };
    }
  });

  Then(P + 'generation succeeds with the expected recorded commands:', function (table) {
    const st = this.guiacs;
    const expected = table.raw().map((row) => row[0]);
    checkGenerateSuccess(st.last.stdout, st.last.status, st.last.appDir, st.last.loggedCommands, expected);
  });

  Then(P + 'the generated app contains an executable {string} and a two-sentence iOS scripts README', function (relScript) {
    const st = this.guiacs;
    checkExecutableScript(path.join(st.last.appDir, relScript));
    checkScriptsReadme(readAppReadme(st.last.appDir), 'ios');
  });

  Then(P + 'the script exits 0, writes {string} in KOGEN_CAPTURE_DIR, and xcrun saw launch argument {string} {string} before {string}', function (fileName, flag, screenName, shotCmd) {
    const st = this.guiacs;
    assert.equal(flag, '-screen');
    assert.equal(shotCmd, 'simctl io booted screenshot');
    const expectedOut = st.iosRun.outPath ? path.join(path.dirname(st.iosRun.outPath), fileName) : fileName;
    checkIosCapture(st.iosRun, expectedOut, screenName);
  });

  Then(P + 'the unset-directory run exits non-zero with one plain stderr sentence naming {string} and writes no file', function (varName) {
    checkSingleSentenceError(this.guiacs.unsetRun, varName);
  });

  Then(P + 'the malformed-name run exits non-zero with one plain stderr sentence and writes no file', function () {
    checkSingleSentenceError(this.guiacs.malformedRun, '');
  });

  Then(P + '{string} writes {string} using viewport 393 by 852 at {string} and with KOGEN_APP_URL {string} and route {string} uses {string}', function (stack, fileName, defaultUrl, appUrl, route, overrideUrl) {
    const entry = this.guiacs.browserResults[stack];
    assert.ok(entry, `missing browser result for ${stack}`);
    checkExecutableScript(path.join(entry.gen.appDir, 'scripts', 'capture-screen'));
    const defaultOut = entry.defaultRun.outPath ? path.join(path.dirname(entry.defaultRun.outPath), fileName) : fileName;
    checkBrowserCapture(entry.defaultRun, defaultUrl, defaultOut);
    const overrideOut = entry.overrideRun.outPath ? path.join(path.dirname(entry.overrideRun.outPath), fileName) : fileName;
    checkBrowserCapture(entry.overrideRun, overrideUrl, overrideOut);
  });

  Then(P + '{string} writes {string} using viewport 393 by 852 at {string}', function (stack, fileName, expectedUrl) {
    const entry = this.guiacs.browserResults[stack];
    assert.ok(entry, `missing browser result for ${stack}`);
    checkExecutableScript(path.join(entry.gen.appDir, 'scripts', 'capture-screen'));
    const out = entry.defaultRun.outPath ? path.join(path.dirname(entry.defaultRun.outPath), fileName) : fileName;
    checkBrowserCapture(entry.defaultRun, expectedUrl, out);
  });

  Then(P + 'each generated browser app has a two-sentence web scripts README', function () {
    for (const stack of ['typescript-next-node', 'typescript-react-vite-browser', 'elixir-phoenix-liveview']) {
      const entry = this.guiacs.browserResults[stack];
      assert.ok(entry, `missing browser result for ${stack}`);
      checkScriptsReadme(readAppReadme(entry.gen.appDir), 'web');
    }
  });

  Then(P + 'generation succeeds and leaves no {string} directory in the generated app', function (dirName) {
    const st = this.guiacs;
    assert.equal(dirName, 'scripts');
    checkGenerateSuccess(st.last.stdout, st.last.status, st.last.appDir, st.last.loggedCommands, null);
    checkNoScriptsDir(st.last.appDir);
  });
}
