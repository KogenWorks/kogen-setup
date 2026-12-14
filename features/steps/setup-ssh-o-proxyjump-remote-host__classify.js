'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const run = require('node:util').promisify(require('node:child_process').execFile);
const { Then } = require('@cucumber/cucumber');

const root = path.resolve(__dirname, '../..');
const overlay = path.join(__dirname, 'setup-ssh-o-proxyjump-remote-host__driver', 'overlay.json');
const test = 'TestSetupSSHOProxyJumpRemoteHostAcceptance';
let compiled;

async function compile() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'setup-ssh-o-proxyjump-remote-host-'));
  process.once('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
  const binary = path.join(dir, 'setup.test');
  await run('go', ['test', '-c', '-overlay', overlay, '-o', binary, './setup'], { cwd: root });
  return binary;
}

Then('setup-ssh-o-proxyjump-remote-host: classifying {string} reports {word}', { timeout: -1 }, async function (command, expected) {
  const context = `${test} in ./setup for ${JSON.stringify(command)}`;
  let stdout;
  try {
    const binary = await (compiled ??= compile());
    ({ stdout } = await run(binary, [`-test.run=^${test}$`, '-test.count=1', '--', command], { cwd: path.join(root, 'setup') }));
  } catch (error) {
    assert.fail(`${context}: got ${error.message}\n${error.stdout || ''}${error.stderr || ''}, want a successful classifier observation`);
  }
  const got = stdout.replace(/\r\n/g, '\n');
  const want = `remote-host=${expected}\nPASS\n`;
  assert.equal(got, want, `${context}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});
