'use strict';
const assert = require('node:assert/strict');
const cp = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const P = 'setup-opencode-go-route-removed';
const EFFORT_TEST = 'TestOpencodeGoRemovedEffort';
const PERSIST_TEST = 'TestInitSelectedRoutePersistsModelsAndTracksThem';
const EFFORT_CMD = `go test -v ./setup/ -run '^${EFFORT_TEST}$' -count=1`;
const TARGETED_CMD = `go test -v ./setup/ -run '^${PERSIST_TEST}$' -count=1`;
const QUALIFY_CMD = 'node features/steps/provider-init-qualify.js';
const SUPPORTED_ROUTES = ['anthropic', 'chatgpt', 'claude-code', 'supergrok'];

const EFFORT_TEST_GO = `package setup

import "testing"

func ${EFFORT_TEST}(t *testing.T) {
	for _, route := range []string{"opencode-go", "anthropic", "supergrok"} {
		models := (initRoute{name: route, model: "m"}).models()
		if got := models["build"].Effort; got != "medium" {
			t.Errorf("%s build effort = %q, want %q", route, got, "medium")
		}
		if got := models["shape"].Effort; got != "high" {
			t.Errorf("%s shape effort = %q, want %q", route, got, "high")
		}
		if got := models["review"].Effort; got != "high" {
			t.Errorf("%s review effort = %q, want %q", route, got, "high")
		}
	}
}
`;

function run(cmd, args, cwd, env, timeoutMs = 110000) {
  return new Promise((resolve, reject) => {
    const p = cp.spawn(cmd, args, {cwd, env, stdio: ['ignore', 'pipe', 'pipe']});
    let out = '', err = '';
    const timer = setTimeout(() => {
      p.kill('SIGKILL');
      reject(new Error(`${P}: ${cmd} ${args.join(' ')} exceeded ${timeoutMs}ms\n${out}${err}`));
    }, timeoutMs);
    p.stdout.on('data', b => { out += b; });
    p.stderr.on('data', b => { err += b; });
    p.on('error', e => { clearTimeout(timer); reject(e); });
    p.on('close', code => { clearTimeout(timer); resolve({code, out, err}); });
  });
}

async function runEffortProbe() {
  const dir = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'opencode-effort-')));
  try {
    fs.cpSync(path.join(process.cwd(), 'setup'), path.join(dir, 'setup'), {recursive: true});
    fs.copyFileSync(path.join(process.cwd(), 'go.mod'), path.join(dir, 'go.mod'));
    fs.copyFileSync(path.join(process.cwd(), 'go.sum'), path.join(dir, 'go.sum'));
    fs.writeFileSync(path.join(dir, 'setup', 'zzz_opencode_effort_acceptance_test.go'), EFFORT_TEST_GO);
    return await run('go', ['test', '-v', './setup/', '-run', `^${EFFORT_TEST}$`, '-count=1'], dir, process.env, 90000);
  } finally {
    fs.rmSync(dir, {recursive: true, force: true});
  }
}

function assertGoTestPassed(testName, cmd, testRun) {
  const combined = testRun.out + testRun.err;
  const ctx = `\`${cmd}\` (exit ${testRun.code}):\n${combined}`;
  if (new RegExp(`^--- SKIP: ${testName}\\b`, 'm').test(combined)) {
    assert.fail(`${P}: ${testName} was skipped in ${ctx}`);
  }
  if (/no tests to run/i.test(combined)) {
    assert.fail(`${P}: ${testName} ran zero times (absent or unmatched) in ${ctx}`);
  }
  if (new RegExp(`^--- FAIL: ${testName}\\b`, 'm').test(combined)) {
    assert.fail(`${P}: ${testName} failed in ${ctx}`);
  }
  assert.equal(testRun.code, 0, `${P}: ${testName} did not pass in ${ctx}`);
  assert.match(combined, new RegExp(`^--- PASS: ${testName} `, 'm'), `${P}: ${testName} did not report PASS (absent or did not run) in ${ctx}`);
  assert.match(combined, /^ok\s+github\.com\/KogenAI\/kogen-setup\/setup\b/m, `${P}: ${testName} package did not report ok in ${ctx}`);
}

function observeInitRoute(source, testRun) {
  assert.ok(!/opencode/i.test(source), `${P}: setup/init_route.go still mentions opencode`);
  assert.ok(source.includes('effort := "high"'), `${P}: setup/init_route.go lost high default effort for non-ChatGPT routes`);
  assert.ok(source.includes('effort = "medium"'), `${P}: setup/init_route.go lost medium build effort for non-ChatGPT routes`);
  assertGoTestPassed(EFFORT_TEST, EFFORT_CMD, testRun);
}

function observeRouteTest(source, testRun) {
  assert.ok(!/opencode|OpenCode Go/i.test(source), `${P}: setup/init_route_test.go still mentions opencode or OpenCode Go`);
  for (const token of [`func ${PERSIST_TEST}(`, 'project.ExecutorClaudeCode', '"claude-sonnet-5-5"', '"high"', '"medium"']) {
    assert.ok(source.includes(token), `${P}: setup/init_route_test.go is missing ${token}`);
  }
  assertGoTestPassed(PERSIST_TEST, TARGETED_CMD, testRun);
  const combined = testRun.out + testRun.err;
  assert.ok(!/opencode-go/.test(combined), `${P}: ${PERSIST_TEST} still ran an opencode-go subtest in \`${TARGETED_CMD}\`:\n${combined}`);
}

function observeQualifySource(source) {
  assert.ok(!/opencode/i.test(source), `${P}: features/steps/provider-init-qualify.js still mentions opencode`);
  const m = source.match(/for\s*\(\s*const\s+route\s+of\s*\[([^\]]*)\]/);
  assert.ok(m, `${P}: features/steps/provider-init-qualify.js has no route qualification loop`);
  const routes = [...m[1].matchAll(/['"]([^'"]+)['"]/g)].map(x => x[1]).sort();
  assert.deepEqual(routes, SUPPORTED_ROUTES, `${P}: features/steps/provider-init-qualify.js must qualify exactly ${SUPPORTED_ROUTES.join(', ')}, got ${routes.join(', ')}`);
}

function observeQualifyRun(runResult) {
  const combined = runResult.out + runResult.err;
  assert.equal(runResult.code, 0, `${P}: \`${QUALIFY_CMD}\` exited ${runResult.code}:\n${combined}`);
  assert.equal(runResult.out.trim(), 'qualified', `${P}: \`${QUALIFY_CMD}\` stdout was ${JSON.stringify(runResult.out)}, want "qualified":\n${combined}`);
}

if (require.main === module) {
  const goodRouteSrc = 'effort := "high"\nif name == "build" {\n\teffort = "medium"\n}\n';
  const goodEffortRun = {code: 0, out: `=== RUN   ${EFFORT_TEST}\n--- PASS: ${EFFORT_TEST} (0.00s)\nPASS\nok  \tgithub.com/KogenAI/kogen-setup/setup\t0.582s\n`, err: ''};
  const goodTestSrc = `func ${PERSIST_TEST}(t *testing.T) {\n\t_ = project.Role{Executor: project.ExecutorClaudeCode, Model: "claude-sonnet-5-5", Effort: "high"}\n\t_ = "medium"\n}\n`;
  const goodTargetedOut = `=== RUN   ${PERSIST_TEST}\n=== RUN   ${PERSIST_TEST}/claude-code\n--- PASS: ${PERSIST_TEST} (22.79s)\n    --- PASS: ${PERSIST_TEST}/claude-code (22.79s)\nPASS\nok  \tgithub.com/KogenAI/kogen-setup/setup\t23.012s\n`;
  const goodTargetedRun = {code: 0, out: goodTargetedOut, err: ''};
  const goodQualifySrc = "for (const route of ['chatgpt','supergrok','anthropic','claude-code']) {}\n";
  const goodQualifyRun = {code: 0, out: 'qualified\n', err: ''};

  const bads = [
    () => observeInitRoute(goodRouteSrc + 'if r.name == "opencode-go" { effort = "default" }\n', goodEffortRun),
    () => observeInitRoute('effort := "high"\n', goodEffortRun),
    () => observeInitRoute(goodRouteSrc, {code: 1, out: `=== RUN   ${EFFORT_TEST}\n--- FAIL: ${EFFORT_TEST} (0.00s)\nFAIL\nFAIL\tgithub.com/KogenAI/kogen-setup/setup\t0.582s\n`, err: ''}),
    () => observeRouteTest(goodTestSrc + '// opencode-go\n', goodTargetedRun),
    () => observeRouteTest(goodTestSrc + '// OpenCode Go\n', goodTargetedRun),
    () => observeRouteTest('package setup\n', goodTargetedRun),
    () => observeRouteTest(goodTestSrc, {code: 0, out: 'testing: warning: no tests to run\nPASS\nok  \tgithub.com/KogenAI/kogen-setup/setup\t0.01s [no tests to run]\n', err: ''}),
    () => observeRouteTest(goodTestSrc, {code: 0, out: `=== RUN   ${PERSIST_TEST}\n--- SKIP: ${PERSIST_TEST} (0.00s)\nPASS\nok  \tgithub.com/KogenAI/kogen-setup/setup\t0.01s\n`, err: ''}),
    () => observeRouteTest(goodTestSrc, {code: 1, out: `=== RUN   ${PERSIST_TEST}\n--- FAIL: ${PERSIST_TEST} (0.10s)\nFAIL\nFAIL\tgithub.com/KogenAI/kogen-setup/setup\t0.12s\n`, err: ''}),
    () => observeRouteTest(goodTestSrc, {code: 0, out: goodTargetedOut.replace('claude-code', 'opencode-go'), err: ''}),
    () => observeQualifySource("for (const route of ['chatgpt','supergrok','opencode-go','anthropic','claude-code']) {}\n"),
    () => observeQualifySource("for (const route of ['chatgpt','supergrok','anthropic']) {}\n"),
    () => observeQualifyRun({code: 1, out: 'rejected\n', err: ''}),
    () => observeQualifyRun({code: 0, out: 'ok\n', err: ''}),
  ];

  if (process.argv[2] === 'good') {
    observeInitRoute(goodRouteSrc, goodEffortRun);
    observeRouteTest(goodTestSrc, goodTargetedRun);
    observeQualifySource(goodQualifySrc);
    observeQualifyRun(goodQualifyRun);
    console.log('accepted');
  } else {
    bads.forEach((fn, i) => {
      let rejected = false;
      try { fn(); } catch (_) { rejected = true; }
      if (!rejected) throw new Error(`observer accepted bad control ${i}`);
    });
    console.log('rejected');
    process.exitCode = 1;
  }
} else {
  const {Given, When, Then} = require('@cucumber/cucumber');

  Given(`${P}: the init route file exists`, function() {
    assert.ok(fs.existsSync(path.join(process.cwd(), 'setup', 'init_route.go')), `${P}: setup/init_route.go missing`);
  });

  When(`${P}: the init route file and setup tests are checked`, {timeout: 95000}, async function() {
    this.initRouteSrc = fs.readFileSync(path.join(process.cwd(), 'setup', 'init_route.go'), 'utf8');
    this.effortRun = await runEffortProbe();
  });

  Then(`${P}: the init route file removes opencode handling and setup tests pass`, function() {
    observeInitRoute(this.initRouteSrc, this.effortRun);
  });

  Given(`${P}: the route persistence test file exists`, function() {
    assert.ok(fs.existsSync(path.join(process.cwd(), 'setup', 'init_route_test.go')), `${P}: setup/init_route_test.go missing`);
  });

  When(`${P}: the route persistence test file and targeted test are checked`, {timeout: 95000}, async function() {
    this.routeTestSrc = fs.readFileSync(path.join(process.cwd(), 'setup', 'init_route_test.go'), 'utf8');
    this.targetedRun = await run('go', ['test', '-v', './setup/', '-run', `^${PERSIST_TEST}$`, '-count=1'], process.cwd(), process.env, 90000);
  });

  Then(`${P}: the route persistence test excludes OpenCode Go and keeps the passing Claude Code test`, function() {
    observeRouteTest(this.routeTestSrc, this.targetedRun);
  });

  Given(`${P}: the provider qualification script exists`, function() {
    assert.ok(fs.existsSync(path.join(process.cwd(), 'features', 'steps', 'provider-init-qualify.js')), `${P}: features/steps/provider-init-qualify.js missing`);
  });

  When(`${P}: the provider qualification script is checked and run`, function() {
    this.qualifySrc = fs.readFileSync(path.join(process.cwd(), 'features', 'steps', 'provider-init-qualify.js'), 'utf8');
  });

  Then(`${P}: the provider qualification script qualifies only the four supported routes`, {timeout: 115000}, async function() {
    observeQualifySource(this.qualifySrc);
    const qualifyRun = await run(process.execPath, [path.join('features', 'steps', 'provider-init-qualify.js')], process.cwd(), process.env, 110000);
    observeQualifyRun(qualifyRun);
  });
}
