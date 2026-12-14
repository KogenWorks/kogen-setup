'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');

const test = 'TestSpecDriverEnvOptionsAcceptance';
const prefix = 'setup-spec-driver-env-options: ';

function run(program, args, env) {
  const result = spawnSync(program, args, {encoding: 'utf8', env});
  assert.equal(result.status, 0, `${test} in ./setup: ${program} ${args.join(' ')} got exit ${result.status}, want 0\n${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  return result;
}

function discover(rows) {
  const work = fs.mkdtempSync(path.join(os.tmpdir(), prefix.trimEnd().slice(0, -1) + '-'));
  try {
    const overlay = path.join(work, 'overlay.json');
    const binary = path.join(work, 'discovery.test');
    const input = path.join(work, 'input.json');
    const output = path.join(work, 'output.json');
    fs.writeFileSync(overlay, JSON.stringify({Replace: {
      [path.resolve('setup/spec_driver_env_options_acceptance_test.go')]:
        path.resolve('features/steps/setup-spec-driver-env-options__driver/discovery_test.go.txt'),
    }}));
    fs.writeFileSync(input, JSON.stringify(rows.map(({source, command, tracked}) => ({
      source, command, tracked: tracked.split(' '),
    }))));
    run('go', ['test', '-overlay', overlay, '-c', '-o', binary, './setup'], process.env);
    const result = run(binary, [`-test.run=^${test}$`, '-test.count=1'], {
      ...process.env, SPEC_DRIVER_ENV_INPUT: input, SPEC_DRIVER_ENV_OUTPUT: output,
    });
    assert.ok(fs.existsSync(output), `${test} in ./setup got no discovery output, want one record per fixture (test absent, skipped or ran zero times)\n${result.stdout}\n${result.stderr}`);
    return JSON.parse(fs.readFileSync(output, 'utf8'));
  } finally {
    fs.rmSync(work, {recursive: true, force: true});
  }
}

function observe(actual, expected) {
  assert.deepEqual(actual, expected, `${test} in ./setup: got different replay commands than wanted\ngot: ${JSON.stringify(actual)}\nwant: ${JSON.stringify(expected)}`);
}

if (require.main === module) {
  const [file, polarity] = process.argv.slice(2);
  assert.ok(polarity === 'good' || polarity === 'bad', 'want good or bad observer fixture');
  const fixture = JSON.parse(fs.readFileSync(file, 'utf8'));
  try {
    observe(fixture[polarity], fixture.expected);
    console.log('accepted');
  } catch (err) {
    if (err.code !== 'ERR_ASSERTION') throw err;
    console.log('rejected');
    process.exitCode = 1;
  }
} else {
  const {When, Then} = require('@cucumber/cucumber');
  When(prefix + 'Init discovers replay commands in these committed fixtures:', {timeout: -1}, function (table) {
    const rows = table.hashes();
    this.envReplayActual = discover(rows);
    this.envReplayExpected = rows.map(({source, command, replay}) => ({
      source, command, replay: replay === 'none' ? [] : [replay],
    }));
  });
  Then(prefix + 'each fixture has exactly its expected replay commands', function () {
    observe(this.envReplayActual, this.envReplayExpected);
  });
}
