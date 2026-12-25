const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');
const crypto = require('node:crypto');
const assert = require('node:assert/strict');
const {Given, When, Then} = require('@cucumber/cucumber');

const PROJECT_YAML = '.kogen/project.yaml';
// sha256 of .kogen/project.yaml at the base commit.
const PROJECT_YAML_SHA256 = '8d69c6052fb743cc91fda9eb509678b3ec3aaddfdc149667d7fab98d4d312270';
const INTENT_PATHS = ['.kogen/intents/setup-make-check-entry/', 'features/steps/setup-make-check-entry__'];

function makeEnv(extra) {
  const env = {...process.env, ...extra};
  delete env.MAKEFLAGS;
  delete env.MAKELEVEL;
  delete env.MFLAGS;
  return env;
}

function lines(text) {
  return text.split('\n').map(line => line.trim()).filter(line => line !== '');
}

const STUBS = {
  gofmt: '#!/bin/sh\necho "gofmt $*" >> "$SMCE_LOG"\nif [ -n "$SMCE_GOFMT_OUT" ]; then echo "$SMCE_GOFMT_OUT"; fi\n',
  go: '#!/bin/sh\necho "go $*" >> "$SMCE_LOG"\nif [ "$1" = "$SMCE_GO_FAIL" ]; then exit "$SMCE_GO_CODE"; fi\n',
};

Given('setup-make-check-entry: a scratch directory with stub gofmt and go programs', function () {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'smce-'));
  const bin = path.join(dir, 'bin');
  fs.mkdirSync(bin);
  for (const [name, body] of Object.entries(STUBS)) fs.writeFileSync(path.join(bin, name), body, {mode: 0o755});
  this.smce = {dir, bin, log: path.join(dir, 'stub.log'), gofmtOut: '', goFail: '', goCode: 1, run: null};
});

Given('setup-make-check-entry: the stub gofmt lists an unformatted file', function () {
  this.smce.gofmtOut = 'unformatted.go';
});

Given('setup-make-check-entry: the stub gofmt lists no files', function () {
  this.smce.gofmtOut = '';
});

Given('setup-make-check-entry: the stub go fails with exit code {int} on its {word} subcommand', function (code, sub) {
  this.smce.goFail = sub;
  this.smce.goCode = code;
});

When('setup-make-check-entry: I run make -n check at the repository root', function () {
  this.dry = cp.spawnSync('make', ['-n', 'check'], {cwd: process.cwd(), env: makeEnv({}), encoding: 'utf8', timeout: 60000});
});

When('setup-make-check-entry: I run make check in the scratch directory', function () {
  const s = this.smce;
  fs.rmSync(s.log, {force: true});
  fs.rmSync(path.join(s.dir, 'Makefile'), {force: true});
  const source = path.join(process.cwd(), 'Makefile');
  if (fs.existsSync(source)) fs.copyFileSync(source, path.join(s.dir, 'Makefile'));
  s.run = cp.spawnSync('make', ['check'], {
    cwd: s.dir,
    env: makeEnv({PATH: `${s.bin}${path.delimiter}${process.env.PATH}`, SMCE_LOG: s.log, SMCE_GOFMT_OUT: s.gofmtOut, SMCE_GO_FAIL: s.goFail, SMCE_GO_CODE: String(s.goCode)}),
    encoding: 'utf8',
    timeout: 60000,
  });
});

Then('setup-make-check-entry: the printed commands are, in order:', function (expected) {
  const r = this.dry;
  assert.equal(r.status, 0, `make -n check exit ${r.status}\nstdout: ${r.stdout}\nstderr: ${r.stderr}`);
  assert.deepStrictEqual(lines(r.stdout), lines(expected), `commands printed by make -n check:\n${r.stdout}`);
});

Then('setup-make-check-entry: make exits non-zero reporting exit code {int} of the failing command, having run the stub programs exactly as follows:', function (code, expected) {
  const s = this.smce, r = s.run;
  const logged = fs.existsSync(s.log) ? lines(fs.readFileSync(s.log, 'utf8')) : [];
  const output = `make check exit ${r.status}\nstdout: ${r.stdout}\nstderr: ${r.stderr}`;
  assert.deepStrictEqual(logged, lines(expected), `stub programs run by make check:\n${output}`);
  assert.ok(r.status !== null && r.status !== 0, `make check exited zero or did not finish after a failing command\n${output}`);
  const reported = /\[[^\]]*\bcheck\] Error (\d+)\s*$/m.exec(r.stderr || '');
  assert.ok(reported, `make did not report the failing command's exit code (Error <code>)\n${output}`);
  assert.equal(Number(reported[1]), code, `exit code of the failing command as reported by make\n${output}`);
});

Then('setup-make-check-entry: the README tells the reader to run make check before finishing a change', function () {
  const readme = fs.readFileSync('README.md', 'utf8');
  const paragraphs = readme.split(/\n[ \t]*\n/);
  const ok = paragraphs.some(p => p.includes('make check') && /\bbefore\b/i.test(p) && /\bfinish/i.test(p) && /\bchange\b/i.test(p));
  assert.ok(ok, 'no README paragraph contains make check together with before, finish and change');
});

Then('setup-make-check-entry: the project configuration file is byte-for-byte the base commit version', function () {
  const sha = crypto.createHash('sha256').update(fs.readFileSync(PROJECT_YAML)).digest('hex');
  assert.equal(sha, PROJECT_YAML_SHA256, `sha256 of ${PROJECT_YAML}`);
});

Then('setup-make-check-entry: no tracked file other than Makefile and README.md differs from the base commit', function () {
  const r = cp.spawnSync('git', ['diff', '--name-only', 'HEAD'], {cwd: process.cwd(), encoding: 'utf8'});
  assert.equal(r.status, 0, `git diff exit ${r.status}: ${r.stderr}`);
  const others = lines(r.stdout).filter(f => f !== 'Makefile' && f !== 'README.md' && !INTENT_PATHS.some(p => f.startsWith(p)));
  assert.deepStrictEqual(others, [], 'tracked files changed besides Makefile and README.md');
});

Then('setup-make-check-entry: the repository root has a Makefile', function () {
  assert.ok(fs.statSync('Makefile').isFile(), 'Makefile is not a regular file');
});
