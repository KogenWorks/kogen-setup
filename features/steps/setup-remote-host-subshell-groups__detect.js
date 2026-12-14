'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const run = require('node:util').promisify(require('node:child_process').execFile);
const {When, Then} = require('@cucumber/cucumber');

const prefix = 'setup-remote-host-subshell-groups: ';
const test = 'TestRemoteHostSubshellGroupsAcceptance';
const root = path.resolve(__dirname, '../..');
const setup = path.join(root, 'setup');
const helper = path.join(__dirname, 'setup-remote-host-subshell-groups__driver', 'observe_test.go.txt');
let compiled;

async function compile() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'remote-host-groups-'));
  process.once('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const overlay = path.join(dir, 'overlay.json');
  const executable = path.join(dir, 'setup.test');
  const target = path.join(setup, 'remote_host_subshell_groups_acceptance_test.go');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[target]: helper}}));
  await run('go', ['test', '-c', '-overlay', overlay, '-o', executable, './setup'], {cwd: root});
  return executable;
}

When(prefix + 'the classifier reads {string}', {timeout: 120000}, async function (command) {
  this.command = command;
  try {
    const executable = await (compiled ??= compile());
    const result = await run(executable, [`-test.run=^${test}$`, '-test.count=1', '--', command], {cwd: setup});
    this.output = result.stdout;
  } catch (error) {
    assert.fail(`${test} in ./setup for ${JSON.stringify(command)}: got ${error.message}\n${error.stdout ?? ''}${error.stderr ?? ''}, want successful compile and run`);
  }
});

Then(prefix + 'the remote-host result is {word}', function (expected) {
  const got = this.output.split(/\r?\n/).filter(line => line.startsWith('remote-host='));
  assert.deepEqual(got, [`remote-host=${expected}`], `${test} in ./setup for ${JSON.stringify(this.command)} (exit 0): got ${JSON.stringify(this.output)}, want one remote-host=${expected} line`);
});
