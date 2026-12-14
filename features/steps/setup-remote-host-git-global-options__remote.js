'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {execFile} = require('node:child_process');
const {promisify} = require('node:util');
const {Given, When, Then} = require('@cucumber/cucumber');

const run = promisify(execFile);
const prefix = 'setup-remote-host-git-global-options: ';
const testName = 'TestSetupRemoteHostGitGlobalOptionsAcceptance';
const helper = 'features/steps/setup-remote-host-git-global-options__driver/remote_host_acceptance_test.go.txt';
let compiled;

function compile() {
  if (!compiled) {
    compiled = (async () => {
      const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'git-global-options-'));
      process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
      const overlay = path.join(dir, 'overlay.json');
      const target = path.join(dir, 'setup.test');
      const injected = path.join(process.cwd(), 'setup', 'setup_remote_host_git_global_options_acceptance_test.go');
      fs.writeFileSync(overlay, JSON.stringify({Replace: {[injected]: path.join(process.cwd(), helper)}}));
      try {
        await run('go', ['test', '-c', '-overlay', overlay, '-o', target, './setup'], {cwd: process.cwd(), maxBuffer: 8 * 1024 * 1024});
      } catch (err) {
        assert.fail(`compile ${testName} using go test -c ./setup: ${err.message}\n${err.stdout}\n${err.stderr}`);
      }
      return {dir, target};
    })();
  }
  return compiled;
}

Given(prefix + 'the git remotes are {string}', function (names) {
  this.remotes = names.split(/\s+/).filter(Boolean);
});

When(prefix + 'remote host detection runs on {string}', {timeout: -1}, async function (command) {
  const {dir, target} = await compile();
  const output = path.join(dir, 'result.json');
  fs.rmSync(output, {force: true});
  const args = ['-test.run=^' + testName + '$', '-test.count=1'];
  const input = JSON.stringify({command, remotes: this.remotes || []});
  let result;
  try {
    result = await run(target, args, {cwd: path.join(process.cwd(), 'setup'), maxBuffer: 8 * 1024 * 1024, env: {...process.env, GIT_GLOBAL_OPTIONS_INPUT: input, GIT_GLOBAL_OPTIONS_OUTPUT: output}});
  } catch (err) {
    assert.fail(`${testName} in ./setup (${args.join(' ')}) failed: ${err.message}\n${err.stdout}\n${err.stderr}`);
  }
  assert.ok(fs.existsSync(output), `${testName} in ./setup wrote no result (absent, skipped or ran zero times): ${result.stdout}\n${result.stderr}`);
  this.command = command;
  this.contacts = JSON.parse(fs.readFileSync(output, 'utf8'));
});

Then(prefix + 'the command contacts a remote host', function () {
  assert.equal(this.contacts, true, `want ${this.command} to contact a remote host, got ${this.contacts}`);
});

Then(prefix + 'the command does not contact a remote host', function () {
  assert.equal(this.contacts, false, `want ${this.command} not to contact a remote host, got ${this.contacts}`);
});
