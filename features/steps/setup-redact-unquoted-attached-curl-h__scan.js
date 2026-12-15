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
const name = 'TestUnquotedAttachedCurlHeaderAcceptance';
const invocation = `go test ./setup -run ^${name}$`;

Then('setup-redact-unquoted-attached-curl-h: scanning the command text returns each expected command and detection flag', {timeout: -1}, async function (examples) {
  const rows = JSON.parse(examples);
  const dir = await fs.mkdtemp(path.join(os.tmpdir(), 'unquoted-attached-curl-header-'));
  try {
    const overlay = path.join(dir, 'overlay.json');
    const input = path.join(dir, 'input.json');
    const output = path.join(dir, 'output.json');
    const target = path.join(root, 'setup', 'unquoted_attached_curl_header_acceptance_test.go');
    const driver = path.join(__dirname, 'setup-redact-unquoted-attached-curl-h__driver', 'observe_test.go.txt');
    await fs.writeFile(overlay, JSON.stringify({Replace: {[target]: driver}}));
    await fs.writeFile(input, JSON.stringify(rows.map(([command]) => command)));
    const {stdout, stderr} = await run('go', ['test', '-overlay', overlay, '-timeout=0', '-count=1', '-run', `^${name}$`, './setup', '-args', input, output], {cwd: root, maxBuffer: Infinity});
    const data = await fs.readFile(output, 'utf8').catch(error => {
      throw new Error(`${invocation}: got ${error.code}; want observations from the named test, not an absent, skipped or zero-run test\n${stdout}${stderr}`);
    });
    const got = JSON.parse(data);
    const want = rows.map(([, text, found]) => [text, found]);
    assert.deepEqual(got, want, `${invocation}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
  } finally {
    await fs.rm(dir, {recursive: true, force: true});
  }
});
