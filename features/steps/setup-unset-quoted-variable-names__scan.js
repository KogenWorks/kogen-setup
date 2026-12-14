const assert = require('node:assert/strict');
const {execFile} = require('node:child_process');
const path = require('node:path');
const {promisify} = require('node:util');
const {When, Then} = require('@cucumber/cucumber');

const run = promisify(execFile);
const root = path.resolve(__dirname, '../..');
const overlay = 'features/steps/setup-unset-quoted-variable-names__driver/overlay.json';
const test = 'TestSetupUnsetQuotedVariableNamesAcceptance';
const prefix = 'setup-unset-quoted-variable-names: ';

When(prefix + 'the scanner reads this command without environment entries:', {timeout: 120000}, async function (command) {
  const args = ['test', '-v', '-count=1', '-overlay', overlay, '-run', `^${test}$`, 'setup/init_unset_variable.go', 'setup/unset_quoted_variable_names_acceptance_test.go', '-args', command];
  this.scanLabel = `go ${args.map(arg => JSON.stringify(arg)).join(' ')}`;
  let stdout;
  try {
    ({stdout} = await run('go', args, {cwd: root}));
  } catch (error) {
    assert.fail(`${this.scanLabel}: got ${error.message}\n${error.stdout ?? ''}${error.stderr ?? ''}, want a successful scan`);
  }
  const results = [...stdout.matchAll(/^unset-variables=(.*)$/gm)];
  assert.equal(results.length, 1, `${this.scanLabel}: got ${JSON.stringify(stdout)}, want exactly one unset-variables result from ${test}`);
  this.scanResult = JSON.parse(results[0][1]);
});

Then(prefix + 'the scanner reports exactly these unset names:', function (expected) {
  const want = JSON.parse(expected);
  const got = this.scanResult;
  assert.deepStrictEqual(got, want, `${this.scanLabel}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});
