'use strict';
const assert = require('node:assert/strict');
const {execFile} = require('node:child_process');
const fs = require('node:fs/promises');
const os = require('node:os');
const path = require('node:path');
const {promisify} = require('node:util');
const {Then} = require('@cucumber/cucumber');

const run = promisify(execFile);
const root = path.resolve(__dirname, '../..');

Then('setup-cred-empty-username-url: scanning the command returns the specified text and detection flag', {timeout: 120000}, async function (example) {
  const [call, tuple] = example.split('\n');
  const command = JSON.parse(call.match(/^initCredentialLiteral\((.+)\)$/)[1]);
  const want = JSON.parse(`[${tuple.match(/^\((.+)\)$/)[1]}]`);
  const directory = await fs.mkdtemp(path.join(os.tmpdir(), 'setup-cred-url-'));
  try {
    const driver = path.join(__dirname, 'setup-cred-empty-username-url__driver');
    const overlay = path.join(directory, 'overlay.json');
    const target = path.join(root, 'setup', 'credential_empty_username_acceptance.go');
    const main = path.join(directory, 'main.go');
    const binary = path.join(directory, 'scan');
    await fs.writeFile(overlay, JSON.stringify({Replace: {[target]: path.join(driver, 'observe_test.go.txt')}}));
    await fs.copyFile(path.join(driver, 'main.go.txt'), main);
    await run('go', ['build', '-overlay', overlay, '-o', binary, main], {cwd: root});
    const {stdout} = await run(binary, [command], {cwd: root});
    const got = JSON.parse(stdout);
    assert.deepEqual(got, want, `initCredentialLiteral: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
  } finally {
    await fs.rm(directory, {recursive: true, force: true});
  }
});
