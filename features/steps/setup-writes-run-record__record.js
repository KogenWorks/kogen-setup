'use strict';
const assert = require('node:assert/strict');
const {execFile} = require('node:child_process');
const path = require('node:path');
const {promisify} = require('node:util');

const run = promisify(execFile);
const root = path.resolve(__dirname, '../..');
const overlay = 'features/steps/setup-writes-run-record__driver/overlay.json';
const prefix = 'setup-writes-run-record: ';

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
  const matches = [...stdout.matchAll(/^RECORD-RESULT (.*)$/gm)];
  assert.equal(matches.length, 1, `${label}: expected 1 RECORD-RESULT from ${testName}, got ${matches.length}:\n${stdout}`);
  return JSON.parse(matches[0][1]);
}

function oneRecord(res) {
  assert.ok(Array.isArray(res.records) && res.records.length === 1, `expected 1 record under .kogen/local/records, got ${JSON.stringify(res.records)}`);
  const lines = res.records[0].lines;
  assert.ok(Array.isArray(lines) && lines.length >= 2, `expected at least run_start and run_end, got ${JSON.stringify(lines)}`);
  return lines;
}

function assertCleanRecordsStatus(res) {
  assert.equal(res.git_status.trim(), '', `expected clean git status without .kogen/local/records, got ${JSON.stringify(res.git_status)}`);
}

function observeNative(res, version, check1, check2) {
  assert.equal(res.exit, 0, `expected exit 0, got ${res.exit}: ${res.err}\n${res.stderr}`);
  assert.ok(res.stderr.includes('input=1700 cached=0 output=70 reasoning=0 wall_ms='), `stderr missing unchanged usage line:\n${res.stderr}`);
  assertCleanRecordsStatus(res);
  const lines = oneRecord(res);
  const start = lines[0];
  const end = lines[lines.length - 1];
  assert.equal(start.event, 'run_start');
  assert.equal(start.command, 'init');
  assert.equal(start.kogen_version, version);
  assert.ok(start.lineup && start.lineup.init && start.lineup.init.model, `missing lineup.init: ${JSON.stringify(start.lineup)}`);

  const turns = lines.filter(l => l.event === 'model_turn');
  assert.equal(turns.length, 2, `expected 2 model_turn events, got ${turns.length}`);
  assert.equal(turns[0].role, 'init');
  assert.equal(turns[0].usage.input, 800);
  assert.equal(turns[0].usage.output, 40);
  assert.equal(turns[1].role, 'init');
  assert.equal(turns[1].usage.input, 900);
  assert.equal(turns[1].usage.output, 30);
  for (const t of turns) {
    assert.ok(Number.isInteger(t.wall_ms) && t.wall_ms >= 0, `invalid wall_ms: ${JSON.stringify(t)}`);
    for (const k of ['input', 'cached', 'write', 'output', 'reasoning']) {
      assert.ok(Object.prototype.hasOwnProperty.call(t.usage, k), `missing usage key ${k}`);
    }
  }

  const checks = lines.filter(l => l.event === 'check_run');
  const c1 = checks.find(c => c.name === check1);
  const c2 = checks.find(c => c.name === check2);
  assert.ok(c1, `missing check_run for ${check1}: ${JSON.stringify(checks)}`);
  assert.ok(c2, `missing check_run for ${check2}: ${JSON.stringify(checks)}`);
  assert.equal(c1.exit, 0);
  assert.equal(c1.source, 'run');
  assert.ok(Number.isInteger(c1.wall_ms) && c1.wall_ms >= 0);
  assert.equal(c2.exit, 2);
  assert.equal(c2.source, 'run');
  assert.ok(Number.isInteger(c2.wall_ms) && c2.wall_ms >= 0);

  assert.equal(end.event, 'run_end');
  assert.equal(end.outcome, 'ok');
  assert.ok(end.usage && end.usage.init, `missing run_end usage.init: ${JSON.stringify(end)}`);
  assert.equal(end.usage.init.input, 1700);
  assert.equal(end.usage.init.output, 70);
  assert.equal(end.usage.init.unknown_requests, 0);
}

function observeExternal(res) {
  assert.equal(res.exit, 0, `expected exit 0, got ${res.exit}: ${res.err}\n${res.stderr}`);
  assert.ok(res.stderr.includes('usage=unknown'), `stderr missing usage=unknown:\n${res.stderr}`);
  assert.equal(res.temp_dir_exists, false, 'external executor temporary folder was not removed');
  assertCleanRecordsStatus(res);
  const lines = oneRecord(res);
  const start = lines[0];
  const end = lines[lines.length - 1];
  assert.equal(start.event, 'run_start');
  assert.equal(start.command, 'init');
  assert.equal(start.lineup.init.tool, 'antigravity');

  const turns = lines.filter(l => l.event === 'model_turn');
  assert.equal(turns.length, 2, `expected 2 model_turn events, got ${turns.length}`);
  assert.equal(turns[0].usage.input, 120);
  assert.equal(turns[0].usage.output, 8);
  for (const k of ['input', 'cached', 'write', 'output', 'reasoning']) {
    assert.equal(turns[1].usage[k], null, `expected null for missing usage.${k}, got ${JSON.stringify(turns[1].usage[k])}`);
  }

  const tools = lines.filter(l => l.event === 'tool_use');
  assert.ok(tools.length >= 1, `expected at least 1 tool_use event, got ${JSON.stringify(tools)}`);
  assert.equal(tools[0].role, 'init');
  assert.equal(tools[0].name, 'Read');
  assert.equal(tools[0].status, 'ok');
  assert.ok(Number.isInteger(tools[0].elapsed_ms) && tools[0].elapsed_ms >= 0);

  assert.equal(end.event, 'run_end');
  assert.equal(end.outcome, 'ok');
  assert.equal(end.usage.init.input, 120);
  assert.equal(end.usage.init.output, 8);
  assert.equal(end.usage.init.unknown_requests, 1);
}

function observeRefusedCheck(res, outcome, errClass) {
  assert.equal(res.exit, 4, `expected exit 4, got ${res.exit}: ${res.err}`);
  assertCleanRecordsStatus(res);
  const lines = oneRecord(res);
  assert.equal(lines[0].event, 'run_start');
  assert.equal(lines[0].command, 'init');
  const end = lines[lines.length - 1];
  assert.equal(end.event, 'run_end');
  assert.equal(end.outcome, outcome);
  assert.equal(end.error_class, errClass);
  assert.ok(typeof end.failed_stage === 'string' && end.failed_stage.length > 0, `missing failed_stage: ${JSON.stringify(end)}`);
  assert.ok(typeof end.first_error === 'string' && end.first_error.length > 0, `missing first_error: ${JSON.stringify(end)}`);
  assert.ok(!/[\r\n]/.test(end.first_error), `first_error must be one line: ${JSON.stringify(end.first_error)}`);
}

function observePersonWait(res, kind) {
  assert.equal(res.exit, 0, `expected exit 0, got ${res.exit}: ${res.err}`);
  assertCleanRecordsStatus(res);
  const lines = oneRecord(res);
  const waits = lines.filter(l => l.event === 'wait' && l.kind === kind);
  assert.equal(waits.length, 1, `expected 1 wait event of kind ${kind}, got ${JSON.stringify(waits)}`);
  assert.ok(Number.isInteger(waits[0].wall_ms) && waits[0].wall_ms >= 0);
  const end = lines[lines.length - 1];
  assert.equal(end.event, 'run_end');
  assert.ok(end.waits && end.waits[kind] && end.waits[kind].count === 1, `expected run_end.waits.${kind}.count == 1, got ${JSON.stringify(end.waits)}`);
}

if (require.main === module && process.argv[2] === '--control') {
  const mode = process.argv[3];
  const goodNative = {
    exit: 0, err: '', stderr: 'kogen: init gpt-6.1-sol/high input=1700 cached=0 output=70 reasoning=0 wall_ms=5\n', git_status: '',
    records: [{name: 'r1.ndjson', lines: [
      {event: 'run_start', command: 'init', kogen_version: '1.2.3-test', lineup: {init: {tool: 'chatgpt', model: 'gpt-6.1-sol', effort: 'high'}}},
      {event: 'model_turn', role: 'init', round: 1, model: 'gpt-6.1-sol', effort: 'high', wall_ms: 2, usage: {input: 800, cached: 0, write: 0, output: 40, reasoning: 0}},
      {event: 'model_turn', role: 'init', round: 2, model: 'gpt-6.1-sol', effort: 'high', wall_ms: 3, usage: {input: 900, cached: 0, write: 0, output: 30, reasoning: 0}},
      {event: 'check_run', name: 'pass-check', command: 'test -f README.md', wall_ms: 1, exit: 0, source: 'run'},
      {event: 'check_run', name: 'fail-check', command: "sh -c 'exit 2'", wall_ms: 1, exit: 2, source: 'run'},
      {event: 'run_end', outcome: 'ok', usage: {init: {input: 1700, cached: 0, write: 0, output: 70, reasoning: 0, unknown_requests: 0}}},
    ]}],
  };
  const goodExternal = {
    exit: 0, err: '', stderr: 'kogen: init gemini-4-neon/high usage=unknown wall_ms=5\n', git_status: '', temp_dir_exists: false,
    records: [{name: 'r2.ndjson', lines: [
      {event: 'run_start', command: 'init', kogen_version: '', lineup: {init: {tool: 'antigravity', model: 'gemini-4-neon', effort: 'high'}}},
      {event: 'tool_use', role: 'init', round: 1, name: 'Read', elapsed_ms: 0, status: 'ok'},
      {event: 'model_turn', role: 'init', round: 1, model: 'gemini-4-neon', effort: 'high', wall_ms: 2, usage: {input: 120, cached: 20, write: 0, output: 8, reasoning: 3}},
      {event: 'model_turn', role: 'init', round: 2, model: 'gemini-4-neon', effort: 'high', wall_ms: 2, usage: {input: null, cached: null, write: null, output: null, reasoning: null}},
      {event: 'run_end', outcome: 'ok', usage: {init: {input: 120, cached: 20, write: 0, output: 8, reasoning: 3, unknown_requests: 1}}},
    ]}],
  };
  const goodRefused = {
    exit: 4, err: 'provider/init_invalid: bad', stderr: '', git_status: '',
    records: [{name: 'r3.ndjson', lines: [
      {event: 'run_start', command: 'init', kogen_version: '', lineup: {init: {tool: 'chatgpt', model: 'gpt-6.1-sol', effort: 'high'}}},
      {event: 'run_end', outcome: 'failed', error_class: 'provider', failed_stage: 'ask', first_error: 'provider/init_invalid: bad'},
    ]}],
  };
  const goodWait = {
    exit: 0, err: '', stderr: '', git_status: '',
    records: [{name: 'r4.ndjson', lines: [
      {event: 'run_start', command: 'init', kogen_version: '', lineup: {init: {tool: 'chatgpt', model: 'gpt-6.1-sol', effort: 'high'}}},
      {event: 'wait', kind: 'person', wall_ms: 4},
      {event: 'run_end', outcome: 'ok', waits: {person: {count: 1, wall_ms: 4}}},
    ]}],
  };
  const clone = x => JSON.parse(JSON.stringify(x));
  const badCases = [
    () => { const x = clone(goodNative); x.records = []; observeNative(x, '1.2.3-test', 'pass-check', 'fail-check'); },
    () => { const x = clone(goodNative); x.records[0].lines[0].kogen_version = ''; observeNative(x, '1.2.3-test', 'pass-check', 'fail-check'); },
    () => { const x = clone(goodNative); x.records[0].lines = x.records[0].lines.filter(l => l.event !== 'check_run'); observeNative(x, '1.2.3-test', 'pass-check', 'fail-check'); },
    () => { const x = clone(goodNative); x.git_status = '?? .kogen/local/records/r1.ndjson\n'; observeNative(x, '1.2.3-test', 'pass-check', 'fail-check'); },
    () => { const x = clone(goodExternal); x.records[0].lines[3].usage.input = 0; observeExternal(x); },
    () => { const x = clone(goodExternal); x.records[0].lines = x.records[0].lines.filter(l => l.event !== 'tool_use'); observeExternal(x); },
    () => { const x = clone(goodExternal); x.temp_dir_exists = true; observeExternal(x); },
    () => { const x = clone(goodRefused); x.records[0].lines[1].outcome = 'ok'; observeRefusedCheck(x, 'failed', 'provider'); },
    () => { const x = clone(goodRefused); x.records[0].lines[1].first_error = 'line1\nline2'; observeRefusedCheck(x, 'failed', 'provider'); },
    () => { const x = clone(goodWait); x.records[0].lines = x.records[0].lines.filter(l => l.event !== 'wait'); observePersonWait(x, 'person'); },
  ];
  if (mode === 'good') {
    observeNative(goodNative, '1.2.3-test', 'pass-check', 'fail-check');
    observeExternal(goodExternal);
    observeRefusedCheck(goodRefused, 'failed', 'provider');
    observePersonWait(goodWait, 'person');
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

  When(prefix + 'native init runs with two scripted turns of input 800\\/900 and output 40\\/30, two scripted checks, and version {string}', {timeout: 120000}, async function (version) {
    this.recordResult = await runDriver('TestAcceptRunRecordNative', {ACCEPT_KOGEN_VERSION: version});
  });

  Then(prefix + 'the run record records two native model turns totaling input 1700 and output 70, version {string}, check runs for {string} and {string}, and clean git status', function (version, check1, check2) {
    observeNative(this.recordResult, version, check1, check2);
  });

  When(prefix + 'external init runs with two scripted rounds including a tool call and a round with missing usage', {timeout: 120000}, async function () {
    this.recordResult = await runDriver('TestAcceptRunRecordExternal');
  });

  Then(prefix + 'the run record records two external model turns with null figures on the missing-usage round, unknown_requests 1, a tool_use event, removed temporary folder, and clean git status', function () {
    observeExternal(this.recordResult);
  });

  When(prefix + 'native init runs with a refused check on both attempts', {timeout: 120000}, async function () {
    this.recordResult = await runDriver('TestAcceptRunRecordRefusedCheck');
  });

  Then(prefix + 'the run record closes with outcome {string}, error_class {string}, a one-line first_error, and clean git status', function (outcome, errClass) {
    observeRefusedCheck(this.recordResult, outcome, errClass);
  });

  When(prefix + 'init runs with two saved routes and interactive selection', {timeout: 120000}, async function () {
    this.recordResult = await runDriver('TestAcceptRunRecordPersonWait');
  });

  Then(prefix + 'the run record includes a wait event of kind {string} and run_end counts 1 person wait', function (kind) {
    observePersonWait(this.recordResult, kind);
  });
}
