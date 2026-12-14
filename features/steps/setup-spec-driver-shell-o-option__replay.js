'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');

const prefix = 'setup-spec-driver-shell-o-option: ';
const test = 'TestShellOReplayAcceptance';

function run(program, args, env) {
  const result = spawnSync(program, args, {encoding: 'utf8', env});
  assert.equal(result.status, 0, `${test} in ./setup: ${program} got exit ${result.status}, want 0\n${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  return result.stdout;
}

function recognize(drivers, commands) {
  const work = fs.mkdtempSync(path.join(os.tmpdir(), 'shell-o-replay-'));
  try {
    const overlay = path.join(work, 'overlay.json');
    const binary = path.join(work, 'replay.test');
    const output = path.join(work, 'results.json');
    fs.writeFileSync(overlay, JSON.stringify({Replace: {
      [path.resolve('setup/shell_o_replay_acceptance_test.go')]:
        path.join(__dirname, 'setup-spec-driver-shell-o-option__driver', 'replay_test.go.txt'),
    }}));
    run('go', ['test', '-overlay', overlay, '-c', '-o', binary, './setup'], process.env);
    const stdout = run(binary, [`-test.run=^${test}$`, '-test.count=1'], {
      ...process.env, SHELL_O_REPLAY_INPUT: JSON.stringify({drivers, commands}), SHELL_O_REPLAY_OUTPUT: output,
    });
    assert.ok(fs.existsSync(output), `${test} in ./setup got no results, want results from the named test (absent, skipped or ran zero times)\n${stdout}`);
    return JSON.parse(fs.readFileSync(output, 'utf8'));
  } finally {
    fs.rmSync(work, {recursive: true, force: true});
  }
}

function observe(drivers, rows) {
  const commands = rows.map(row => row.command);
  const actual = recognize(drivers, commands);
  const expected = rows.map(row => JSON.parse(row.recognized));
  const differences = [];
  if (actual.length !== expected.length) {
    differences.push(`got ${actual.length} results, want ${expected.length}`);
  }
  for (const [i, want] of expected.entries()) {
    if (actual[i] !== want) differences.push(`${commands[i]}: got ${actual[i]}, want ${want}`);
  }
  return differences;
}

if (require.main === module) {
  const [polarity] = process.argv.slice(2);
  assert.ok(polarity === 'good' || polarity === 'bad', 'want good or bad observer fixture');
  const differences = observe(['spec/replay.sh'], [
    {command: 'sh spec/replay.sh', recognized: 'true'},
    {command: 'sh -n spec/replay.sh', recognized: polarity === 'good' ? 'false' : 'true'},
  ]);
  console.log(differences.length ? differences.join('\n') : 'accepted');
  process.exitCode = differences.length ? 1 : 0;
} else {
  const {Given, Then} = require('@cucumber/cucumber');
  Given(prefix + 'the only tracked driver is {string}', function (driver) {
    this.shellOReplayDrivers = [driver];
  });
  Then(prefix + 'the replay recognizer returns the listed result for every command:', {timeout: 120_000}, function (table) {
    const differences = observe(this.shellOReplayDrivers, table.hashes());
    assert.equal(differences.length, 0, `${test} in ./setup: ${differences.join('\n')}`);
  });
}
