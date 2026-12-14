'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');
const prefix = 'detect-locked-and-frozen-uv-replay-drivers: ';
const testName = 'TestDetectLockedAndFrozenUvReplayDriversAcceptance';
const helper = 'features/steps/detect-locked-and-frozen-uv-replay-drivers__driver/driver_test.go.txt';
let workdir, binary;

function build() {
  if (binary) return;
  workdir = fs.mkdtempSync(path.join(os.tmpdir(), 'uv-locked-replay-'));
  process.on('exit', () => fs.rmSync(workdir, {recursive: true, force: true}));
  for (const p of ['go.mod', 'go.sum', 'setup']) {
    fs.cpSync(path.join(process.cwd(), p), path.join(workdir, p), {recursive: true});
  }
  fs.copyFileSync(path.join(process.cwd(), helper), path.join(workdir, 'setup', 'detect_locked_and_frozen_uv_replay_drivers_acceptance_test.go'));
  const target = path.join(workdir, 'driver.test');
  const r = cp.spawnSync('go', ['test', '-c', '-o', target, './setup'], {
    cwd: workdir, encoding: 'utf8', maxBuffer: 8 * 1024 * 1024,
  });
  assert.equal(r.status, 0, `compile ${testName} using go test -c ./setup: ${r.error || ''}\n${r.stdout}\n${r.stderr}`);
  binary = target;
}

function words(cell) { return cell === '-' ? [] : cell.split(/\s+/).filter(Boolean); }

function run(rows) {
  const output = path.join(workdir, 'result.json');
  fs.rmSync(output, {force: true});
  const input = rows.map(r => ({target: r.target, recipe: r.recipe, tracked: words(r.tracked), untracked: words(r.untracked)}));
  const args = ['-test.run=^' + testName + '$', '-test.count=1'];
  const r = cp.spawnSync(binary, args, {
    cwd: path.join(workdir, 'setup'), encoding: 'utf8', maxBuffer: 8 * 1024 * 1024,
    env: {...process.env, UV_LOCKED_REPLAY_INPUT: JSON.stringify(input), UV_LOCKED_REPLAY_OUTPUT: output},
  });
  assert.equal(r.status, 0, `${testName} in ./setup (${args.join(' ')}): ${r.error || ''}\n${r.stdout}\n${r.stderr}`);
  assert.ok(fs.existsSync(output), `${testName} in ./setup wrote no result (absent, skipped or ran zero times): ${r.stdout}\n${r.stderr}`);
  return JSON.parse(fs.readFileSync(output, 'utf8'));
}

function label(e) { return `${e.target}: ${JSON.stringify(e.recipe)}`; }

function observe(actual, expected, field) {
  assert.ok(expected.length > 0, 'at least one committed tree is required');
  assert.equal(actual.length, expected.length, 'discovery must report every supplied tree');
  for (let i = 0; i < expected.length; i++) {
    const e = expected[i], a = actual[i];
    assert.equal(a.target, e.target, label(e) + ': target');
    assert.equal(a.recipe, e.recipe, label(e) + ': recipe');
    assert.deepEqual(a[field], e.replay === '-' ? [] : [e.replay], label(e) + ': ' + field);
  }
}

if (require.main === module) {
  const [mode, input, polarity] = process.argv.slice(2);
  assert.equal(mode, '--observer', 'usage: --observer <fixture.json> good|bad');
  assert.ok(['good', 'bad'].includes(polarity), 'control polarity');
  const fixture = JSON.parse(fs.readFileSync(input, 'utf8'));
  const rejected = fixture[polarity].map(actual => {
    try { observe(actual, fixture.expected, 'replay'); observe(actual, fixture.expected, 'checks'); return false; }
    catch (err) { if (err.code !== 'ERR_ASSERTION') throw err; return true; }
  });
  if (rejected.every(Boolean)) { console.log('rejected'); process.exitCode = 1; }
  else { assert.ok(rejected.every(v => !v), 'control fixture outcomes must agree'); console.log('accepted'); }
} else {
  const {Given, When, Then} = require('@cucumber/cucumber');
  Given(prefix + 'the discovery driver is compiled', {timeout: -1}, function () { build(); });
  When(prefix + 'discovery runs over these committed trees:', {timeout: -1}, function (table) {
    this.uvLockedReplayExpected = table.hashes();
    this.uvLockedReplayResults = run(this.uvLockedReplayExpected);
  });
  Then(prefix + 'the discovered replay commands are the expected ones for every tree', {timeout: -1}, function () {
    observe(this.uvLockedReplayResults, this.uvLockedReplayExpected, 'replay');
  });
  Then(prefix + 'the replay checks are the expected ones for every tree', {timeout: -1}, function () {
    observe(this.uvLockedReplayResults, this.uvLockedReplayExpected, 'checks');
  });
}
