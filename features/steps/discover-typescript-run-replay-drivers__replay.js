'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');
const prefix = 'discover-typescript-run-replay-drivers: ';
const testName = 'TestDiscoverTypescriptRunReplayDriversAcceptance';
const helper = 'features/steps/discover-typescript-run-replay-drivers__driver/driver_test.go.txt';
let workdir, binary;

function build() {
  if (binary) return;
  workdir = fs.mkdtempSync(path.join(os.tmpdir(), 'ts-replay-'));
  process.on('exit', () => fs.rmSync(workdir, {recursive: true, force: true}));
  for (const p of ['go.mod', 'go.sum', 'setup']) {
    fs.cpSync(path.join(process.cwd(), p), path.join(workdir, p), {recursive: true});
  }
  fs.copyFileSync(path.join(process.cwd(), helper), path.join(workdir, 'setup', 'discover_typescript_run_replay_drivers_acceptance_test.go'));
  const target = path.join(workdir, 'driver.test');
  const r = cp.spawnSync('go', ['test', '-c', '-o', target, './setup'], {
    cwd: workdir, encoding: 'utf8', timeout: 110000, maxBuffer: 8 * 1024 * 1024,
  });
  assert.equal(r.status, 0, `compile ${testName} using go test -c ./setup: ${r.error || ''}\n${r.stdout}\n${r.stderr}`);
  binary = target;
}

function words(cell) { return cell === '-' ? [] : cell.split(/\s+/).filter(Boolean); }
function commands(cell) { return cell === '-' ? [] : cell.split(',').map(s => s.trim()); }

function run(rows) {
  const output = path.join(workdir, 'result.json');
  fs.rmSync(output, {force: true});
  const input = rows.map(r => ({recipe: r.recipe, tracked: words(r.tracked), untracked: words(r.untracked)}));
  const args = ['-test.run=^' + testName + '$', '-test.count=1'];
  const r = cp.spawnSync(binary, args, {
    cwd: path.join(workdir, 'setup'), encoding: 'utf8', timeout: 110000, maxBuffer: 8 * 1024 * 1024,
    env: {...process.env, TS_REPLAY_INPUT: JSON.stringify(input), TS_REPLAY_OUTPUT: output},
  });
  assert.equal(r.status, 0, `${testName} in ./setup (${args.join(' ')}): ${r.error || ''}\n${r.stdout}\n${r.stderr}`);
  assert.ok(fs.existsSync(output), `${testName} in ./setup wrote no result (absent, skipped or ran zero times): ${r.stdout}\n${r.stderr}`);
  return JSON.parse(fs.readFileSync(output, 'utf8'));
}

function observe(actual, expected, field) {
  assert.ok(expected.length > 0, 'at least one committed tree is required');
  assert.equal(actual.length, expected.length, 'discovery must report every supplied tree');
  for (let i = 0; i < expected.length; i++) {
    const e = expected[i], a = actual[i];
    assert.equal(a.recipe, e.recipe, `${e.recipe}: recipe`);
    assert.deepEqual(a[field], commands(e.replay), `${e.recipe}: ${field}`);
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
  Given(prefix + 'the discovery driver is compiled', {timeout: 115000}, function () { build(); });
  When(prefix + 'discovery runs over these committed trees:', {timeout: 115000}, function (table) {
    this.tsReplayExpected = table.hashes();
    this.tsReplayResults = run(this.tsReplayExpected);
  });
  Then(prefix + 'the discovered replay commands are the expected ones for every tree', function () {
    observe(this.tsReplayResults, this.tsReplayExpected, 'replay');
  });
  Then(prefix + 'the replay checks are the expected ones for every tree', function () {
    observe(this.tsReplayResults, this.tsReplayExpected, 'checks');
  });
}
