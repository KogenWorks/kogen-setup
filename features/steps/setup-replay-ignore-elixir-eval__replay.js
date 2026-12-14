'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');

const prefix = 'setup-replay-ignore-elixir-eval: ';
const test = 'TestElixirEvalReplayAcceptance';
const target = `${test} in ./setup`;

function run(program, args) {
  const result = spawnSync(program, args, {encoding: 'utf8'});
  assert.equal(result.status, 0, `${target}: ${program} got exit ${result.status}, want 0\n${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  return result.stdout;
}

function observe(drivers, rows) {
  const work = fs.mkdtempSync(path.join(os.tmpdir(), 'elixir-eval-replay-'));
  try {
    const overlay = path.join(work, 'overlay.json');
    const binary = path.join(work, 'replay.test');
    const output = path.join(work, 'results.json');
    fs.writeFileSync(overlay, JSON.stringify({Replace: {
      [path.resolve('setup/elixir_eval_replay_acceptance_test.go')]:
        path.join(__dirname, 'setup-replay-ignore-elixir-eval__driver', 'observe_test.go.txt'),
    }}));
    const commands = rows.map(row => row.command);
    run('go', ['test', '-overlay', overlay, '-c', '-o', binary, './setup']);
    const stdout = run(binary, [`-test.run=^${test}$`, '-test.count=1', '--', JSON.stringify({drivers, commands}), output]);
    assert.ok(fs.existsSync(output), `${target}: got no results, want results from the named test (absent, skipped or ran zero times)\n${stdout}`);
    const actual = JSON.parse(fs.readFileSync(output, 'utf8'));
    const differences = [];
    if (actual.length !== rows.length) differences.push(`got ${actual.length} results, want ${rows.length}`);
    rows.forEach(({command, recognized}, i) => {
      const want = JSON.parse(recognized);
      if (actual[i] !== want) differences.push(`${command}: got ${actual[i]}, want ${want}`);
    });
    return differences;
  } finally {
    fs.rmSync(work, {recursive: true, force: true});
  }
}

if (require.main === module) {
  const [fixture] = process.argv.slice(2);
  assert.ok(fixture === 'good' || fixture === 'bad', `${target}: got ${fixture}, want good or bad observer fixture`);
  const differences = observe(['spec/replay.exs'], [
    {command: 'mix run spec/replay.exs', recognized: 'true'},
    {command: fixture === 'good' ? 'elixir -n spec/replay.exs' : 'elixir spec/replay.exs', recognized: 'false'},
  ]);
  console.log(differences.length ? differences.join('\n') : 'accepted');
  process.exitCode = differences.length ? 1 : 0;
} else {
  const {Given, Then} = require('@cucumber/cucumber');
  Given(prefix + 'the only tracked driver is {string}', function (driver) {
    this.elixirEvalDrivers = [driver];
  });
  Then(prefix + 'the replay recognizer returns the listed results:', {timeout: 120_000}, function (table) {
    const differences = observe(this.elixirEvalDrivers, table.hashes());
    assert.equal(differences.length, 0, `${target}:\n${differences.join('\n')}`);
  });
}
