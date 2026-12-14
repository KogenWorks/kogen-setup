'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const run = require('node:util').promisify(require('node:child_process').execFile);
const { When, Then } = require('@cucumber/cucumber');

const prefix = 'setup-remote-ssh-control-opts: ';
const test = 'TestSetupRemoteSSHControlOptsAcceptance';
const root = path.resolve(__dirname, '../..');
let compiled;

async function compile() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'setup-remote-ssh-control-opts-'));
  process.once('exit', () => fs.rmSync(dir, { recursive: true, force: true }));
  const overlay = path.join(dir, 'overlay.json');
  const binary = path.join(dir, 'setup.test');
  const target = path.join(root, 'setup', 'setup_remote_ssh_control_opts_acceptance_test.go');
  const helper = path.join(__dirname, 'setup-remote-ssh-control-opts__driver', 'observe_test.go.txt');
  fs.writeFileSync(overlay, JSON.stringify({ Replace: { [target]: helper } }));
  await run('go', ['test', '-c', '-overlay', overlay, '-o', binary, './setup'], { cwd: root });
  return binary;
}

When(prefix + 'the classifier reads {string}', { timeout: 120000 }, async function (command) {
  this.command = command;
  try {
    const binary = await (compiled ??= compile());
    const result = await run(binary, [`-test.run=^${test}$`, '-test.count=1', '--', command], { cwd: path.join(root, 'setup') });
    this.stdout = result.stdout;
  } catch (error) {
    assert.fail(`${test} in ./setup for ${JSON.stringify(command)}: got ${error.message}\n${error.stdout || ''}${error.stderr || ''}, want a successful classifier observation`);
  }
});

Then(prefix + 'the remote-host result is {word}', function (expected) {
  const want = `remote-host=${expected}\nPASS\n`;
  const got = this.stdout.replace(/\r\n/g, '\n');
  assert.equal(got, want, `${test} in ./setup for ${JSON.stringify(this.command)}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});
