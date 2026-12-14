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
const testName = 'TestSetupInitCredentialAuthSchemeAcceptance';
let compiled;

async function compile() {
  const directory = fs.mkdtempSync(path.join(os.tmpdir(), 'init-credential-auth-'));
  process.once('exit', () => fs.rmSync(directory, {recursive: true, force: true}));
  const overlay = path.join(directory, 'overlay.json');
  const binary = path.join(directory, 'setup.test');
  const target = path.join(root, 'setup', 'init_credential_auth_scheme_acceptance_test.go');
  const helper = path.join(__dirname, 'setup-init-credentials-auth-scheme-env__driver', 'observe_test.go.txt');
  fs.writeFileSync(overlay, JSON.stringify({Replace: {[target]: helper}}));
  try {
    await run('go', ['test', '-c', '-overlay', overlay, '-o', binary, './setup'], {cwd: root});
  } catch (error) {
    throw new Error(`go test -c ./setup could not build ${testName}: ${error.message}`);
  }
  return {directory, binary};
}

Then('setup-init-credentials-auth-scheme-env: credential detection returns these results', {timeout: 120000}, async function (examples) {
  const rows = JSON.parse(examples);
  const commands = rows.map(([command]) => command);
  const want = rows.map(([, found, output]) => ({found, output}));
  const {directory, binary} = await (compiled ??= compile());
  const fixture = fs.mkdtempSync(path.join(directory, 'case-'));
  const input = path.join(fixture, 'input.json');
  const output = path.join(fixture, 'output.json');
  fs.writeFileSync(input, JSON.stringify(commands));
  const invocation = `./setup ${testName}`;
  let result;
  try {
    result = await run(binary, [`-test.run=^${testName}$`, '--', input, output], {cwd: path.join(root, 'setup')});
  } catch (error) {
    throw new Error(`${invocation} failed: ${error.message}\n${error.stdout}\n${error.stderr}`);
  }
  assert.ok(fs.existsSync(output), `${invocation}: got no results (test absent, skipped or ran zero times); want one result per command\n${result.stdout}\n${result.stderr}`);
  const got = JSON.parse(fs.readFileSync(output, 'utf8'));
  assert.deepEqual(got, want, `${invocation}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});
