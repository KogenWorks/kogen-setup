'use strict';
const assert = require('node:assert/strict');
const {execFile} = require('node:child_process');
const path = require('node:path');
const {promisify} = require('node:util');

const run = promisify(execFile);
const root = path.resolve(__dirname, '../..');
const overlay = 'features/steps/interrupted-init-writes-nothing__driver/overlay.json';
const prefix = 'interrupted-init-writes-nothing: ';

async function runDriver(testName, extraEnv = {}) {
  const args = ['test', '-v', '-count=1', '-overlay', overlay, '-run', `^${testName}$`, './setup'];
  const label = `go ${args.join(' ')}`;
  let stdout = '';
  let stderr = '';
  try {
    ({stdout, stderr} = await run('go', args, {cwd: root, env: {...process.env, ...extraEnv}, maxBuffer: 10 * 1024 * 1024}));
  } catch (err) {
    assert.fail(`${label} failed for ${testName}: ${err.message}\n${err.stdout || ''}${err.stderr || ''}`);
  }
  assert.ok(stdout.includes(`--- PASS: ${testName} `), `${label}: ${testName} did not pass:\n${stdout}${stderr}`);
  const matches = [...stdout.matchAll(/^INTERRUPT-RESULT (.*)$/gm)];
  assert.equal(matches.length, 1, `${label}: expected 1 INTERRUPT-RESULT from ${testName}, got ${matches.length}:\n${stdout}`);
  return JSON.parse(matches[0][1]);
}

function observeInterruptedClean(res, wantExit) {
  assert.equal(res.is_interrupted, true, `expected *sys.Interrupted for ${res.signal}, got err=${JSON.stringify(res.err)}`);
  assert.equal(res.exit, wantExit, `expected exit ${wantExit} for ${res.signal}, got ${res.exit}`);
  assert.equal(res.kogen_exists, false, `expected .kogen not to exist after ${res.signal}, but it exists (records=${JSON.stringify(res.records)})`);
  assert.equal(res.head_after, res.head_before, `HEAD changed after ${res.signal}: before=${res.head_before} after=${res.head_after}`);
  assert.equal(res.git_status.trim(), '', `expected empty git status --porcelain after ${res.signal}, got ${JSON.stringify(res.git_status)}`);
}

function observeExistingPreserved(res) {
  assert.equal(res.models_interrupted, true, 'expected *sys.Interrupted in pre-existing .kogen/models.yaml repo');
  assert.equal(res.models_exit, 143, `expected exit 143 in pre-existing .kogen/models.yaml repo, got ${res.models_exit}`);
  assert.equal(res.models_unchanged, true, 'pre-existing .kogen/models.yaml was modified or deleted');
  assert.equal(res.models_local_exists, false, 'newly created .kogen/local folder remained after interrupt');
  assert.ok(!res.models_records || res.models_records.length === 0, `expected no record files after interrupt, got ${JSON.stringify(res.models_records)}`);

  assert.equal(res.prior_interrupted, true, 'expected *sys.Interrupted in repo with prior record');
  assert.equal(res.prior_exit, 143, `expected exit 143 in repo with prior record, got ${res.prior_exit}`);
  assert.equal(res.prior_models_unchanged, true, 'pre-existing .kogen/models.yaml was modified or deleted in prior-record repo');
  assert.equal(res.prior_file_unchanged, true, 'pre-existing .kogen/local/records/prior.ndjson was modified or deleted');
  assert.deepEqual(res.prior_record_names, ['prior.ndjson'], `expected only prior.ndjson to remain, got ${JSON.stringify(res.prior_record_names)}`);

  assert.equal(res.project_unchanged, true, 'pre-existing .kogen/project.yaml was modified or deleted');
  assert.ok(!res.project_records || res.project_records.length === 0, `expected no record files in pre-existing .kogen/project.yaml repo, got ${JSON.stringify(res.project_records)}`);
}

function observeRefusedCheck(res, wantExit, wantOutcome) {
  assert.equal(res.exit, wantExit, `expected exit ${wantExit}, got ${res.exit}: ${res.err}`);
  assert.equal(res.git_status.trim(), '', `expected clean git status, got ${JSON.stringify(res.git_status)}`);
  assert.ok(Array.isArray(res.records) && res.records.length === 1, `expected 1 record under .kogen/local/records, got ${JSON.stringify(res.records)}`);
  const lines = res.records[0].lines;
  assert.ok(Array.isArray(lines) && lines.length >= 2, `expected at least run_start and run_end, got ${JSON.stringify(lines)}`);
  const end = lines[lines.length - 1];
  assert.equal(end.event, 'run_end');
  assert.equal(end.outcome, wantOutcome);
}

if (require.main === module && process.argv[2] === '--control') {
  const mode = process.argv[3];
  const goodClean = {
    signal: 'SIGTERM', exit: 143, is_interrupted: true, err: 'interrupted',
    kogen_exists: false, head_before: 'abc123', head_after: 'abc123', git_status: '', records: null,
  };
  const goodExisting = {
    models_exit: 143, models_interrupted: true, models_unchanged: true, models_local_exists: false, models_records: null,
    prior_exit: 143, prior_interrupted: true, prior_models_unchanged: true, prior_file_unchanged: true, prior_record_names: ['prior.ndjson'],
    project_unchanged: true, project_records: null,
  };
  const goodRefused = {
    exit: 4, err: 'provider/init_invalid: bad', git_status: '',
    records: [{name: 'r1.ndjson', lines: [{event: 'run_start', command: 'init'}, {event: 'run_end', outcome: 'failed'}]}],
  };
  const clone = x => JSON.parse(JSON.stringify(x));
  const badCases = [
    () => { const x = clone(goodClean); x.kogen_exists = true; observeInterruptedClean(x, 143); },
    () => { const x = clone(goodClean); x.head_after = 'def456'; observeInterruptedClean(x, 143); },
    () => { const x = clone(goodClean); x.git_status = '?? .kogen/\n'; observeInterruptedClean(x, 143); },
    () => { const x = clone(goodExisting); x.models_unchanged = false; observeExistingPreserved(x); },
    () => { const x = clone(goodExisting); x.models_local_exists = true; observeExistingPreserved(x); },
    () => { const x = clone(goodExisting); x.prior_file_unchanged = false; observeExistingPreserved(x); },
    () => { const x = clone(goodExisting); x.prior_record_names = ['prior.ndjson', 'new.ndjson']; observeExistingPreserved(x); },
    () => { const x = clone(goodExisting); x.project_unchanged = false; observeExistingPreserved(x); },
    () => { const x = clone(goodRefused); x.records = []; observeRefusedCheck(x, 4, 'failed'); },
    () => { const x = clone(goodRefused); x.records[0].lines[1].outcome = 'ok'; observeRefusedCheck(x, 4, 'failed'); },
  ];
  if (mode === 'good') {
    observeInterruptedClean(goodClean, 143);
    observeExistingPreserved(goodExisting);
    observeRefusedCheck(goodRefused, 4, 'failed');
    console.log('accepted');
  } else {
    let accepted = 0;
    for (const fn of badCases) {
      try { fn(); accepted++; } catch (_) { /* expected rejection */ }
    }
    if (accepted === 0) {
      console.log('rejected');
      process.exitCode = 1;
    } else {
      console.log('accepted');
    }
  }
} else if (require.main !== module) {
  const {When, Then} = require('@cucumber/cucumber');

  When(prefix + 'init runs in a repository without .kogen and is interrupted with {string} during the model request', {timeout: 120000}, async function (signal) {
    this.interruptResult = await runDriver('TestAcceptInterruptDuringRequest', {ACCEPT_INTERRUPT_SIGNAL: signal});
  });

  Then(prefix + 'init ends interrupted with exit {int}, .kogen does not exist, HEAD is unchanged, and git status --porcelain is empty', function (wantExit) {
    observeInterruptedClean(this.interruptResult, wantExit);
  });

  When(prefix + 'init runs in a repository without .kogen and is interrupted with {string} and {string} during the model request', {timeout: 120000}, async function (sig1, sig2) {
    this.interruptResults = [
      await runDriver('TestAcceptInterruptDuringRequest', {ACCEPT_INTERRUPT_SIGNAL: sig1}),
      await runDriver('TestAcceptInterruptDuringRequest', {ACCEPT_INTERRUPT_SIGNAL: sig2}),
    ];
  });

  Then(prefix + 'both runs end interrupted with exits {int} and {int}, .kogen does not exist, HEAD is unchanged, and git status --porcelain is empty', function (exit1, exit2) {
    observeInterruptedClean(this.interruptResults[0], exit1);
    observeInterruptedClean(this.interruptResults[1], exit2);
  });

  When(prefix + 'init is interrupted in repositories with pre-existing .kogen\\/models.yaml, a prior record file, or .kogen\\/project.yaml', {timeout: 120000}, async function () {
    this.existingResult = await runDriver('TestAcceptInterruptPreservesExisting');
  });

  Then(prefix + 'pre-existing .kogen files stay unchanged and no record file or folder created by this init remains', function () {
    observeExistingPreserved(this.existingResult);
  });

  When(prefix + 'init runs with a refused check on both attempts', {timeout: 120000}, async function () {
    this.refusedResult = await runDriver('TestAcceptInterruptRefusedCheckKeepsRecord');
  });

  Then(prefix + 'init ends with exit {int} and leaves one run record with outcome {string}', function (wantExit, wantOutcome) {
    observeRefusedCheck(this.refusedResult, wantExit, wantOutcome);
  });
}
