const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');
const {Given, When, Then, After} = require('@cucumber/cucumber');

function exec(world, cmd, args, cwd) {
  const result = cp.spawnSync(cmd, args, {cwd, env: world.env, encoding: 'utf8'});
  if (result.error) throw result.error;
  return result;
}

function git(world, ...args) {
  const r = exec(world, 'git', args, world.repo);
  assert.equal(r.status, 0, `git ${args.join(' ')}: ${r.stderr}`);
  return r.stdout.trim();
}

function initRepo(world) {
  world.base = fs.mkdtempSync(path.join(os.tmpdir(), 'setup-gitignore-runs-'));
  world.repo = path.join(world.base, 'repo');
  const home = path.join(world.base, 'home');
  const hooks = path.join(world.base, 'hooks');
  for (const dir of [world.repo, home, hooks]) fs.mkdirSync(dir);
  world.env = {...process.env, HOME: home, GIT_CONFIG_NOSYSTEM: '1', GIT_CONFIG_GLOBAL: '/dev/null'};
  for (const key of Object.keys(world.env)) {
    if (/^GIT_(AUTHOR|COMMITTER|CONFIG_COUNT|CONFIG_KEY_|CONFIG_VALUE_|DIR$|WORK_TREE$)/.test(key)) {
      delete world.env[key];
    }
  }
  git(world, 'init', '-q');
  git(world, 'config', 'commit.gpgsign', 'false');
  git(world, 'config', 'core.hooksPath', hooks);
  git(world, 'config', 'user.name', 'Fixture');
  git(world, 'config', 'user.email', 'fixture@example.invalid');
  world.binary = path.join(world.base, 'kogen-setup');
}

Given('setup-gitignore-kogen-runs: an empty Git repository with identity', function() {
  initRepo(this);
});

Given('setup-gitignore-kogen-runs: an empty Git repository with identity and .gitignore containing {string}', function(entry) {
  initRepo(this);
  fs.writeFileSync(path.join(this.repo, '.gitignore'), entry + '\n');
});

When('setup-gitignore-kogen-runs: I run kogen-setup on the repository', function() {
  if (!fs.existsSync(this.binary)) {
    const build = exec(this, 'go', ['build', '-o', this.binary, './cmd/kogen-setup'], process.cwd());
    assert.equal(build.status, 0, `build failed: ${build.stdout}${build.stderr}`);
  }
  this.run = exec(this, this.binary, [this.repo], this.base);
});

When('setup-gitignore-kogen-runs: file {string} exists with content {string}', function(rel, content) {
  const full = path.join(this.repo, rel);
  fs.mkdirSync(path.dirname(full), {recursive: true});
  fs.writeFileSync(full, content);
});

Then('setup-gitignore-kogen-runs: kogen-setup exits with code {int}', function(code) {
  assert.equal(this.run.status, code, `got exit ${this.run.status}, want ${code}; stderr: ${this.run.stderr}`);
  const parsed = JSON.parse(this.run.stdout);
  assert.equal(parsed.exit, code, `got JSON exit ${parsed.exit}, want ${code}`);
});

Then('setup-gitignore-kogen-runs: .gitignore contains {string} exactly {int} time', function(entry, want) {
  const gitignorePath = path.join(this.repo, '.gitignore');
  assert.equal(fs.existsSync(gitignorePath), true, '.gitignore does not exist');
  const content = fs.readFileSync(gitignorePath, 'utf8');
  const lines = content.split(/\r?\n/);
  const got = lines.filter((line) => line === entry).length;
  assert.equal(got, want, `.gitignore entry ${JSON.stringify(entry)}: got ${got}, want ${want}; content=${JSON.stringify(content)}`);
});

Then('setup-gitignore-kogen-runs: directories {string} and {string} exist', function(dirA, dirB) {
  for (const rel of [dirA, dirB]) {
    const full = path.join(this.repo, rel);
    assert.equal(fs.existsSync(full), true, `directory ${rel} does not exist`);
    assert.equal(fs.statSync(full).isDirectory(), true, `${rel} is not a directory`);
  }
});

Then('setup-gitignore-kogen-runs: file {string} has content {string}', function(rel, want) {
  const full = path.join(this.repo, rel);
  assert.equal(fs.existsSync(full), true, `file ${rel} does not exist`);
  const got = fs.readFileSync(full, 'utf8');
  assert.equal(got, want, `file ${rel}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('setup-gitignore-kogen-runs: directory {string} does not exist', function(rel) {
  const full = path.join(this.repo, rel);
  assert.equal(fs.existsSync(full), false, `${rel} should not exist`);
});

After(function() {
  if (this.base) fs.rmSync(this.base, {recursive: true, force: true});
});
