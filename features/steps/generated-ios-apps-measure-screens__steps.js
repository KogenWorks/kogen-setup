const assert = require("node:assert/strict");
const { spawn, spawnSync } = require("node:child_process");
const fs = require("node:fs");
const http = require("node:http");
const os = require("node:os");
const path = require("node:path");
const { Given, When, Then, After } = require("@cucumber/cucumber");

const REPO_ROOT = process.cwd();
const GENERATED_FILES = [
  "features/screen/steps.js",
  "features/screen/driver.js",
  "features/screen/README.md",
  "features/screen/driver/Host.swift",
  "features/screen/driver/project.yml",
  "features/screen/driver/ScreenDriverUITests.swift",
  "features/steps/screen.js",
];

function makeTempDir(prefix) {
  const base = process.env.TMPDIR || os.tmpdir();
  return fs.mkdtempSync(path.join(base, prefix));
}

function buildBinary(tmpDir) {
  const binPath = path.join(tmpDir, "kogen-setup");
  const res = spawnSync("go", ["build", "-o", binPath, "./cmd/kogen-setup"], {
    cwd: REPO_ROOT,
    encoding: "utf8",
  });
  assert.equal(
    res.status,
    0,
    `go build kogen-setup failed (exit ${res.status}):\n${res.stdout}\n${res.stderr}`
  );
  return binPath;
}

function startStandInMenu() {
  return new Promise((resolve, reject) => {
    const server = http.createServer((req, res) => {
      res.writeHead(200, { "Content-Type": "application/json" });
      res.end(
        JSON.stringify({
          starting_points: [{ commands: ["mkdir -p {{app}}"] }],
        })
      );
    });
    server.on("error", reject);
    server.listen(0, "127.0.0.1", () => {
      const addr = server.address();
      resolve({
        server,
        url: `http://127.0.0.1:${addr.port}`,
      });
    });
  });
}

function runCommandAsync(cmd, args, opts) {
  return new Promise((resolve) => {
    const child = spawn(cmd, args, {
      ...opts,
      stdio: ["ignore", "pipe", "pipe"],
    });
    let stdout = "";
    let stderr = "";
    child.stdout.on("data", (d) => {
      stdout += d.toString();
    });
    child.stderr.on("data", (d) => {
      stderr += d.toString();
    });
    child.on("close", (code, signal) => {
      resolve({ status: code, signal, stdout, stderr });
    });
  });
}

function runCucumber(appDir, featureRelPath, extraEnv, reportPath) {
  const nodeBin = process.env.KOGEN_NODE || process.execPath;
  const cucumberDir = process.env.KOGEN_CUCUMBER;
  assert.ok(cucumberDir, "KOGEN_CUCUMBER must be set");
  const cucumberBin = path.join(
    cucumberDir,
    "@cucumber/cucumber/bin/cucumber.js"
  );
  const args = [
    cucumberBin,
    "--strict",
    "--require",
    "features/steps/*.js",
  ];
  if (reportPath) {
    args.push("--format", `json:${reportPath}`);
  }
  args.push(featureRelPath);
  return runCommandAsync(nodeBin, args, {
    cwd: appDir,
    env: {
      ...process.env,
      NODE_PATH: cucumberDir,
      ...extraEnv,
    },
  });
}

function isPidAlive(pid) {
  try {
    process.kill(pid, 0);
    return true;
  } catch (err) {
    return err.code !== "ESRCH";
  }
}

async function waitForFile(filePath, timeoutMs) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (fs.existsSync(filePath)) {
      const text = fs.readFileSync(filePath, "utf8").trim();
      if (text) return text;
    }
    await new Promise((r) => setTimeout(r, 30));
  }
  return null;
}

function postRaw(urlStr, body) {
  return new Promise((resolve, reject) => {
    const u = new URL(urlStr);
    const req = http.request(
      {
        hostname: u.hostname,
        port: u.port,
        path: u.pathname,
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "Content-Length": Buffer.byteLength(body),
          Connection: "close",
        },
      },
      (res) => {
        let data = "";
        res.on("data", (c) => {
          data += c.toString();
        });
        res.on("end", () => resolve({ status: res.statusCode, body: data }));
      }
    );
    req.on("error", reject);
    req.end(body);
  });
}

After(async function () {
  if (this.tmpDirs) {
    for (const d of this.tmpDirs) {
      fs.rmSync(d, { recursive: true, force: true });
    }
  }
});

Given(
  "generated-ios-apps-measure-screens: a swift-swiftui-ios app generated with a local stand-in menu",
  { timeout: 60000 },
  async function () {
    this.tmpDirs = [];
    const tmpDir = makeTempDir("kogen-screen-");
    this.tmpDirs.push(tmpDir);
    const binPath = buildBinary(tmpDir);
    const targetDir = path.join(tmpDir, "target");
    const menu = await startStandInMenu();
    try {
      const res = await runCommandAsync(
        binPath,
        [
          "generate",
          "--menu",
          menu.url,
          "swift-swiftui-ios",
          "demoapp",
          targetDir,
        ],
        { cwd: tmpDir, env: process.env }
      );
      assert.equal(
        res.status,
        0,
        `kogen-setup generate failed (exit ${res.status}):\n${res.stdout}\n${res.stderr}`
      );
      const parsed = JSON.parse(res.stdout);
      assert.equal(parsed.exit, 0);
      this.tmpDir = tmpDir;
      this.appDir = parsed.path;
      assert.ok(fs.existsSync(this.appDir), "generated app dir must exist");
    } finally {
      await new Promise((r) => menu.server.close(r));
    }
  }
);

When(
  "generated-ios-apps-measure-screens: driver.js is replaced with fixed frames and Cucumber runs every screen sentence with capture enabled",
  { timeout: 60000 },
  async function () {
    this.missingFiles = GENERATED_FILES.filter(
      (rel) => !fs.existsSync(path.join(this.appDir, rel))
    );
    if (this.missingFiles.length > 0) {
      return;
    }

    const driverPath = path.join(this.appDir, "features/screen/driver.js");
    fs.writeFileSync(
      driverPath,
      `const fs = require("node:fs");
const PNG_BYTES = Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);
let currentScreen = null;
module.exports = {
  async launch(screen) { currentScreen = screen; },
  async snapshot() {
    return [
      { id: "app", label: "", value: "", parent: -1, x: 0, y: 0, width: 393, height: 852 },
      { id: "card", label: "Card", value: "", parent: 0, x: 20, y: 100, width: 353, height: 200 },
      { id: "title", label: "Title", value: "", parent: 1, x: 40, y: 120, width: 120, height: 30 },
      { id: "badge", label: "Badge", value: "", parent: 1, x: 180, y: 122, width: 60, height: 26 },
      { id: "subtitle", label: "Sub", value: "", parent: 1, x: 40, y: 170, width: 140, height: 24 },
      { id: "footer", label: "Foot", value: "", parent: 0, x: 20, y: 800, width: 353, height: 32 },
    ];
  },
  async screenshot(dest) { fs.writeFileSync(dest, PNG_BYTES); },
  async stop() { currentScreen = null; },
};
`
    );

    const featureDir = path.join(this.appDir, "features");
    fs.mkdirSync(featureDir, { recursive: true });
    fs.writeFileSync(
      path.join(featureDir, "all-sentences.feature"),
      `Feature: All screen sentences
  Scenario: Exercise all sixteen sentences
    Given the app starts showing "home"
    Then "card" is shown
    And "ghost" is not shown
    And "title" is inside "card"
    And "subtitle" is below "title"
    And "card" is on the first screenful
    And "title" is 120 points wide
    And "title" is 30 points tall
    And "title" is at most 32 points tall
    And "card" is 20 points from the left edge of the screen
    And "card" is 20 points from the right edge of the screen
    And "card" is 100 points from the top edge of the screen
    And "footer" is 20 points from the bottom edge of the screen
    And "subtitle" starts at the same left edge as "title"
    And the top of "subtitle" is 50 points below the top of "title"
    And the top of "subtitle" is 20 to 20 points below the bottom of "title"
    And the gap from "title" to "badge" on its right is 20 to 20 points
    And the middle of "title" is level with the middle of "badge"
    And the screen is captured as "home_screen-1.0"
`
    );

    this.captureDir = path.join(this.tmpDir, "captures");
    this.cukeResult = await runCucumber(
      this.appDir,
      "features/all-sentences.feature",
      { KOGEN_CAPTURE_DIR: this.captureDir, KOGEN_SCREEN_WAIT_MS: "50" }
    );
  }
);

Then(
  "generated-ios-apps-measure-screens: every sentence passes, capture leaves a PNG file, and the generated and repository READMEs document the screen files",
  function () {
    assert.deepEqual(
      this.missingFiles,
      [],
      `missing generated screen files: ${this.missingFiles.join(", ")}`
    );
    assert.equal(
      this.cukeResult.status,
      0,
      `Cucumber failed (exit ${this.cukeResult.status}):\n${this.cukeResult.stdout}\n${this.cukeResult.stderr}`
    );
    const pngPath = path.join(this.captureDir, "home_screen-1.0.png");
    assert.ok(fs.existsSync(pngPath), `expected capture PNG at ${pngPath}`);
    const bytes = fs.readFileSync(pngPath);
    assert.ok(bytes.length >= 8, "capture PNG must be non-empty");

    const screenReadme = fs.readFileSync(
      path.join(this.appDir, "features/screen/README.md"),
      "utf8"
    );
    for (const phrase of [
      "the app starts showing {string}",
      "{string} is shown",
      "{string} is not shown",
      "{string} is inside {string}",
      "{string} is below {string}",
      "{string} is on the first screenful",
      "{string} is {int} points wide",
      "{string} is {int} points tall",
      "{string} is at most {int} points tall",
      "{string} is {int} points from the {word} edge of the screen",
      "{string} starts at the same left edge as {string}",
      "the top of {string} is {int} points below the top of {string}",
      "the top of {string} is {int} to {int} points below the bottom of {string}",
      "the gap from {string} to {string} on its right is {int} to {int} points",
      "the middle of {string} is level with the middle of {string}",
      "the screen is captured as {string}",
      ".accessibilityElement(children: .contain)",
      ".combine",
      "Label",
      "List",
      "Form",
    ]) {
      assert.ok(
        screenReadme.includes(phrase),
        `features/screen/README.md missing ${phrase}`
      );
    }

    const repoReadme = fs.readFileSync(path.join(REPO_ROOT, "README.md"), "utf8");
    for (const rel of GENERATED_FILES) {
      assert.ok(repoReadme.includes(rel), `README.md missing ${rel}`);
    }
  }
);

When(
  "generated-ios-apps-measure-screens: negative screen checks run with a short KOGEN_SCREEN_WAIT_MS and shimmed driver.js lifecycle checks run",
  { timeout: 60000 },
  async function () {
    this.missingFiles = GENERATED_FILES.filter(
      (rel) => !fs.existsSync(path.join(this.appDir, rel))
    );
    if (this.missingFiles.length > 0) {
      return;
    }

    const realDriverPath = path.join(this.appDir, "features/screen/driver.js");
    const realDriverBackup = fs.readFileSync(realDriverPath, "utf8");

    // Part A: fixed-frame negative checks + slow first snapshot
    fs.writeFileSync(
      realDriverPath,
      `const fs = require("node:fs");
let snapCount = 0;
module.exports = {
  async launch() { snapCount = 0; },
  async snapshot() {
    snapCount += 1;
    if (process.env.SLOW_FIRST_SNAPSHOT === "1") {
      if (snapCount === 1) {
        await new Promise((r) => setTimeout(r, 250));
        return [
          { id: "app", label: "", value: "", parent: -1, x: 0, y: 0, width: 393, height: 852 },
        ];
      }
      return [
        { id: "app", label: "", value: "", parent: -1, x: 0, y: 0, width: 393, height: 852 },
        { id: "delayed", label: "Delayed", value: "", parent: 0, x: 20, y: 40, width: 100, height: 30 },
      ];
    }
    return [
      { id: "app", label: "", value: "", parent: -1, x: 0, y: 0, width: 393, height: 852 },
      { id: "box", label: "Box", value: "", parent: 0, x: 20, y: 100, width: 200, height: 100 },
      { id: "child", label: "Child", value: "", parent: 1, x: 20, y: 100, width: 200, height: 100 },
      { id: "outside", label: "Out", value: "", parent: 0, x: 228, y: 100, width: 80, height: 40 },
      { id: "offscreen", label: "Off", value: "", parent: 0, x: 20, y: 820, width: 100, height: 40 },
      { id: "rightNoOverlap", label: "R", value: "", parent: 0, x: 240, y: 220, width: 60, height: 30 },
      { id: "dup", label: "D1", value: "", parent: 0, x: 10, y: 300, width: 40, height: 20 },
      { id: "dup", label: "D2", value: "", parent: 0, x: 60, y: 300, width: 40, height: 20 },
      { id: "zero", label: "Z", value: "", parent: 0, x: 10, y: 340, width: 0, height: 20 },
      { id: "lower", label: "L", value: "", parent: 0, x: 28, y: 220, width: 100, height: 30 },
    ];
  },
  async screenshot(dest) { fs.writeFileSync(dest, "png"); },
  async stop() {},
};
`
    );

    const negativeCases = [
      { name: "inside off by 8", step: 'Then "outside" is inside "box"' },
      { name: "below off by 8", step: 'Then "box" is below "lower"' },
      { name: "first screenful off by 8", step: 'Then "offscreen" is on the first screenful' },
      { name: "wide off by 8", step: 'Then "box" is 208 points wide' },
      { name: "tall off by 8", step: 'Then "box" is 108 points tall' },
      { name: "at most tall off by 8", step: 'Then "box" is at most 92 points tall' },
      { name: "edge off by 8", step: 'Then "box" is 28 points from the left edge of the screen' },
      { name: "same left edge off by 8", step: 'Then "lower" starts at the same left edge as "box"' },
      { name: "top below top off by 8", step: 'Then the top of "lower" is 128 points below the top of "box"' },
      { name: "top below bottom off by 8", step: 'Then the top of "lower" is 28 to 28 points below the bottom of "box"' },
      { name: "gap right off by 8", step: 'Then the gap from "box" to "outside" on its right is 16 to 16 points' },
      { name: "level off by 8", step: 'Then the middle of "box" is level with the middle of "outside"' },
      { name: "absent shown", step: 'Then "missing" is shown' },
      { name: "duplicated shown", step: 'Then "dup" is shown' },
      { name: "duplicated not shown", step: 'Then "dup" is not shown' },
      { name: "zero-sized shown", step: 'Then "zero" is shown' },
      { name: "empty shown", step: 'Then "" is shown' },
      { name: "empty not shown", step: 'Then "" is not shown' },
      { name: "inside self", step: 'Then "box" is inside "box"' },
      { name: "inside own child", step: 'Then "box" is inside "child"' },
      { name: "right without vertical overlap", step: 'Then the gap from "box" to "rightNoOverlap" on its right is 20 to 20 points' },
      { name: "escaping capture name", step: 'Then the screen is captured as "../escape"' },
    ];

    const featureLines = ["Feature: Negative screen checks"];
    for (const c of negativeCases) {
      featureLines.push(`  Scenario: ${c.name}`);
      featureLines.push('    Given the app starts showing "home"');
      featureLines.push(`    ${c.step}`);
    }
    const negFeaturePath = path.join(this.appDir, "features/negative.feature");
    fs.writeFileSync(negFeaturePath, featureLines.join("\n") + "\n");
    const negReportPath = path.join(this.tmpDir, "neg-report.json");
    this.negResult = await runCucumber(
      this.appDir,
      "features/negative.feature",
      { KOGEN_SCREEN_WAIT_MS: "50", KOGEN_CAPTURE_DIR: path.join(this.tmpDir, "cap") },
      negReportPath
    );
    this.negReport = fs.existsSync(negReportPath)
      ? JSON.parse(fs.readFileSync(negReportPath, "utf8"))
      : null;

    // Bad KOGEN_SCREEN_WAIT_MS
    const badWaitFeature = path.join(this.appDir, "features/bad-wait.feature");
    fs.writeFileSync(
      badWaitFeature,
      'Feature: Bad wait\n  Scenario: Invalid wait\n    Given the app starts showing "home"\n    Then "box" is shown\n'
    );
    this.badWaitResult = await runCucumber(
      this.appDir,
      "features/bad-wait.feature",
      { KOGEN_SCREEN_WAIT_MS: "-5" }
    );

    // Slow first snapshot still waits
    const slowFeature = path.join(this.appDir, "features/slow-snap.feature");
    fs.writeFileSync(
      slowFeature,
      'Feature: Slow first snapshot\n  Scenario: Appears on second snapshot\n    Given the app starts showing "home"\n    Then "delayed" is shown\n'
    );
    this.slowSnapResult = await runCucumber(
      this.appDir,
      "features/slow-snap.feature",
      { KOGEN_SCREEN_WAIT_MS: "150", SLOW_FIRST_SNAPSHOT: "1" }
    );

    // Part B: restore real driver.js and run lifecycle shim checks
    fs.writeFileSync(realDriverPath, realDriverBackup);
    const shimDir = path.join(this.tmpDir, "shims");
    fs.mkdirSync(shimDir, { recursive: true });

    fs.writeFileSync(path.join(shimDir, "xcodegen"), "#!/bin/sh\nexit 0\n", {
      mode: 0o755,
    });
    fs.writeFileSync(
      path.join(shimDir, "xcrun"),
      `#!/bin/sh
if [ "$1" = "simctl" ] && [ "$2" = "list" ]; then
  printf '{"devices":{"com.apple.CoreSimulator.SimRuntime.iOS-27-2":[{"name":"iPhone 17","udid":"FAKE-UDID","state":"Booted","isAvailable":true}]}}\\n'
  exit 0
fi
exit 0
`,
      { mode: 0o755 }
    );

    const xcodebuildShim = path.join(shimDir, "xcodebuild");
    fs.writeFileSync(
      xcodebuildShim,
      `#!/bin/sh
mode="$SHIM_MODE"
for arg in "$@"; do
  if [ "$arg" = "-list" ]; then
    printf '{"project":{"schemes":["demoapp"]}}\\n'
    exit 0
  fi
  if [ "$arg" = "-showBuildSettings" ]; then
    mkdir -p "$SHIM_APP_DIR"
    printf 'TARGET_BUILD_DIR = %s\\nWRAPPER_NAME = demoapp.app\\nPRODUCT_BUNDLE_IDENTIFIER = com.example.demoapp\\n' "$(dirname "$SHIM_APP_DIR")"
    exit 0
  fi
done
if [ "$mode" = "fail-build" ]; then
  sleep 60 >/dev/null 2>&1 &
  echo $! > "$SHIM_CHILD_PID"
  exit 1
fi
if [ "$mode" = "hang-build" ]; then
  sleep 60 >/dev/null 2>&1 &
  echo $! > "$SHIM_CHILD_PID"
  echo $$ > "$SHIM_READY"
  wait
  exit 0
fi
if [ "$mode" = "stale-result" ]; then
  for arg in "$@"; do
    if [ "$arg" = "test-without-building" ]; then
      url="$(env | sed -n 's/^[^=]*=\\(http:\\/\\/127\\.0\\.0\\.1:[0-9][0-9]*\\).*$/\\1/p' | head -n 1)"
      if [ -z "$url" ]; then
        port="$(lsof -nP -a -p "$PPID" -iTCP -sTCP:LISTEN -Fn 2>/dev/null | sed -n 's/^n.*:\\([0-9][0-9]*\\)$/\\1/p' | head -n 1)"
        if [ -n "$port" ]; then
          url="http://127.0.0.1:$port"
        fi
      fi
      echo "$url" > "$SHIM_READY"
      echo $$ > "$SHIM_CHILD_PID"
      sleep 60
      exit 0
    fi
  done
  mkdir -p "$SHIM_APP_DIR"
  printf '<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict><key>CFBundleIdentifier</key><string>com.example.demoapp</string></dict></plist>' > "$SHIM_APP_DIR/Info.plist"
  echo "Touch $SHIM_APP_DIR"
  exit 0
fi
exit 0
`,
      { mode: 0o755 }
    );

    const nodeBin = process.env.KOGEN_NODE || process.execPath;
    const baseShimEnv = {
      ...process.env,
      PATH: `${shimDir}:${process.env.PATH}`,
      SHIM_APP_DIR: path.join(this.tmpDir, "Products", "demoapp.app"),
    };

    // 1. Build failure leaves no child alive
    const failChildPidFile = path.join(this.tmpDir, "fail-child.pid");
    const failRun = await runCommandAsync(
      nodeBin,
      [
        "-e",
        `const d = require(${JSON.stringify(realDriverPath)});
d.launch("home").then(() => process.exit(2), () => process.exit(0));`,
      ],
      {
        cwd: this.appDir,
        env: { ...baseShimEnv, SHIM_MODE: "fail-build", SHIM_CHILD_PID: failChildPidFile },
      }
    );
    await new Promise((r) => setTimeout(r, 150));
    const failChildPid = fs.existsSync(failChildPidFile)
      ? Number(fs.readFileSync(failChildPidFile, "utf8").trim())
      : 0;
    this.lifecycle = {
      failBuildRejected: failRun.status === 0,
      failBuildChildAlive: failChildPid > 0 ? isPidAlive(failChildPid) : false,
    };
    if (failChildPid > 0 && isPidAlive(failChildPid)) {
      try { process.kill(failChildPid, "SIGKILL"); } catch {}
    }

    // 2. SIGTERM during build leaves no child alive
    const sigChildPidFile = path.join(this.tmpDir, "sig-child.pid");
    const sigReadyFile = path.join(this.tmpDir, "sig-ready");
    const sigProc = spawn(
      nodeBin,
      [
        "-e",
        `const d = require(${JSON.stringify(realDriverPath)});
d.launch("home").catch(() => {});`,
      ],
      {
        cwd: this.appDir,
        env: {
          ...baseShimEnv,
          SHIM_MODE: "hang-build",
          SHIM_CHILD_PID: sigChildPidFile,
          SHIM_READY: sigReadyFile,
        },
        stdio: "ignore",
      }
    );
    const sigClosed = new Promise((r) => sigProc.on("close", r));
    const sigParentPid = Number((await waitForFile(sigReadyFile, 5000)) || 0);
    sigProc.kill("SIGTERM");
    await sigClosed;
    await new Promise((r) => setTimeout(r, 150));
    const sigChildPid = fs.existsSync(sigChildPidFile)
      ? Number(fs.readFileSync(sigChildPidFile, "utf8").trim())
      : 0;
    this.lifecycle.sigtermParentAlive = sigParentPid > 0 ? isPidAlive(sigParentPid) : false;
    this.lifecycle.sigtermChildAlive = sigChildPid > 0 ? isPidAlive(sigChildPid) : false;
    for (const p of [sigParentPid, sigChildPid]) {
      if (p > 0 && isPidAlive(p)) {
        try { process.kill(p, "SIGKILL"); } catch {}
      }
    }

    // 3. stop during build leaves no child alive
    const stopChildPidFile = path.join(this.tmpDir, "stop-child.pid");
    const stopReadyFile = path.join(this.tmpDir, "stop-ready");
    const stopRun = await runCommandAsync(
      nodeBin,
      [
        "-e",
        `const fs = require("node:fs");
const d = require(${JSON.stringify(realDriverPath)});
const p = d.launch("home");
const deadline = Date.now() + 5000;
(async () => {
  while (Date.now() < deadline && !fs.existsSync(${JSON.stringify(stopReadyFile)})) {
    await new Promise((r) => setTimeout(r, 30));
  }
  await d.stop();
  try { await p; process.exit(2); } catch { process.exit(0); }
})();`,
      ],
      {
        cwd: this.appDir,
        env: {
          ...baseShimEnv,
          SHIM_MODE: "hang-build",
          SHIM_CHILD_PID: stopChildPidFile,
          SHIM_READY: stopReadyFile,
        },
      }
    );
    await new Promise((r) => setTimeout(r, 150));
    const stopParentPid = fs.existsSync(stopReadyFile)
      ? Number(fs.readFileSync(stopReadyFile, "utf8").trim())
      : 0;
    const stopChildPid = fs.existsSync(stopChildPidFile)
      ? Number(fs.readFileSync(stopChildPidFile, "utf8").trim())
      : 0;
    this.lifecycle.stopDuringBuildClean = stopRun.status === 0;
    this.lifecycle.stopParentAlive = stopParentPid > 0 ? isPidAlive(stopParentPid) : false;
    this.lifecycle.stopChildAlive = stopChildPid > 0 ? isPidAlive(stopChildPid) : false;
    for (const p of [stopParentPid, stopChildPid]) {
      if (p > 0 && isPidAlive(p)) {
        try { process.kill(p, "SIGKILL"); } catch {}
      }
    }

    // 4. Stale or bad /result replies do not mis-resolve or crash
    const staleReadyFile = path.join(this.tmpDir, "stale-ready");
    const stalePidFile = path.join(this.tmpDir, "stale-child.pid");
    const staleStatusFile = path.join(this.tmpDir, "stale-status.json");
    const staleProc = spawn(
      nodeBin,
      [
        "-e",
        `const fs = require("node:fs");
const d = require(${JSON.stringify(realDriverPath)});
let state = { resolved: false, rejected: false };
d.launch("home").then(
  () => { state.resolved = true; fs.writeFileSync(${JSON.stringify(staleStatusFile)}, JSON.stringify(state)); },
  () => { state.rejected = true; fs.writeFileSync(${JSON.stringify(staleStatusFile)}, JSON.stringify(state)); }
);
process.on("SIGUSR1", async () => {
  fs.writeFileSync(${JSON.stringify(staleStatusFile)}, JSON.stringify(state));
  await d.stop();
  process.exit(0);
});`,
      ],
      {
        cwd: this.appDir,
        env: {
          ...baseShimEnv,
          SHIM_MODE: "stale-result",
          SHIM_READY: staleReadyFile,
          SHIM_CHILD_PID: stalePidFile,
        },
        stdio: "ignore",
      }
    );
    const staleClosed = new Promise((r) => staleProc.on("close", r));
    const baseUrl = await waitForFile(staleReadyFile, 5000);
    this.lifecycle.staleBaseUrlFound = Boolean(baseUrl);
    if (baseUrl) {
      try {
        await postRaw(`${baseUrl}/result`, "{not-json");
        await postRaw(`${baseUrl}/result`, "{}");
        await postRaw(
          `${baseUrl}/result`,
          JSON.stringify({ id: 999999, ok: true, elements: [] })
        );
        await new Promise((r) => setTimeout(r, 150));
        const probeResp = await postRaw(`${baseUrl}/result`, "{}");
        this.lifecycle.staleServerAlive = probeResp.status >= 200;
      } catch (err) {
        this.lifecycle.staleServerAlive = false;
        this.lifecycle.staleError = String(err);
      }
    }
    staleProc.kill("SIGUSR1");
    await staleClosed;
    await new Promise((r) => setTimeout(r, 150));
    const staleStatus = fs.existsSync(staleStatusFile)
      ? JSON.parse(fs.readFileSync(staleStatusFile, "utf8"))
      : { resolved: true };
    this.lifecycle.staleDidNotMisResolve = staleStatus.resolved === false;
    const staleChildPid = fs.existsSync(stalePidFile)
      ? Number(fs.readFileSync(stalePidFile, "utf8").trim())
      : 0;
    this.lifecycle.staleChildAlive = staleChildPid > 0 ? isPidAlive(staleChildPid) : false;
    if (staleChildPid > 0 && isPidAlive(staleChildPid)) {
      try { process.kill(staleChildPid, "SIGKILL"); } catch {}
    }
  }
);

Then(
  "generated-ios-apps-measure-screens: all invalid and off-by-8-points checks fail, a slow first snapshot still waits, and driver.js leaves no child alive or mis-resolved on failures, SIGTERM, stop, or stale \\/result replies",
  function () {
    assert.deepEqual(
      this.missingFiles,
      [],
      `missing generated screen files: ${this.missingFiles.join(", ")}`
    );
    assert.ok(this.negReport && this.negReport.length === 1, "negative report missing");
    const elements = this.negReport[0].elements;
    for (const sc of elements) {
      const thenStep = sc.steps.find((s) => s.keyword.trim() === "Then");
      assert.ok(thenStep, `scenario "${sc.name}" missing Then step`);
      assert.equal(
        thenStep.result.status,
        "failed",
        `scenario "${sc.name}" Then step got ${thenStep.result.status}; want failed`
      );
      assert.ok(
        !/Undefined/.test(thenStep.result.error_message || ""),
        `scenario "${sc.name}" failed as undefined instead of assertion`
      );
    }

    assert.notEqual(
      this.badWaitResult.status,
      0,
      "bad KOGEN_SCREEN_WAIT_MS must fail"
    );
    assert.equal(
      this.slowSnapResult.status,
      0,
      `slow first snapshot must still wait and pass:\n${this.slowSnapResult.stdout}\n${this.slowSnapResult.stderr}`
    );

    assert.equal(this.lifecycle.failBuildRejected, true, "build failure must reject");
    assert.equal(this.lifecycle.failBuildChildAlive, false, "build failure left child alive");
    assert.equal(this.lifecycle.sigtermParentAlive, false, "SIGTERM left xcodebuild alive");
    assert.equal(this.lifecycle.sigtermChildAlive, false, "SIGTERM left descendant alive");
    assert.equal(this.lifecycle.stopDuringBuildClean, true, "stop during build must reject launch cleanly");
    assert.equal(this.lifecycle.stopParentAlive, false, "stop during build left xcodebuild alive");
    assert.equal(this.lifecycle.stopChildAlive, false, "stop during build left descendant alive");
    assert.equal(this.lifecycle.staleBaseUrlFound, true, "driver.js loopback server URL not found");
    assert.equal(this.lifecycle.staleServerAlive, true, `stale /result crashed server: ${this.lifecycle.staleError || ""}`);
    assert.equal(this.lifecycle.staleDidNotMisResolve, true, "stale /result mis-resolved launch");
    assert.equal(this.lifecycle.staleChildAlive, false, "stale /result stop left child alive");
  }
);

When(
  "generated-ios-apps-measure-screens: project.yml and an alpha-beta-gamma SwiftUI view are added and Cucumber runs once with a short KOGEN_SCREEN_WAIT_MS",
  { timeout: 120000 },
  async function () {
    this.missingFiles = GENERATED_FILES.filter(
      (rel) => !fs.existsSync(path.join(this.appDir, rel))
    );
    if (this.missingFiles.length > 0) {
      return;
    }

    fs.writeFileSync(
      path.join(this.appDir, "project.yml"),
      `name: demoapp
options:
  bundleIdPrefix: com.example
  deploymentTarget:
    iOS: "17.0"
settings:
  base:
    SWIFT_VERSION: "5.0"
targets:
  demoapp:
    type: application
    platform: iOS
    sources:
      - Sources
    settings:
      base:
        GENERATE_INFOPLIST_FILE: "YES"
        PRODUCT_BUNDLE_IDENTIFIER: com.example.demoapp
`
    );

    const sourcesDir = path.join(this.appDir, "Sources");
    fs.mkdirSync(sourcesDir, { recursive: true });
    fs.writeFileSync(
      path.join(sourcesDir, "App.swift"),
      `import SwiftUI

@main
struct DemoApp: App {
    var body: some Scene {
        WindowGroup {
            VStack(alignment: .leading, spacing: 0) {
                Text("alpha")
                    .accessibilityIdentifier("alpha")
                Spacer().frame(height: 24)
                Text("beta")
                    .accessibilityIdentifier("beta")
                Spacer().frame(height: 40)
                Text("gamma")
                    .accessibilityIdentifier("gamma")
            }
            .padding()
        }
    }
}
`
    );

    const featureDir = path.join(this.appDir, "features");
    fs.mkdirSync(featureDir, { recursive: true });
    fs.writeFileSync(
      path.join(featureDir, "measure.feature"),
      `Feature: Real SwiftUI layout measurement
  Scenario: Beta is 24 points below alpha
    Given the app starts showing "home"
    Then the top of "beta" is 24 to 24 points below the bottom of "alpha"
    And the screen is captured as "alpha_beta"

  Scenario: Gamma is not 24 points below beta
    Given the app starts showing "home"
    Then the top of "gamma" is 24 to 24 points below the bottom of "beta"
`
    );

    this.captureDir = path.join(this.tmpDir, "sim-captures");
    const reportPath = path.join(this.tmpDir, "sim-report.json");
    this.simResult = await runCucumber(
      this.appDir,
      "features/measure.feature",
      { KOGEN_SCREEN_WAIT_MS: "500", KOGEN_CAPTURE_DIR: this.captureDir },
      reportPath
    );
    this.simReport = fs.existsSync(reportPath)
      ? JSON.parse(fs.readFileSync(reportPath, "utf8"))
      : null;

    const psRes = spawnSync("ps", ["-ax", "-o", "pid=,command="], {
      encoding: "utf8",
    });
    const myPid = String(process.pid);
    this.leftoverProcs = (psRes.stdout || "")
      .split("\n")
      .map((l) => l.trim())
      .filter((l) => l && !l.startsWith(myPid + " ") && l.includes(this.appDir));

    const simList = spawnSync("xcrun", ["simctl", "list", "devices", "booted", "-j"], {
      encoding: "utf8",
    });
    this.leftoverRunners = [];
    if (simList.status === 0) {
      const parsed = JSON.parse(simList.stdout);
      for (const devs of Object.values(parsed.devices || {})) {
        for (const dev of devs) {
          if (dev.state === "Booted") {
            const lc = spawnSync("xcrun", ["simctl", "spawn", dev.udid, "launchctl", "list"], {
              encoding: "utf8",
            });
            for (const line of (lc.stdout || "").split("\n")) {
              if (/ScreenDriverUITests|screendriver\.uitests/i.test(line)) {
                this.leftoverRunners.push(line.trim());
              }
            }
          }
        }
      }
    }
  }
);

Then(
  "generated-ios-apps-measure-screens: beta below alpha passes and captures a PNG, gamma below beta fails on that sentence, and no app-folder process or simulator runner remains alive",
  function () {
    assert.deepEqual(
      this.missingFiles,
      [],
      `missing generated screen files: ${this.missingFiles.join(", ")}`
    );
    assert.ok(
      this.simReport && this.simReport.length === 1,
      `simulator Cucumber report missing:\n${this.simResult.stdout}\n${this.simResult.stderr}`
    );
    const scenarios = this.simReport[0].elements;
    assert.equal(scenarios.length, 2, "expected 2 scenarios");

    const passScenario = scenarios[0];
    for (const s of passScenario.steps) {
      assert.equal(
        s.result.status,
        "passed",
        `beta scenario step "${s.name}" got ${s.result.status}: ${s.result.error_message || ""}`
      );
    }

    const pngPath = path.join(this.captureDir, "alpha_beta.png");
    assert.ok(fs.existsSync(pngPath), `expected PNG capture at ${pngPath}`);
    const head = fs.readFileSync(pngPath).subarray(0, 8);
    assert.deepEqual(
      head,
      Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
      "captured file must be a valid PNG"
    );

    const failScenario = scenarios[1];
    const startStep = failScenario.steps.find((s) =>
      s.name.includes('the app starts showing "home"')
    );
    assert.equal(
      startStep && startStep.result.status,
      "passed",
      `gamma scenario start step failed: ${startStep && startStep.result.error_message}`
    );
    const gammaStep = failScenario.steps.find((s) =>
      s.name.includes('the top of "gamma" is 24 to 24 points below the bottom of "beta"')
    );
    assert.ok(gammaStep, "gamma sentence step missing");
    assert.equal(
      gammaStep.result.status,
      "failed",
      `gamma sentence got ${gammaStep.result.status}; want failed`
    );

    assert.deepEqual(
      this.leftoverProcs,
      [],
      `leftover processes naming app folder: ${this.leftoverProcs.join("; ")}`
    );
    assert.deepEqual(
      this.leftoverRunners,
      [],
      `leftover simulator runner processes: ${this.leftoverRunners.join("; ")}`
    );
  }
);
