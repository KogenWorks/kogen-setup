'use strict';
const assert = require('node:assert/strict');
const {execFileSync} = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {Then} = require('@cucumber/cucumber');

Then('setup-redact-curl-user-flags: the credential scanner returns these exact results', {timeout: 120000}, function (table) {
  const root = path.resolve(__dirname, '../..');
  const test = 'TestCurlUserFlagAcceptanceProbe';
  const label = `go test ./setup -run ^${test}$`;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'curl-user-flags-'));
  try {
    const overlay = path.join(dir, 'overlay.json');
    const input = path.join(dir, 'input.json');
    const output = path.join(dir, 'output.json');
    const target = path.join(root, 'setup', 'curl_user_flag_acceptance_test.go');
    const driver = path.join(__dirname, 'setup-redact-curl-user-flags__driver', 'observe_test.go.txt');
    const rows = table.hashes();
    fs.writeFileSync(overlay, JSON.stringify({Replace: {[target]: driver}}));
    fs.writeFileSync(input, JSON.stringify(rows.map(row => row.command)));
    let run;
    try {
      run = execFileSync('go', ['test', '-overlay', overlay, '-count=1', '-run', `^${test}$`, './setup', '-args', input, output], {cwd: root, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe']});
    } catch (error) {
      throw new Error(`${label}: got ${error.status ?? error.code}, want success\n${error.stdout ?? ''}${error.stderr ?? ''}`);
    }
    assert.ok(fs.existsSync(output), `${label}: got no observations (test absent, skipped or ran zero times), want scanner results\n${run}`);
    const got = JSON.parse(fs.readFileSync(output, 'utf8'));
    const want = rows.map(row => [row.output, row.found === 'true']);
    const mismatches = rows.flatMap((row, i) => {
      try {
        assert.deepEqual(got[i], want[i]);
        return [];
      } catch {
        return [`${row.command}: got ${JSON.stringify(got[i])}, want ${JSON.stringify(want[i])}`];
      }
    });
    if (got.length !== want.length) mismatches.push(`got ${got.length} results, want ${want.length}`);
    assert.equal(mismatches.length, 0, `${label}: scanner result mismatches\n${mismatches.join('\n')}`);
  } finally {
    fs.rmSync(dir, {recursive: true, force: true});
  }
});
