const assert = require('node:assert/strict');
const {execFile} = require('node:child_process');
const path = require('node:path');
const {promisify} = require('node:util');
const {When, Then} = require('@cucumber/cucumber');

const run = promisify(execFile);
const root = path.resolve(__dirname, '../..');
const overlay = path.join(__dirname, 'setup-unset-var-assign-default__driver', 'overlay.json');
const scanner = 'setup/init_unset_variable.go';
const driver = 'setup/unset_var_assign_default_acceptance_test.go';
const test = 'TestSetupUnsetVarAssignDefaultAcceptance';
const prefix = 'setup-unset-var-assign-default: ';

When(prefix + 'setup scans {string} with no environment entries', {timeout: 120000}, async function (command) {
  this.scanLabel = `${test} in ${scanner} for ${JSON.stringify(command)}`;
  let stdout;
  try {
    ({stdout} = await run('go', ['test', '-v', '-count=1', '-overlay', overlay, '-run', `^${test}$`, scanner, driver, '-args', command], {cwd: root}));
  } catch (error) {
    assert.fail(`${this.scanLabel}: got ${error.message}\n${error.stdout ?? ''}${error.stderr ?? ''}, want a successful scan`);
  }
  const results = Array.from(stdout.matchAll(/^unset-variables=(.*)$/gm), match => match[1]);
  assert.equal(results.length, 1, `${this.scanLabel}: got ${JSON.stringify(stdout)}, want one unset-variables result`);
  this.scanResult = JSON.parse(results[0]);
});

Then(prefix + 'the unset variable array is', function (expected) {
  const want = JSON.parse(expected);
  assert.deepStrictEqual(this.scanResult, want, `${this.scanLabel}: got ${JSON.stringify(this.scanResult)}, want ${JSON.stringify(want)}`);
});
