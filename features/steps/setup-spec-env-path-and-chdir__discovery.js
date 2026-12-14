'use strict';

const assert = require('node:assert/strict');
const {spawnSync} = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const test = 'TestAcceptanceEnvPathAndChdirDiscovery';

function verify(driver, rows) {
  const work = fs.mkdtempSync(path.join(os.tmpdir(), 'setup-spec-env-path-and-chdir-'));
  try {
    const overlay = path.join(work, 'overlay.json');
    const input = path.join(work, 'input.json');
    const output = path.join(work, 'output.json');
    const scripts = Object.create(null);
    let makefile = '';
    for (const {declaration, command} of rows) {
      if (declaration.startsWith('npm run ')) {
        scripts[declaration.slice('npm run '.length)] = command;
      } else {
        makefile += `${declaration.slice('make '.length)}:\n\t${command}\n`;
      }
    }
    fs.writeFileSync(input, JSON.stringify({driver, packageJSON: JSON.stringify({scripts}), makefile}));
    fs.writeFileSync(overlay, JSON.stringify({Replace: {
      [path.resolve('setup/acceptance_env_path_and_chdir_test.go')]:
        path.join(__dirname, 'setup-spec-env-path-and-chdir__driver', 'discovery_test.go.txt'),
    }}));
    const args = ['test', '-overlay', overlay, './setup', '-run', `^${test}$`, '-count=1', '-args', input, output];
    const run = spawnSync('go', args, {encoding: 'utf8'});
    const details = `${test} (go test ./setup) got exit ${run.status}; stdout: ${run.stdout}\nstderr: ${run.stderr}`;
    if (run.error) throw run.error;
    if (run.status !== 0) throw new Error(`${details}\nwant exit 0 and discovery output`);
    if (!fs.existsSync(output)) throw new Error(`${details}\ngot no discovery output (test absent, skipped or ran zero times), want replay commands`);
    const actual = JSON.parse(fs.readFileSync(output, 'utf8'));
    const expected = rows.filter(row => row.replay === 'yes').map(row => row.declaration);
    assert.deepEqual(actual, expected, `${details}\ngot replay commands ${JSON.stringify(actual)}, want ${JSON.stringify(expected)}`);
  } finally {
    fs.rmSync(work, {recursive: true, force: true});
  }
}

if (require.main === module) {
  const polarity = process.argv[2];
  if (polarity !== 'good' && polarity !== 'bad') throw new Error('want good or bad observer control');
  try {
    verify('specs/replay.js', [
      {declaration: 'npm run replay', command: 'node specs/replay.js', replay: 'yes'},
      {declaration: 'make printed', command: `${polarity === 'good' ? 'echo' : 'node'} specs/replay.js`, replay: 'no'},
    ]);
    console.log('accepted');
  } catch (err) {
    if (err.code !== 'ERR_ASSERTION') throw err;
    console.log('rejected');
    process.exitCode = 1;
  }
} else {
  const {Then} = require('@cucumber/cucumber');
  Then('setup-spec-env-path-and-chdir: discovery returns exactly the declarations marked as replay for the tracked driver {string}:', {timeout: -1}, function (driver, table) {
    verify(driver, table.hashes());
  });
}
