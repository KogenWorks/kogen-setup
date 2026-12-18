'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const run = require('node:util').promisify(require('node:child_process').execFile);
const {When, Then} = require('@cucumber/cucumber');

const root = path.resolve(__dirname, '../..');
const prefix = 'setup-init-command-key-single-quote-backslash-v2: ';
const test = 'TestSetupInitCommandKeySingleQuoteBackslashV2Acceptance';
let compiled;

async function compile() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'init-command-key-'));
  process.once('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const helper = path.join(__dirname, 'setup-init-command-key-single-quote-backslash-v2__driver', 'observe_test.go.txt');
  const target = path.join(root, 'setup', 'setup_init_command_key_single_quote_backslash_v2_acceptance_test.go');
  const overlay = path.join(dir, 'overlay.json');
  const binary = path.join(dir, 'setup.test');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[target]: helper}}));
  try {
    await run('go', ['test', '-c', '-trimpath', '-overlay', overlay, '-o', binary, './setup'], {cwd: root});
    return binary;
  } catch (error) {
    assert.fail(`${test} in ./setup: go test -c exited ${error.code}\n${error.stdout ?? ''}\n${error.stderr ?? ''}`);
  }
}

async function runObserver(mode, args) {
  const binary = await (compiled ??= compile());
  const label = `${test} in ./setup (${mode} ${JSON.stringify(args)})`;
  try {
    const result = await run(binary, [`-test.run=^${test}$`, '-test.count=1', '--', mode, ...args], {cwd: path.join(root, 'setup')});
    return {label, stdout: result.stdout, stderr: result.stderr};
  } catch (error) {
    assert.fail(`${label}: exited ${error.code}\n${error.stdout ?? ''}\n${error.stderr ?? ''}`);
  }
}

When(prefix + 'setup normalizes the command key for:', {timeout: 120000}, async function (command) {
  const {label, stdout, stderr} = await runObserver('key', [command]);
  const results = [...stdout.matchAll(/^command-key=(.*)$/gm)];
  assert.equal(results.length, 1, `${label}: got ${JSON.stringify(stdout)}, want one command-key result; ${stderr}`);
  this.label = label;
  this.commandKey = JSON.parse(results[0][1]);
});

Then(prefix + 'the command key is:', function (expected) {
  assert.equal(this.commandKey, expected, `${this.label}: got ${JSON.stringify(this.commandKey)}, want ${JSON.stringify(expected)}`);
});

When(prefix + 'setup merges detected setup command:', {timeout: 120000}, function (command) {
  this.detectedSetup = command;
});

When(prefix + 'with proposed setup command:', {timeout: 120000}, async function (command) {
  const {label, stdout, stderr} = await runObserver('merge-setup', [this.detectedSetup, command]);
  const results = [...stdout.matchAll(/^merged-setup=(.*)$/gm)];
  assert.equal(results.length, 1, `${label}: got ${JSON.stringify(stdout)}, want one merged-setup result; ${stderr}`);
  this.label = label;
  this.mergedSetup = JSON.parse(results[0][1]);
});

Then(prefix + 'the merged setup commands are:', function (expected) {
  const want = JSON.parse(expected);
  assert.deepStrictEqual(this.mergedSetup, want, `${this.label}: got ${JSON.stringify(this.mergedSetup)}, want ${JSON.stringify(want)}`);
});
