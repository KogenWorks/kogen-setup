const assert = require('node:assert/strict');
const {execFile} = require('node:child_process');
const path = require('node:path');
const {promisify} = require('node:util');
const {When, Then} = require('@cucumber/cucumber');

const run = promisify(execFile);
const root = path.resolve(__dirname, '../..');
const overlay = path.join(__dirname, 'setup-unset-clears-tracked-var__driver', 'overlay.json');
const scanner = 'setup/init_unset_variable.go';
const driver = 'setup/unset_clears_tracked_var_acceptance_test.go';
const test = 'TestSetupUnsetClearsTrackedVarAcceptance';
const prefix = 'setup-unset-clears-tracked-var: ';

When(prefix + 'setup scans this command without environment entries', {timeout: 120000}, async function (command) {
  const args = ['test', '-v', '-count=1', '-overlay', overlay, '-run', `^${test}$`, scanner, driver, '-args', command];
  this.scanLabel = `${test}, go ${args.map(arg => JSON.stringify(arg)).join(' ')}`;
  let stdout;
  try {
    ({stdout} = await run('go', args, {cwd: root}));
  } catch (error) {
    assert.fail(`${this.scanLabel}: got ${error.message}\n${error.stdout ?? ''}${error.stderr ?? ''}, want a successful scan`);
  }
  const results = [...stdout.matchAll(/^unset-variables=(.*)$/gm)];
  assert.equal(results.length, 1, `${this.scanLabel}: got ${JSON.stringify(stdout)}, want one unset-variables result`);
  this.scanResult = JSON.parse(results[0][1]);
});

Then(prefix + 'the unset variable array is:', function (expected) {
  const want = JSON.parse(expected);
  assert.deepStrictEqual(this.scanResult, want, `${this.scanLabel}: got ${JSON.stringify(this.scanResult)}, want ${JSON.stringify(want)}`);
});
