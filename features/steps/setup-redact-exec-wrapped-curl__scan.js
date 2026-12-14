'use strict';
const assert = require('node:assert/strict');
const {execFile} = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {isDeepStrictEqual, promisify} = require('node:util');
const {Then} = require('@cucumber/cucumber');

Then('setup-redact-exec-wrapped-curl: the credential scanner returns these exact results', {timeout: -1}, async function (table) {
  const root = path.resolve(__dirname, '../..');
  const test = 'TestExecWrappedCurlAcceptanceProbe';
  const label = `go test ./setup -run ^${test}$`;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'exec-curl-'));
  try {
    const overlay = path.join(dir, 'overlay.json');
    const input = path.join(dir, 'input.json');
    const output = path.join(dir, 'output.json');
    const target = path.join(root, 'setup', 'exec_wrapped_curl_acceptance_test.go');
    const driver = path.join(__dirname, 'setup-redact-exec-wrapped-curl__driver', 'observe_test.go.txt');
    const rows = table.hashes();
    fs.writeFileSync(overlay, JSON.stringify({Replace: {[target]: driver}}));
    fs.writeFileSync(input, JSON.stringify(rows.map(row => row.command)));
    let run;
    try {
      run = await promisify(execFile)('go', ['test', '-overlay', overlay, '-count=1', '-run', `^${test}$`, './setup', '-args', input, output], {cwd: root});
    } catch (error) {
      throw new Error(`${label}: got ${error.code}, want success\n${error.stdout ?? ''}${error.stderr ?? ''}`);
    }
    assert.ok(fs.existsSync(output), `${label}: got no observations (test absent, skipped or ran zero times), want scanner results\n${run.stdout}${run.stderr}`);
    const got = JSON.parse(fs.readFileSync(output, 'utf8'));
    const mismatches = rows.flatMap((row, i) => {
      const want = [row.output, row.found === 'true'];
      return isDeepStrictEqual(got[i], want) ? [] :
        [`${row.command}: got ${JSON.stringify(got[i])}, want ${JSON.stringify(want)}`];
    });
    if (got.length !== rows.length) mismatches.push(`got ${got.length} results, want ${rows.length}`);
    assert.equal(mismatches.length, 0, `${label}: scanner result mismatches\n${mismatches.join('\n')}`);
  } finally {
    fs.rmSync(dir, {recursive: true, force: true});
  }
});
