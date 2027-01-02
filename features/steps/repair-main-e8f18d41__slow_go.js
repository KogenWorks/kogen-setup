const assert = require('node:assert/strict');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { Given, When, Then } = require('@cucumber/cucumber');

Given('repair-main-e8f18d41: the generator tests are compiled', { timeout: 115000 }, function () {
  this.dir = fs.mkdtempSync(path.join(os.tmpdir(), 'slowgo-'));
  this.binary = path.join(this.dir, 'generate.test');
  execFileSync('go', ['test', '-c', '-o', this.binary, './generate'], {
    env: { ...process.env, GOFLAGS: '-trimpath' },
    stdio: 'pipe',
  });
});

Given('repair-main-e8f18d41: every go command a spec check starts takes {int} seconds longer', function (seconds) {
  const goroot = execFileSync('go', ['env', 'GOROOT'], { encoding: 'utf8' }).trim();
  const quote = (value) => "'" + value.replaceAll("'", "'\\''") + "'";
  this.bin = path.join(this.dir, 'bin');
  this.log = path.join(this.dir, 'calls');
  fs.mkdirSync(this.bin);
  fs.writeFileSync(
    path.join(this.bin, 'go'),
    `#!/bin/sh\necho "$*" >> ${quote(this.log)}\nsleep ${seconds}\nexec ${quote(path.join(goroot, 'bin', 'go'))} "$@"\n`,
    { mode: 0o755 },
  );
});

When('repair-main-e8f18d41: the generator test {string} runs', { timeout: 118000 }, function (name) {
  const run = spawnSync(this.binary, ['-test.v', '-test.run', `^${name}$`, '-test.timeout', '110s'], {
    cwd: path.resolve('generate'),
    env: { ...process.env, GOFLAGS: '-trimpath', PATH: this.bin + path.delimiter + process.env.PATH },
    encoding: 'utf8',
    timeout: 115000,
  });
  this.test = name;
  this.status = run.status;
  this.output = `${run.stdout}${run.stderr}`;
  this.calls = fs.existsSync(this.log) ? fs.readFileSync(this.log, 'utf8').split('\n').filter(Boolean) : [];
  fs.rmSync(this.dir, { recursive: true, force: true });
});

Then('repair-main-e8f18d41: it passes after {int} slowed go commands', function (count) {
  const context = `${this.test} in ./generate: exit ${this.status}\n${this.output}`;
  assert.equal(this.status, 0, `want exit 0, got ${context}`);
  assert.ok(this.output.includes(`--- PASS: ${this.test} (`), `want a PASS of ${this.test}, got ${context}`);
  assert.equal(this.calls.length, count, `want ${count} go commands, got ${this.calls.length} for ${context}`);
});
