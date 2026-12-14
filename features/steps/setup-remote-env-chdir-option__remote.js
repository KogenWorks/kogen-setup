'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const run = require('node:util').promisify(require('node:child_process').execFile);
const {Then} = require('@cucumber/cucumber');

const test = 'TestSetupRemoteEnvChdirAcceptance';
const helper = path.join(__dirname, 'setup-remote-env-chdir-option__driver', 'observe_test.go.txt');
let compiled;

async function compile() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'remote-env-chdir-'));
  process.once('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const overlay = path.join(dir, 'overlay.json');
  const binary = path.join(dir, 'setup.test');
  const target = path.resolve('setup', 'setup_remote_env_chdir_acceptance_test.go');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[target]: helper}}));
  await run('go', ['test', '-c', '-overlay', overlay, '-o', binary, './setup']);
  return binary;
}

Then('setup-remote-env-chdir-option: classifying {string} returns {word}', {timeout: 120000}, async function (command, expected) {
  let result;
  try {
    const binary = await (compiled ??= compile());
    result = await run(binary, [`-test.run=^${test}$`, '-test.count=1', '--', command], {cwd: path.resolve('setup')});
  } catch (error) {
    assert.fail(`${test} in ./setup for ${JSON.stringify(command)}: got ${error.message}\n${error.stdout ?? ''}${error.stderr ?? ''}; want one classifier result`);
  }
  const values = [...result.stdout.matchAll(/^remote-host=(true|false)$/gm)].map(match => match[1]);
  assert.deepEqual(values, [expected], `${test} in ./setup for ${JSON.stringify(command)}: got ${JSON.stringify(values)}, want ${JSON.stringify([expected])}; exit 0\n${result.stdout}${result.stderr}`);
});
