'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {execFile} = require('node:child_process');
const {promisify} = require('node:util');
const {Given, When, Then} = require('@cucumber/cucumber');

const run = promisify(execFile);
const prefix = 'compare-root-relative-npm-test-inputs: ';
const testName = 'TestCompareRootRelativeNpmTestInputsAcceptance';
const helper = 'features/steps/compare-root-relative-npm-test-inputs__driver/overlap_acceptance_test.go.txt';
let compiled;

function compile() {
  if (!compiled) {
    compiled = (async () => {
      const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'root-relative-npm-'));
      process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
      const overlay = path.join(dir, 'overlay.json');
      const target = path.join(dir, 'overlap.test');
      const injected = path.join(process.cwd(), 'setup', 'compare_root_relative_npm_test_inputs_acceptance_test.go');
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

function items(text) { return text.split(',').map(s => s.trim()).filter(Boolean); }

Given(prefix + 'the tracked files are {string}', function (files) {
  this.tracked = files.split(/\s+/).filter(Boolean);
  this.scripts = {};
});

Given(prefix + 'the root script {string} is {string}', function (name, command) {
  this.scripts[name] = command;
});

Given(prefix + 'the verified checks in order are {string}', function (checks) {
  this.checks = items(checks);
});

When(prefix + 'overlap selection runs', {timeout: -1}, async function () {
  const {dir, target} = await compile();
  const output = path.join(dir, 'result.json');
  fs.rmSync(output, {force: true});
  const args = ['-test.run=^' + testName + '$', '-test.count=1'];
  const input = JSON.stringify({scripts: this.scripts, tracked: this.tracked, checks: this.checks});
  let result;
  try {
    result = await run(target, args, {cwd: path.join(process.cwd(), 'setup'), maxBuffer: 8 * 1024 * 1024, env: {...process.env, COMPARE_ROOT_INPUT: input, COMPARE_ROOT_OUTPUT: output}});
  } catch (err) {
    assert.fail(`${testName} in ./setup (${args.join(' ')}) failed: ${err.message}\n${err.stdout}\n${err.stderr}`);
  }
  assert.ok(fs.existsSync(output), `${testName} in ./setup wrote no result (absent, skipped or ran zero times): ${result.stdout}\n${result.stderr}`);
  this.kept = JSON.parse(fs.readFileSync(output, 'utf8'));
});

Then(prefix + 'the kept checks are {string}', function (expected) {
  assert.deepEqual(this.kept, items(expected));
});
