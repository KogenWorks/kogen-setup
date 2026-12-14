'use strict';
const assert = require('node:assert/strict');
const {execFile} = require('node:child_process');
const fs = require('node:fs/promises');
const os = require('node:os');
const path = require('node:path');
const {promisify} = require('node:util');
const {Then} = require('@cucumber/cucumber');

const run = promisify(execFile);
const root = path.resolve(__dirname, '../..');
const testName = 'TestProxyHeaderEqualsAcceptance';
const invocation = `go test ./setup -run ^${testName}$`;

Then('setup-redact-proxy-header-equals: the scanner returns the expected text and detection flag for each command', {timeout: 120000}, async function (examples) {
  const rows = JSON.parse(examples);
  const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'proxy-header-equals-'));
  try {
    const overlay = path.join(dir, 'overlay.json');
    const output = path.join(dir, 'output.json');
    const input = path.join(dir, 'input.json');
    const target = path.join(root, 'setup', 'proxy_header_equals_acceptance_test.go');
    const driver = path.join(__dirname, 'setup-redact-proxy-header-equals__driver', 'observe_test.go.txt');
    await fs.writeFile(overlay, JSON.stringify({Replace: {[target]: driver}}));
    await fs.writeFile(input, JSON.stringify(rows.map(([command]) => command)));
    const {stdout, stderr} = await run('go', ['test', '-overlay', overlay, '-count=1', '-run', `^${testName}$`, './setup', '-args', input, output], {cwd: root});
    const data = await fs.readFile(output, 'utf8').catch(error => {
      throw new Error(`${invocation}: got ${error.code}; want observations from the named test (absent, skipped or ran zero times if no output file was produced)\n${stdout}${stderr}`);
    });
    const got = JSON.parse(data);
    const want = rows.map(([, text, found]) => [text, found]);
    assert.deepEqual(got, want, `${invocation}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
  } finally {
    await fs.rm(dir, {recursive: true, force: true});
  }
});
