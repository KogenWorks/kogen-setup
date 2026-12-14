const assert = require('node:assert/strict');
const {execFile} = require('node:child_process');
const {promisify} = require('node:util');
const {When, Then} = require('@cucumber/cucumber');

const run = promisify(execFile);
const prefix = 'setup-unset-vars-quoted-for-assign: ';
const driver = 'features/steps/setup-unset-vars-quoted-for-assign__driver';

async function observe(world, args, command) {
  world.command = command;
  const {stdout} = await run('go', ['run', ...args, command]);
  world.result = JSON.parse(stdout);
}

When(prefix + 'setup validates this check with a known empty environment', {timeout: 120000}, async function (command) {
  await observe(this, [`${driver}/main.go`], command);
});

When(prefix + 'setup scans this command without environment entries', {timeout: 120000}, async function (command) {
  await observe(this, ['-overlay', `${driver}/overlay.json`, `${driver}/testdata/scanner.go`], command);
});

Then(prefix + 'the result is exactly', function (expected) {
  const want = JSON.parse(expected);
  assert.deepStrictEqual(this.result, want,
    `${this.command}: got ${JSON.stringify(this.result)}, want ${JSON.stringify(want)}`);
});
