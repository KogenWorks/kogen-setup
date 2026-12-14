'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const run = require('node:util').promisify(require('node:child_process').execFile);
const {When, Then} = require('@cucumber/cucumber');

const prefix = 'setup-remote-host-prefix-options: ';
const test = 'TestSetupRemoteHostPrefixOptionsAcceptance';
const helper = path.join(__dirname, 'setup-remote-host-prefix-options__driver', 'observe_test.go.txt');
let compiled;

async function compile() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'remote-prefix-options-'));
  process.once('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const overlay = path.join(dir, 'overlay.json');
  const binary = path.join(dir, 'setup.test');
  const target = path.resolve('setup', 'setup_remote_host_prefix_options_acceptance_test.go');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[target]: helper}}));
  try {
    await run('go', ['test', '-c', '-overlay', overlay, '-o', binary, './setup']);
  } catch (error) {
    assert.fail(`${test} in ./setup: go test -c exited ${error.code}\n${error.stdout}\n${error.stderr}`);
  }
  return binary;
}

When(prefix + 'remote host detection classifies {string}', {timeout: 120000}, async function (command) {
  const binary = await (compiled ??= compile());
  let result;
  try {
    result = await run(binary, [`-test.run=^${test}$`, '-test.count=1', '--', command], {cwd: path.resolve('setup')});
  } catch (error) {
    assert.fail(`${test} in ./setup exited ${error.code} for ${JSON.stringify(command)}\n${error.stdout}\n${error.stderr}`);
  }
  this.command = command;
  this.results = [...result.stdout.matchAll(/^remote-host=(true|false)$/gm)].map(match => match[1]);
  this.outcome = `exit 0; ${result.stdout}${result.stderr}`;
});

Then(prefix + 'remote host detection returns {word}', function (expected) {
  assert.deepEqual(this.results, [expected], `${test} in ./setup for ${JSON.stringify(this.command)}: got ${JSON.stringify(this.results)}, want [${JSON.stringify(expected)}]; ${this.outcome}`);
});
