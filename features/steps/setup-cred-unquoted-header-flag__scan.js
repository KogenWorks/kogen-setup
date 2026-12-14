'use strict';
const assert = require('node:assert/strict');
const {execFile} = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {promisify} = require('node:util');
const {Then} = require('@cucumber/cucumber');

const run = promisify(execFile);
const root = path.resolve(__dirname, '../..');
const test = 'TestUnquotedHeaderFlagAcceptance';
const invocation = `go test ./setup -run ^${test}$`;

Then('setup-cred-unquoted-header-flag: the scanner returns these command results', {timeout: 120000}, async function (examples) {
  const rows = JSON.parse(examples);
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'unquoted-header-flag-'));
  try {
    const overlay = path.join(dir, 'overlay.json');
    const input = path.join(dir, 'input.json');
    const output = path.join(dir, 'output.json');
    const target = path.join(root, 'setup', 'unquoted_header_flag_acceptance_test.go');
    const helper = path.join(__dirname, 'setup-cred-unquoted-header-flag__driver', 'observe_test.go.txt');
    fs.writeFileSync(overlay, JSON.stringify({Replace: {[target]: helper}}));
    fs.writeFileSync(input, JSON.stringify(rows.map(([command]) => command)));
    let result;
    try {
      result = await run('go', ['test', '-overlay', overlay, '-count=1', '-run', `^${test}$`, './setup', '-args', input, output], {cwd: root});
    } catch (error) {
      throw new Error(`${invocation} failed: ${error.message}\n${error.stdout}\n${error.stderr}`);
    }
    assert.ok(fs.existsSync(output), `${invocation}: got no observations (test absent, skipped or ran zero times), want results for all commands\n${result.stdout}\n${result.stderr}`);
    const got = JSON.parse(fs.readFileSync(output, 'utf8'));
    const want = rows.map(([, found, output]) => ({found, output}));
    assert.deepEqual(got, want, `${invocation}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
  } finally {
    fs.rmSync(dir, {recursive: true, force: true});
  }
});
