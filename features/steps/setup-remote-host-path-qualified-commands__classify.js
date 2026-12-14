'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const run = require('node:util').promisify(require('node:child_process').execFile);
const {When, Then} = require('@cucumber/cucumber');

const prefix = 'setup-remote-host-path-qualified-commands: ';
const test = 'TestSetupRemoteHostPathQualifiedCommandsAcceptance';
let compiled;

async function compile() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'remote-command-path-'));
  process.once('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const helper = path.join(__dirname, 'setup-remote-host-path-qualified-commands__driver', 'observe_test.go.txt');
  const target = path.resolve('setup', 'setup_remote_host_path_qualified_commands_acceptance_test.go');
  const overlay = path.join(dir, 'overlay.json');
  const binary = path.join(dir, 'setup.test');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[target]: helper}}));
  try {
    await run('go', ['test', '-c', '-trimpath', '-overlay', overlay, '-o', binary, './setup']);
    return binary;
  } catch (error) {
    assert.fail(`${test} in ./setup: go test -c exited ${error.code}\n${error.stdout}\n${error.stderr}`);
  }
}

When(prefix + 'the detector classifies {string}', {timeout: 120000}, async function (command) {
  const binary = await (compiled ??= compile());
  this.command = command;
  try {
    this.observation = await run(binary, [`-test.run=^${test}$`, '-test.count=1', '--', command], {cwd: path.resolve('setup')});
  } catch (error) {
    assert.fail(`${test} in ./setup for ${JSON.stringify(command)}: exited ${error.code}\n${error.stdout}\n${error.stderr}`);
  }
});

Then(prefix + 'it returns {word}', function (expected) {
  const {stdout, stderr} = this.observation;
  const results = [...stdout.matchAll(/^remote-host=(true|false)$/gm)].map(match => match[1]);
  assert.deepEqual(results, [expected], `${test} in ./setup for ${JSON.stringify(this.command)}: got ${JSON.stringify(results)}, want ${JSON.stringify([expected])}; exit 0; ${stdout}${stderr}`);
});
