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
const test = 'TestSetupCredentialParensAcceptance';
const invocation = `./setup ${test}`;
let compiled;

async function compile() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'credential-parens-'));
  process.once('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const target = path.join(root, 'setup', 'credential_parens_acceptance_test.go');
  const helper = path.join(__dirname, 'setup-credentials-split-subshell-parens__driver', 'observe_test.go.txt');
  const overlay = path.join(dir, 'overlay.json');
  const binary = path.join(dir, 'setup.test');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[target]: helper}}));
  await run('go', ['test', '-c', '-overlay', overlay, '-o', binary, './setup'], {cwd: root});
  return {dir, binary};
}

Then('setup-credentials-split-subshell-parens: credential detection returns these results', {timeout: 120000}, async function (examples) {
  const rows = JSON.parse(examples);
  let got;
  const want = rows.map(([, output, matched]) => ({output, matched}));
  try {
    const {dir, binary} = await (compiled ??= compile());
    const fixture = fs.mkdtempSync(path.join(dir, 'case-'));
    const input = path.join(fixture, 'commands.json');
    const output = path.join(fixture, 'results.json');
    fs.writeFileSync(input, JSON.stringify(rows.map(([command]) => command)));
    const result = await run(binary, [`-test.run=^${test}$`, '--', input, output], {cwd: root});
    if (!fs.existsSync(output)) {
      throw new Error(`got no results (test absent, skipped, or ran zero times)\n${result.stdout}\n${result.stderr}`);
    }
    got = JSON.parse(fs.readFileSync(output, 'utf8'));
  } catch (error) {
    throw new Error(`${invocation}: want a result for each command; ${error.message}`);
  }
  assert.deepEqual(got, want, `${invocation}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});
