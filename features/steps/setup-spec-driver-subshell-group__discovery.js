'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');

const prefix = 'setup-spec-driver-subshell-group: ';
const test = 'TestSpecDriverSubshellGroupAcceptance';
const label = `${test} in ./setup`;
const root = path.resolve(__dirname, '../..');
const marker = 'replay-results: ';

function run(program, args, input) {
  const result = spawnSync(program, args, {cwd: root, encoding: 'utf8', input});
  assert.equal(result.status, 0, `${label}: ${program} ${args.join(' ')} got exit ${result.status}, want 0\n${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  return result.stdout;
}

function discover(rows) {
  const work = fs.mkdtempSync(path.join(os.tmpdir(), 'spec-driver-subshell-'));
  try {
    const overlay = path.join(work, 'overlay.json');
    const binary = path.join(work, 'discovery.test');
    fs.writeFileSync(overlay, JSON.stringify({Replace: {
      [path.join(root, 'setup/spec_driver_subshell_group_acceptance_test.go')]:
        path.join(__dirname, 'setup-spec-driver-subshell-group__driver/discovery_test.go.txt'),
    }}));
    run('go', ['test', '-overlay', overlay, '-c', '-o', binary, './setup']);
    const output = run(binary, [`-test.run=^${test}$`, '-test.count=1'], JSON.stringify(rows));
    const lines = output.split('\n').filter(line => line.startsWith(marker));
    assert.equal(lines.length, 1, `${label} got ${lines.length} discovery payloads after exit 0, want 1 (test absent, skipped or ran zero times)\n${output}`);
    return JSON.parse(lines[0].slice(marker.length));
  } finally {
    fs.rmSync(work, {recursive: true, force: true});
  }
}

function observe(rows, actual) {
  const expected = rows.map(row => row.replay === 'none' ? [] : [row.replay]);
  assert.deepEqual(actual, expected, `${label} (exit 0): got different replay lists than wanted\n${rows.map(({source, command, driver}, i) => `${source} ${JSON.stringify(command)} with ${driver}: got ${JSON.stringify(actual[i])}, want ${JSON.stringify(expected[i])}`).join('\n')}`);
}

if (require.main === module) {
  const [file, polarity] = process.argv.slice(2);
  assert.ok(polarity === 'good' || polarity === 'bad', 'want a good or bad observer control');
  const rows = JSON.parse(fs.readFileSync(file, 'utf8'))[polarity];
  const actual = discover(rows);
  try {
    observe(rows, actual);
    console.log('accepted');
  } catch (error) {
    if (error.code !== 'ERR_ASSERTION') throw error;
    console.log('rejected');
    process.exitCode = 1;
  }
} else {
  const {Given, Then} = require('@cucumber/cucumber');
  Given(prefix + 'the committed discovery fixtures below', function (table) {
    this.subshellReplayRows = table.hashes();
  });
  Then(prefix + 'discovery reports exactly the expected replay commands for every fixture', {timeout: 120000}, function () {
    observe(this.subshellReplayRows, discover(this.subshellReplayRows));
  });
}
