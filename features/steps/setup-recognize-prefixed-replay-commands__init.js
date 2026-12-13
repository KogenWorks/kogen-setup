'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');
const prefix = 'setup-recognize-prefixed-replay-commands: ';
const testName = 'TestSetupRecognizePrefixedReplayAcceptance';
const helper = 'features/steps/setup-recognize-prefixed-replay-commands__driver/driver_test.go.txt';
let workdir, binary;

function build() {
  if (binary) return;
  workdir = fs.mkdtempSync(path.join(os.tmpdir(), 'prefixed-replay-'));
  process.on('exit', () => fs.rmSync(workdir, {recursive: true, force: true}));
  for (const p of ['go.mod', 'go.sum', 'setup']) {
    fs.cpSync(path.join(process.cwd(), p), path.join(workdir, p), {recursive: true});
  }
  fs.copyFileSync(path.join(process.cwd(), helper), path.join(workdir, 'setup', 'prefixed_replay_acceptance_test.go'));
  const target = path.join(workdir, 'driver.test');
  const r = cp.spawnSync('go', ['test', '-c', '-o', target, './setup'], {
    cwd: workdir, encoding: 'utf8', timeout: 110000, maxBuffer: 8 * 1024 * 1024,
  });
  assert.equal(r.status, 0, `compile ${testName} using go test -c ./setup: ${r.error || ''}\n${r.stdout}\n${r.stderr}`);
  binary = target;
}

function run(rows) {
  const output = path.join(workdir, 'result.json');
  fs.rmSync(output, {force: true});
  const args = ['-test.run=^' + testName + '$', '-test.count=1'];
  const r = cp.spawnSync(binary, args, {
    cwd: path.join(workdir, 'setup'), encoding: 'utf8', timeout: 110000,
    maxBuffer: 8 * 1024 * 1024,
    env: {...process.env, PREFIXED_REPLAY_INPUT: JSON.stringify(rows.map(({source, command}) => ({source, command}))), PREFIXED_REPLAY_OUTPUT: output},
  });
  assert.equal(r.status, 0, `${testName} in ./setup (${args.join(' ')}): ${r.error || ''}\n${r.stdout}\n${r.stderr}`);
  assert.ok(fs.existsSync(output), `${testName} in ./setup wrote no result (absent, skipped or ran zero times): ${r.stdout}\n${r.stderr}`);
  return JSON.parse(fs.readFileSync(output, 'utf8'));
}

function label(e) { return `${e.source}: ${JSON.stringify(e.command)}`; }

function observeRegistration(actual, expected) {
  assert.ok(expected.length > 0, 'at least one declared command is required');
  assert.equal(actual.length, expected.length, 'Init must report every supplied command');
  for (let i = 0; i < expected.length; i++) {
    const e = expected[i], a = actual[i];
    assert.equal(a.source, e.source, label(e) + ': source');
    assert.equal(a.command, e.command, label(e) + ': command');
    assert.equal(a.exit, 0, label(e) + ': Init failed: ' + a.error + '\n' + a.diagnostics);
    assert.equal(a.error, '', label(e) + ': Init error');
    const replay = e.source === 'package.json' ? 'npm run paths:check' : 'make verify-paths';
    assert.deepEqual(a.runs.filter(r => r === replay), e.registered ? [replay] : [], label(e) + ': registered replay check');
  }
}

function observeExecutions(actual, expected) {
  assert.ok(expected.length > 0, 'at least one declared command is required');
  assert.equal(actual.length, expected.length, 'Init must report every supplied command');
  for (let i = 0; i < expected.length; i++) {
    const e = expected[i], a = actual[i];
    assert.equal(a.command, e.command, label(e) + ': command');
    if (!e.registered) {
      assert.deepEqual(a.executions, [], label(e) + ': recorded executions');
      continue;
    }
    assert.ok(a.executions.length > 0, label(e) + ': the declared command was never executed');
    for (const line of a.executions) {
      const [nodeEnv, ci, args] = line.split('\t');
      assert.equal(args, e.arguments, label(e) + ': recorded arguments');
      if (e.environment !== '-') {
        const [name, value] = e.environment.split('=');
        assert.equal({NODE_ENV: nodeEnv, CI: ci}[name], value, label(e) + ': recorded ' + name);
      }
    }
  }
}

if (require.main === module) {
  const [mode, input, expectation] = process.argv.slice(2);
  if (mode === '--capture') {
    build();
    fs.writeFileSync(expectation, JSON.stringify(run(JSON.parse(fs.readFileSync(input, 'utf8')))) + '\n');
  } else {
    assert.equal(mode, '--observer', 'usage: --observer <fixture.json> good|bad');
    assert.ok(['good', 'bad'].includes(expectation), 'control polarity');
    const fixture = JSON.parse(fs.readFileSync(input, 'utf8'));
    const rejected = fixture[expectation].map(actual => {
      try { observeRegistration(actual, fixture.expected); observeExecutions(actual, fixture.expected); return false; }
      catch (err) { if (err.code !== 'ERR_ASSERTION') throw err; return true; }
    });
    if (rejected.every(Boolean)) { console.log('rejected'); process.exitCode = 1; }
    else { assert.ok(rejected.every(v => !v), 'control fixture outcomes must agree'); console.log('accepted'); }
  }
} else {
  const {Given, When, Then} = require('@cucumber/cucumber');
  Given(prefix + 'the Init fixture driver is compiled', {timeout: 115000}, function () { build(); });
  When(prefix + 'Init runs for these declared commands:', {timeout: 115000}, function (table) {
    this.prefixedReplayRows = table.hashes();
    this.prefixedReplayResults = run(this.prefixedReplayRows);
  });
  Then(prefix + 'replay registration is {string} for every declared command', function (state) {
    assert.ok(['present', 'absent'].includes(state), 'unknown registration expectation');
    this.prefixedReplayExpected = this.prefixedReplayRows.map(row => ({...row, registered: state === 'present'}));
    observeRegistration(this.prefixedReplayResults, this.prefixedReplayExpected);
  });
  Then(prefix + 'the recorded executions carry each complete declared command', function () {
    observeExecutions(this.prefixedReplayResults, this.prefixedReplayExpected);
  });
}
