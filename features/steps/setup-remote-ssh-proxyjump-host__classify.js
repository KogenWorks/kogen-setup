'use strict';
const assert = require('node:assert/strict');
const path = require('node:path');
const run = require('node:util').promisify(require('node:child_process').execFile);
const { When, Then } = require('@cucumber/cucumber');

const prefix = 'setup-remote-ssh-proxyjump-host: ';
const test = 'TestSetupRemoteSSHProxyJumpHostAcceptance';
const root = path.resolve(__dirname, '../..');
const overlay = path.join(__dirname, 'setup-remote-ssh-proxyjump-host__driver', 'overlay.json');

When(prefix + 'the classifier reads {string}', function (command) {
  this.command = command;
});

Then(prefix + 'the remote-host result is {word}', { timeout: 120000 }, async function (expected) {
  const context = `${test} in ./setup for ${JSON.stringify(this.command)}`;
  let output;
  try {
    ({ stdout: output } = await run('go', ['test', '-overlay', overlay, '-run', `^${test}$`, '-count=1', '-v', './setup', '-args', '--', this.command, expected], { cwd: root }));
  } catch (error) {
    assert.fail(`${context}: got ${error.message}\n${error.stdout || ''}${error.stderr || ''}, want a passing classifier observation`);
  }
  const got = output.split(/\r?\n/).filter((line) => /^--- (PASS|SKIP|FAIL): /.test(line));
  assert.ok(got.length === 1 && got[0].startsWith(`--- PASS: ${test} (`), `${context}: got ${JSON.stringify(got)}, want one passing run of ${test}\n${output}`);
});
