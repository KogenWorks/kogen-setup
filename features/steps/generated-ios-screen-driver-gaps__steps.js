'use strict';

const assert = require('node:assert/strict');
const { spawn, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');
const { After, Given, Then, When } = require('@cucumber/cucumber');

const REPO_ROOT = process.cwd();

function makeTempDir(prefix) {
  const base = process.env.TMPDIR || os.tmpdir();
  return fs.mkdtempSync(path.join(base, prefix));
}

function buildBinary(tmpDir) {
  const binPath = path.join(tmpDir, 'kogen-setup');
  const res = spawnSync('go', ['build', '-o', binPath, './cmd/kogen-setup'], {
    cwd: REPO_ROOT,
    encoding: 'utf8',
  });
  assert.equal(
    res.status,
    0,
    `go build kogen-setup failed (exit ${res.status}):\n${res.stdout}\n${res.stderr}`
  );
  return binPath;
}

function startStandInMenu(commands) {
  return new Promise((resolve, reject) => {
    const server = http.createServer((req, res) => {
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({ starting_points: [{ commands }] }));
    });
    server.on('error', reject);
    server.listen(0, '127.0.0.1', () => {
      const addr = server.address();
      resolve({ server, url: `http://127.0.0.1:${addr.port}` });
    });
  });
}

function runCommandAsync(cmd, args, opts) {
  return new Promise((resolve) => {
    const child = spawn(cmd, args, {
      ...opts,
      stdio: ['ignore', 'pipe', 'pipe'],
    });
    let stdout = '';
    let stderr = '';
    child.stdout.on('data', (d) => { stdout += d.toString(); });
    child.stderr.on('data', (d) => { stderr += d.toString(); });
    child.on('close', (code, signal) => {
      resolve({ status: code, signal, stdout, stderr });
    });
  });
}

async function generateApp(binPath, tmpDir, targetName, commands) {
  const targetDir = path.join(tmpDir, targetName);
  const menu = await startStandInMenu(commands);
  try {
    const res = await runCommandAsync(
      binPath,
      ['generate', '--menu', menu.url, 'swift-swiftui-ios', 'probe', targetDir],
      { cwd: tmpDir, env: process.env }
    );
    assert.equal(
      res.status,
      0,
      `kogen-setup generate failed (exit ${res.status}):\n${res.stdout}\n${res.stderr}`
    );
    const parsed = JSON.parse(res.stdout);
    assert.equal(parsed.exit, 0);
    assert.ok(fs.existsSync(parsed.path), `generated app dir missing: ${parsed.path}`);
    return parsed.path;
  } finally {
    await new Promise((r) => menu.server.close(r));
  }
}

function findBalancedBlock(text, startIdx) {
  const openIdx = text.indexOf('{', startIdx);
  if (openIdx < 0) return null;
  let depth = 0;
  for (let i = openIdx; i < text.length; i += 1) {
    const ch = text[i];
    if (ch === '{') depth += 1;
    else if (ch === '}') {
      depth -= 1;
      if (depth === 0) return { openIdx, closeIdx: i };
    }
  }
  return null;
}

function hasAppTerminateInDefer(swiftSource) {
  let idx = 0;
  while (true) {
    const pos = swiftSource.indexOf('defer', idx);
    if (pos < 0) return false;
    const after = swiftSource.slice(pos + 'defer'.length);
    if (/^\s*\{/.test(after)) {
      const block = findBalancedBlock(swiftSource, pos);
      if (block && swiftSource.slice(block.openIdx, block.closeIdx + 1).includes('app.terminate()')) {
        return true;
      }
    }
    idx = pos + 5;
  }
}

function copyRepoForGenerateTests(destDir) {
  fs.mkdirSync(destDir, { recursive: true });
  for (const name of ['go.mod', 'go.sum', 'README.md']) {
    fs.copyFileSync(path.join(REPO_ROOT, name), path.join(destDir, name));
  }
  fs.cpSync(path.join(REPO_ROOT, 'generate'), path.join(destDir, 'generate'), { recursive: true });
}

function runGoTestCaptureScripts(cwd) {
  const res = spawnSync(
    'go',
    ['test', '-v', '-count=1', './generate', '-run', '^TestCaptureScriptsGenerated$'],
    { cwd, encoding: 'utf8', env: process.env }
  );
  return {
    status: res.status,
    stdout: res.stdout || '',
    stderr: res.stderr || '',
  };
}

After(function () {
  if (this.pidsToKill) {
    for (const pid of this.pidsToKill) {
      if (pid > 0) {
        try { process.kill(pid, 'SIGKILL'); } catch {}
      }
    }
  }
  if (this.tmpDirs) {
    for (const dir of this.tmpDirs) {
      fs.rmSync(dir, { recursive: true, force: true });
    }
  }
});

Given(
  'generated-ios-screen-driver-gaps: a swift-swiftui-ios app generated with a local stand-in menu',
  { timeout: 60000 },
  async function () {
    this.tmpDirs = [];
    this.pidsToKill = [];
    const tmpDir = makeTempDir('kogen-screen-gaps-');
    this.tmpDirs.push(tmpDir);
    const binPath = buildBinary(tmpDir);
    this.tmpDir = tmpDir;
    this.appDir = await generateApp(binPath, tmpDir, 'target', ['mkdir -p {{app}}']);
  }
);

Given(
  'generated-ios-screen-driver-gaps: swift-swiftui-ios apps generated with named and unnamed commands against a local stand-in menu',
  { timeout: 60000 },
  async function () {
    this.tmpDirs = [];
    this.pidsToKill = [];
    const tmpDir = makeTempDir('kogen-screen-gaps-');
    this.tmpDirs.push(tmpDir);
    const binPath = buildBinary(tmpDir);
    this.tmpDir = tmpDir;
    this.namedAppDir = await generateApp(binPath, tmpDir, 'named', {
      create: 'mkdir -p {{app}}',
      build: 'true',
      test: 'true',
      run: 'true',
    });
    this.unnamedAppDir = await generateApp(binPath, tmpDir, 'unnamed', ['mkdir -p {{app}}']);
  }
);

When(
  'generated-ios-screen-driver-gaps: generated driver.js runs under KOGEN_NODE with shimmed tools and a fake runner posting malformed and valid \\/result replies',
  { timeout: 60000 },
  async function () {
    const nodeBin = process.env.KOGEN_NODE || process.execPath;
    const shimDir = path.join(this.tmpDir, 'shims-result');
    fs.mkdirSync(shimDir, { recursive: true });

    const fakeRunnerPath = path.join(this.tmpDir, 'fake-runner.js');
    const repliesFile = path.join(this.tmpDir, 'replies.json');
    const sampleElements = [
      { id: 'app', label: '', value: '', parent: -1, x: 0, y: 0, width: 393, height: 852 },
      { id: 'hero', label: 'Hero', value: '', parent: 0, x: 16, y: 80, width: 200, height: 40 },
    ];
    const replyScript = [
      { raw: '[]' },
      { raw: '{}' },
      { withId: { elements: 'not-an-array' } },
      { withId: { elements: [] } },
      { raw: '[]' },
      { raw: '{}' },
      { withId: { elements: 42 } },
      { withId: { elements: sampleElements } },
      { withId: { error: 'snapshot boom' } },
      { withId: { error: 'launch boom' } },
    ];
    fs.writeFileSync(repliesFile, JSON.stringify(replyScript));

    fs.writeFileSync(
      fakeRunnerPath,
      `'use strict';
const fs = require('node:fs');
const http = require('node:http');

const baseUrl = process.env.TEST_RUNNER_SCREEN_CONTROL_URL;
const queue = JSON.parse(fs.readFileSync(process.env.FAKE_REPLIES_FILE, 'utf8'));

function request(method, pathname, body) {
  return new Promise((resolve, reject) => {
    const u = new URL(pathname, baseUrl);
    const headers = body !== undefined
      ? { 'Content-Type': 'application/json', 'Content-Length': Buffer.byteLength(body) }
      : {};
    const req = http.request({ hostname: u.hostname, port: u.port, path: u.pathname, method, headers }, (res) => {
      let data = '';
      res.on('data', (c) => { data += c.toString(); });
      res.on('end', () => resolve({ status: res.statusCode, body: data }));
    });
    req.on('error', reject);
    if (body !== undefined) req.end(body);
    else req.end();
  });
}

(async () => {
  while (true) {
    let next;
    try {
      next = await request('GET', '/next');
    } catch {
      process.exit(0);
    }
    if (next.status === 204) {
      await new Promise((r) => setTimeout(r, 15));
      continue;
    }
    const cmd = JSON.parse(next.body);
    if (cmd.action === 'quit') process.exit(0);
    const spec = queue.shift();
    if (!spec) process.exit(0);
    const payload = spec.raw !== undefined
      ? spec.raw
      : JSON.stringify({ id: cmd.id, ...spec.withId });
    await request('POST', '/result', payload);
  }
})();
`
    );

    fs.writeFileSync(path.join(shimDir, 'xcodegen'), '#!/bin/sh\nexit 0\n', { mode: 0o755 });
    fs.writeFileSync(path.join(shimDir, 'plutil'), '#!/bin/sh\nprintf "com.example.probe\\n"\nexit 0\n', { mode: 0o755 });
    fs.writeFileSync(
      path.join(shimDir, 'xcrun'),
      `#!/bin/sh
if [ "$1" = "simctl" ] && [ "$2" = "list" ]; then
  printf '{"devices":{"com.apple.CoreSimulator.SimRuntime.iOS-27-2":[{"name":"iPhone 17","udid":"FAKE-UDID","state":"Booted","isAvailable":true}]}}\\n'
  exit 0
fi
exit 0
`,
      { mode: 0o755 }
    );
    fs.writeFileSync(
      path.join(shimDir, 'xcodebuild'),
      `#!/bin/sh
for arg in "$@"; do
  if [ "$arg" = "test-without-building" ]; then
    exec "$FAKE_NODE" "$FAKE_RUNNER_SCRIPT"
  fi
  if [ "$arg" = "build-for-testing" ]; then
    mkdir -p build/screen-driver/derived/Build/Products
    touch build/screen-driver/derived/Build/Products/fake.xctestrun
    exit 0
  fi
done
mkdir -p build/Build/Products/Debug-iphonesimulator/probe.app
touch build/Build/Products/Debug-iphonesimulator/probe.app/Info.plist
exit 0
`,
      { mode: 0o755 }
    );

    const driverPath = path.join(this.appDir, 'features/screen/driver.js');
    const outFile = path.join(this.tmpDir, 'result-outcomes.json');
    const runnerCode = `'use strict';
const fs = require('node:fs');
const driver = require(${JSON.stringify(driverPath)});

function withTimeout(promise, ms) {
  return Promise.race([
    promise,
    new Promise((_, reject) => setTimeout(() => reject(new Error('TIMEOUT_WAITING_FOR_RESULT')), ms)),
  ]);
}

async function runCase(name, fn) {
  try {
    const value = await withTimeout(fn(), 1500);
    return { name, ok: true, value };
  } catch (err) {
    return { name, ok: false, error: err && err.message ? err.message : String(err) };
  }
}

(async () => {
  const outcomes = [];
  const cases = [
    ['launch_array', () => driver.launch('home')],
    ['launch_empty_obj', () => driver.launch('home')],
    ['launch_non_array_elements', () => driver.launch('home')],
    ['launch_valid', () => driver.launch('home')],
    ['snapshot_array', () => driver.snapshot()],
    ['snapshot_empty_obj', () => driver.snapshot()],
    ['snapshot_non_array_elements', () => driver.snapshot()],
    ['snapshot_valid', () => driver.snapshot()],
    ['snapshot_error', () => driver.snapshot()],
    ['launch_error', () => driver.launch('home')],
  ];
  try {
    for (const [name, fn] of cases) {
      const outcome = await runCase(name, fn);
      outcomes.push(outcome);
      if (!outcome.ok && outcome.error === 'TIMEOUT_WAITING_FOR_RESULT') break;
    }
  } finally {
    fs.writeFileSync(${JSON.stringify(outFile)}, JSON.stringify(outcomes));
    await Promise.race([driver.stop(), new Promise((r) => setTimeout(r, 1500))]);
    process.exit(0);
  }
})();
`;

    this.sampleElements = sampleElements;
    this.resultRun = await runCommandAsync(nodeBin, ['-e', runnerCode], {
      cwd: this.appDir,
      env: {
        ...process.env,
        PATH: `${shimDir}:${process.env.PATH}`,
        FAKE_NODE: nodeBin,
        FAKE_RUNNER_SCRIPT: fakeRunnerPath,
        FAKE_REPLIES_FILE: repliesFile,
      },
    });
    this.resultOutcomes = fs.existsSync(outFile)
      ? JSON.parse(fs.readFileSync(outFile, 'utf8'))
      : [];
  }
);

Then(
  'generated-ios-screen-driver-gaps: array, empty-object, and non-array elements replies reject launch and snapshot with an invalid-reply error while elements replies resolve and error replies reject with that error',
  function () {
    assert.equal(
      this.resultRun.status,
      0,
      `driver test process failed (exit ${this.resultRun.status}):\n${this.resultRun.stdout}\n${this.resultRun.stderr}`
    );
    const byName = new Map(this.resultOutcomes.map((o) => [o.name, o]));
    for (const invalidCase of [
      'launch_array',
      'launch_empty_obj',
      'launch_non_array_elements',
      'snapshot_array',
      'snapshot_empty_obj',
      'snapshot_non_array_elements',
    ]) {
      const got = byName.get(invalidCase);
      assert.ok(got, `missing outcome for ${invalidCase}; outcomes: ${JSON.stringify(this.resultOutcomes)}`);
      assert.equal(
        got.ok,
        false,
        `${invalidCase} must reject with an invalid-reply error, but resolved with ${JSON.stringify(got.value)}`
      );
      assert.notEqual(
        got.error,
        'TIMEOUT_WAITING_FOR_RESULT',
        `${invalidCase} hung instead of rejecting with an invalid-reply error`
      );
      assert.match(
        got.error,
        /invalid/i,
        `${invalidCase} error ${JSON.stringify(got.error)} must indicate an invalid reply`
      );
    }

    const launchValid = byName.get('launch_valid');
    assert.ok(launchValid && launchValid.ok === true, `launch_valid failed: ${JSON.stringify(launchValid)}`);

    const snapValid = byName.get('snapshot_valid');
    assert.ok(snapValid && snapValid.ok === true, `snapshot_valid failed: ${JSON.stringify(snapValid)}`);
    assert.deepEqual(snapValid.value, this.sampleElements);

    const snapErr = byName.get('snapshot_error');
    assert.ok(snapErr && snapErr.ok === false, `snapshot_error must reject: ${JSON.stringify(snapErr)}`);
    assert.ok(
      snapErr.error.includes('snapshot boom'),
      `snapshot_error got ${JSON.stringify(snapErr.error)}; want 'snapshot boom'`
    );

    const launchErr = byName.get('launch_error');
    assert.ok(launchErr && launchErr.ok === false, `launch_error must reject: ${JSON.stringify(launchErr)}`);
    assert.ok(
      launchErr.error.includes('launch boom'),
      `launch_error got ${JSON.stringify(launchErr.error)}; want 'launch boom'`
    );
  }
);

When(
  'generated-ios-screen-driver-gaps: simctl bootstatus fails while app xcodegen has exited 0 with stdout closing only after launch rejects',
  { timeout: 60000 },
  async function () {
    const nodeBin = process.env.KOGEN_NODE || process.execPath;
    const shimDir = path.join(this.tmpDir, 'shims-prep');
    fs.mkdirSync(shimDir, { recursive: true });

    const appXcodegenExited = path.join(this.tmpDir, 'app-xcodegen-exited');
    const runnerBuildPidFile = path.join(this.tmpDir, 'runner-build.pid');
    const holderPidFile = path.join(this.tmpDir, 'holder.pid');
    const releaseFile = path.join(this.tmpDir, 'release-stdout');
    const appXcodebuildLog = path.join(this.tmpDir, 'app-xcodebuild.log');
    const outFile = path.join(this.tmpDir, 'prep-outcome.json');

    fs.writeFileSync(path.join(shimDir, 'plutil'), '#!/bin/sh\nprintf "com.example.probe\\n"\nexit 0\n', { mode: 0o755 });
    fs.writeFileSync(
      path.join(shimDir, 'xcodegen'),
      `#!/bin/sh
for arg in "$@"; do
  if [ "$arg" = "--spec" ]; then
    exit 0
  fi
done
"$FAKE_NODE" -e '
  const fs = require("node:fs");
  const { spawn } = require("node:child_process");
  const holder = spawn(process.execPath, ["-e", \`
    const fs = require("node:fs");
    const f = process.env.RELEASE_FILE;
    const t = setInterval(() => {
      if (fs.existsSync(f)) { clearInterval(t); process.exit(0); }
    }, 20);
    setTimeout(() => process.exit(0), 10000);
  \`], { detached: true, stdio: ["ignore", 1, "ignore"], env: process.env });
  fs.writeFileSync(process.env.HOLDER_PID_FILE, String(holder.pid));
  holder.unref();
'
echo ok > "$APP_XCODEGEN_EXITED"
exit 0
`,
      { mode: 0o755 }
    );
    fs.writeFileSync(
      path.join(shimDir, 'xcodebuild'),
      `#!/bin/sh
for arg in "$@"; do
  if [ "$arg" = "build-for-testing" ]; then
    echo $$ > "$RUNNER_BUILD_PID_FILE"
    sleep 60
    exit 0
  fi
done
printf '%s\\n' "$*" >> "$APP_XCODEBUILD_LOG"
exit 0
`,
      { mode: 0o755 }
    );
    fs.writeFileSync(
      path.join(shimDir, 'xcrun'),
      `#!/bin/sh
if [ "$1" = "simctl" ] && [ "$2" = "list" ]; then
  printf '{"devices":{"com.apple.CoreSimulator.SimRuntime.iOS-27-2":[{"name":"iPhone 17","udid":"FAKE-UDID","state":"Booted","isAvailable":true}]}}\\n'
  exit 0
fi
if [ "$1" = "simctl" ] && [ "$2" = "bootstatus" ]; then
  i=0
  while [ $i -lt 200 ]; do
    if [ -f "$APP_XCODEGEN_EXITED" ] && [ -f "$RUNNER_BUILD_PID_FILE" ]; then
      echo "error: bootstatus failed" >&2
      exit 1
    fi
    sleep 0.02
    i=$((i + 1))
  done
  echo "error: timed out waiting for sibling shims" >&2
  exit 1
fi
exit 0
`,
      { mode: 0o755 }
    );

    const driverPath = path.join(this.appDir, 'features/screen/driver.js');
    const runnerCode = `'use strict';
const fs = require('node:fs');
const driver = require(${JSON.stringify(driverPath)});

process.on('unhandledRejection', () => {});

function isAlive(pid) {
  if (!pid || pid <= 0) return false;
  try {
    process.kill(pid, 0);
    return true;
  } catch (err) {
    return err.code !== 'ESRCH';
  }
}

(async () => {
  const result = {
    launchRejected: false,
    runnerBuildPid: 0,
    runnerBuildAliveAfterReject: true,
    holderPid: 0,
    appXcodebuildSpawned: false,
    appXcodebuildLog: '',
  };
  try {
    await driver.launch('home');
  } catch (err) {
    result.launchRejected = true;
    result.error = err && err.message ? err.message : String(err);
  }
  await new Promise((r) => setTimeout(r, 120));
  if (fs.existsSync(process.env.RUNNER_BUILD_PID_FILE)) {
    result.runnerBuildPid = Number(fs.readFileSync(process.env.RUNNER_BUILD_PID_FILE, 'utf8').trim()) || 0;
  }
  if (fs.existsSync(process.env.HOLDER_PID_FILE)) {
    result.holderPid = Number(fs.readFileSync(process.env.HOLDER_PID_FILE, 'utf8').trim()) || 0;
  }
  result.runnerBuildAliveAfterReject = isAlive(result.runnerBuildPid);

  fs.writeFileSync(process.env.RELEASE_FILE, 'go');
  const deadline = Date.now() + 3000;
  while (Date.now() < deadline && isAlive(result.holderPid)) {
    await new Promise((r) => setTimeout(r, 20));
  }
  await new Promise((r) => setTimeout(r, 250));

  if (fs.existsSync(process.env.APP_XCODEBUILD_LOG)) {
    result.appXcodebuildLog = fs.readFileSync(process.env.APP_XCODEBUILD_LOG, 'utf8');
    result.appXcodebuildSpawned = result.appXcodebuildLog.trim().length > 0;
  }
  fs.writeFileSync(${JSON.stringify(outFile)}, JSON.stringify(result));
  process.exit(0);
})();
`;

    this.prepRun = await runCommandAsync(nodeBin, ['-e', runnerCode], {
      cwd: this.appDir,
      env: {
        ...process.env,
        PATH: `${shimDir}:${process.env.PATH}`,
        FAKE_NODE: nodeBin,
        APP_XCODEGEN_EXITED: appXcodegenExited,
        RUNNER_BUILD_PID_FILE: runnerBuildPidFile,
        HOLDER_PID_FILE: holderPidFile,
        RELEASE_FILE: releaseFile,
        APP_XCODEBUILD_LOG: appXcodebuildLog,
      },
    });
    this.prepOutcome = fs.existsSync(outFile)
      ? JSON.parse(fs.readFileSync(outFile, 'utf8'))
      : null;
    if (this.prepOutcome) {
      this.pidsToKill.push(this.prepOutcome.runnerBuildPid, this.prepOutcome.holderPid);
    }
  }
);

Then(
  'generated-ios-screen-driver-gaps: the runner build process is killed and xcodebuild is never spawned after xcodegen closes',
  function () {
    assert.equal(
      this.prepRun.status,
      0,
      `preparation race test failed (exit ${this.prepRun.status}):\n${this.prepRun.stdout}\n${this.prepRun.stderr}`
    );
    assert.ok(this.prepOutcome, 'preparation outcome missing');
    assert.equal(this.prepOutcome.launchRejected, true, 'launch must reject when simctl bootstatus fails');
    assert.ok(this.prepOutcome.runnerBuildPid > 0, 'runner build shim never started');
    assert.equal(
      this.prepOutcome.runnerBuildAliveAfterReject,
      false,
      `runner build process ${this.prepOutcome.runnerBuildPid} was not killed after preparation failed`
    );
    assert.equal(
      this.prepOutcome.appXcodebuildSpawned,
      false,
      `xcodebuild was spawned after xcodegen closed: ${JSON.stringify(this.prepOutcome.appXcodebuildLog)}`
    );
  }
);

When(
  'generated-ios-screen-driver-gaps: the generated README and ScreenDriverUITests are inspected and TestCaptureScriptsGenerated is run on the repo and on temporary copies reverting each fix',
  { timeout: 110000 },
  function () {
    this.appChecks = [
      { kind: 'named', dir: this.namedAppDir },
      { kind: 'unnamed', dir: this.unnamedAppDir },
    ].map(({ kind, dir }) => ({
      kind,
      readme: fs.readFileSync(path.join(dir, 'features/screen/README.md'), 'utf8'),
      uiTests: fs.readFileSync(path.join(dir, 'features/screen/driver/ScreenDriverUITests.swift'), 'utf8'),
    }));

    this.repoGoTest = runGoTestCaptureScripts(REPO_ROOT);

    const copyDir = path.join(this.tmpDir, 'repo-copy');
    copyRepoForGenerateTests(copyDir);

    const mutations = [
      {
        name: 'revert-result-validation',
        rel: 'generate/templates/screen/driver.js',
        mutate(src) {
          const idx = src.indexOf("if (request.url === '/result'");
          if (idx < 0) return src;
          const block = findBalancedBlock(src, idx);
          if (!block) return src;
          const replacement = `if (request.url === '/result' && pending && pending.sent) {
      try {
        const parsed = JSON.parse(body);
        if (parsed && typeof parsed === 'object') {
          const current = pending;
          pending = null;
          current.resolve(parsed);
        }
      } catch {}
    }`;
          return src.slice(0, idx) + replacement + src.slice(block.closeIdx + 1);
        },
      },
      {
        name: 'revert-stopping-guard',
        rel: 'generate/templates/screen/driver.js',
        mutate(src) {
          const catchIdx = src.indexOf('.catch(');
          if (catchIdx < 0) return src;
          const block = findBalancedBlock(src, catchIdx);
          if (!block) return src;
          const body = src.slice(block.openIdx, block.closeIdx + 1);
          const reverted = body.replace(/^.*stopping\s*=\s*true;?\s*\n?/gm, '');
          return src.slice(0, block.openIdx) + reverted + src.slice(block.closeIdx + 1);
        },
      },
      {
        name: 'revert-control-url-host',
        rel: 'generate/templates/screen/driver/ScreenDriverUITests.swift',
        mutate(src) {
          return src.replace(
            /(let environment = ProcessInfo\.processInfo\.environment\n)[\s\S]*?(\s*let next = )/,
            '$1        let control = environment["SCREEN_CONTROL_URL"] ?? ""\n$2'
          );
        },
      },
      {
        name: 'revert-readme-duplicated',
        rel: 'generate/templates/screen/README.md',
        mutate(src) {
          return src.replace(
            /an identifier that is empty or duplicated[^.]*\./i,
            'an identifier that is absent, duplicated or zero-sized fails every sentence except "is not shown", which passes when no non-zero element has that identifier. An empty identifier fails every sentence.'
          );
        },
      },
      {
        name: 'revert-same-left-edge-tolerance',
        rel: 'generate/templates/screen/README.md',
        mutate(src) {
          return src.replace('Exact numbers and "same left edge"', 'Exact numbers');
        },
      },
      {
        name: 'revert-defer-terminate',
        rel: 'generate/templates/screen/driver/ScreenDriverUITests.swift',
        mutate(src) {
          let idx = 0;
          while (true) {
            const pos = src.indexOf('defer', idx);
            if (pos < 0) return src;
            const after = src.slice(pos + 'defer'.length);
            if (/^\s*\{/.test(after)) {
              const block = findBalancedBlock(src, pos);
              if (block && src.slice(block.openIdx, block.closeIdx + 1).includes('app.terminate()')) {
                const inner = src.slice(block.openIdx + 1, block.closeIdx);
                return src.slice(0, pos) + inner + src.slice(block.closeIdx + 1);
              }
            }
            idx = pos + 5;
          }
        },
      },
    ];

    this.mutationResults = [];
    for (const m of mutations) {
      const targetPath = path.join(copyDir, m.rel);
      const original = fs.readFileSync(targetPath, 'utf8');
      const mutated = m.mutate(original);
      fs.writeFileSync(targetPath, mutated);
      const res = runGoTestCaptureScripts(copyDir);
      fs.writeFileSync(targetPath, original);
      this.mutationResults.push({
        name: m.name,
        changed: mutated !== original,
        status: res.status,
        stdout: res.stdout,
        stderr: res.stderr,
      });
    }
  }
);

Then(
  'generated-ios-screen-driver-gaps: both apps have the corrected README and host-checked defer-terminating UITests, and TestCaptureScriptsGenerated passes on the repo and fails on every reverted copy',
  function () {
    for (const app of this.appChecks) {
      assert.ok(
        app.readme.includes('empty or duplicated'),
        `${app.kind} features/screen/README.md missing "empty or duplicated"`
      );
      assert.ok(
        app.readme.includes('absent or zero-sized'),
        `${app.kind} features/screen/README.md missing "absent or zero-sized"`
      );
      assert.ok(
        app.readme.includes('except "is not shown"'),
        `${app.kind} features/screen/README.md missing 'except "is not shown"'`
      );
      assert.ok(
        !app.readme.includes('absent, duplicated or zero-sized'),
        `${app.kind} features/screen/README.md still groups duplicated under "is not shown"`
      );
      assert.ok(
        app.readme.includes('Exact numbers and "same left edge"'),
        `${app.kind} features/screen/README.md missing 'Exact numbers and "same left edge"'`
      );

      assert.ok(
        !app.uiTests.includes('environment["SCREEN_CONTROL_URL"] ?? ""'),
        `${app.kind} ScreenDriverUITests.swift still defaults SCREEN_CONTROL_URL to empty string`
      );
      assert.ok(
        app.uiTests.includes('XCTUnwrap') && app.uiTests.includes('SCREEN_CONTROL_URL') && app.uiTests.includes('?.host != nil'),
        `${app.kind} ScreenDriverUITests.swift must unwrap SCREEN_CONTROL_URL with ?.host != nil`
      );
      assert.ok(
        hasAppTerminateInDefer(app.uiTests),
        `${app.kind} ScreenDriverUITests.swift must call app.terminate() inside defer`
      );
    }

    assert.equal(
      this.repoGoTest.status,
      0,
      `go test ./generate -run TestCaptureScriptsGenerated failed on repo (exit ${this.repoGoTest.status}):\n${this.repoGoTest.stdout}\n${this.repoGoTest.stderr}`
    );
    assert.ok(
      this.repoGoTest.stdout.includes('--- PASS: TestCaptureScriptsGenerated'),
      `TestCaptureScriptsGenerated did not run or pass:\n${this.repoGoTest.stdout}`
    );

    for (const m of this.mutationResults) {
      assert.equal(m.changed, true, `mutation ${m.name} did not change the target file`);
      assert.notEqual(
        m.status,
        0,
        `TestCaptureScriptsGenerated must fail when ${m.name} is applied, but exited 0:\n${m.stdout}\n${m.stderr}`
      );
    }
  }
);
