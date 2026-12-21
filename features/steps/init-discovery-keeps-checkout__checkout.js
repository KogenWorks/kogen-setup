'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');

const ROOT = process.cwd();
const P = 'init-discovery-keeps-checkout: ';
const VALID = {setup: [], fix: [], checks: [], protect: []};

const claudeSource = `#!${process.execPath}
const fs = require('node:fs');
const path = require('node:path');
const cp = require('node:child_process');
const a = process.argv.slice(2);
if (a[0] === '--version') { console.log('2.1.318 (Claude Code)'); process.exit(0); }
if (a[0] === 'auth') { console.log(JSON.stringify({loggedIn: true, authMethod: 'claude.ai', apiProvider: 'firstParty', subscriptionType: 'max'})); process.exit(0); }
const at = a.indexOf('--session-id') >= 0 ? a.indexOf('--session-id') : a.indexOf('--resume');
const sid = a[at + 1];
const token = fs.readFileSync(3, 'utf8');
if (token !== 'fixture-token') throw Error('fixture token not delivered');
let input = '';
process.stdin.on('data', b => input += b);
process.stdin.on('end', () => {
  const action = process.env.CHECKOUT_FIXTURE_ACTION || 'none';
  const cwd = process.cwd();
  const git = (...args) => {
    const r = cp.spawnSync('git', args, {cwd, encoding: 'utf8'});
    if (r.status !== 0) { process.stderr.write('fixture git failed: ' + r.stderr); process.exit(9); }
  };
  if (action === 'edit-tracked-and-untracked') {
    fs.appendFileSync(path.join(cwd, 'README.md'), 'agent edit\\n');
    fs.writeFileSync(path.join(cwd, 'scratch.txt'), 'temp\\n');
  } else if (action === 'untracked-only') {
    fs.writeFileSync(path.join(cwd, 'scratch.txt'), 'temp\\n');
  } else if (action === 'index-only') {
    git('add', 'README.md');
  } else if (action === 'commit') {
    fs.writeFileSync(path.join(cwd, 'committed.txt'), 'committed\\n');
    git('add', 'committed.txt');
    git('commit', '-qm', 'agent-commit');
  } else if (action === 'edit-hook') {
    const hook = path.join(cwd, '.git', 'hooks', 'pre-commit');
    fs.mkdirSync(path.dirname(hook), {recursive: true});
    fs.writeFileSync(hook, '#!/bin/sh\\nexit 0\\n', {mode: 0o755});
  } else if (action === 'set-hooks-path') {
    git('config', 'core.hooksPath', '/secret/hooks/sentinel-value');
  } else if (action === 'kogen-local') {
    const p = path.join(cwd, '.kogen', 'local', 'note.txt');
    fs.mkdirSync(path.dirname(p), {recursive: true});
    fs.writeFileSync(p, 'local scratch\\n');
  } else if (action === 'edit-tracked-and-error') {
    fs.appendFileSync(path.join(cwd, 'README.md'), 'agent edit\\n');
    process.stderr.write('simulated round failure\\n');
    process.exit(1);
  } else if (action === 'edit-25-tracked') {
    for (let i = 1; i <= 25; i++) {
      const name = 'f' + String(i).padStart(2, '0') + '.txt';
      fs.appendFileSync(path.join(cwd, name), 'agent edit\\n');
    }
  }
  console.log(JSON.stringify({type: 'system', subtype: 'init', cwd, session_id: sid, mcp_servers: [], model: 'claude-sonnet-5-5', permissionMode: 'bypassPermissions', apiKeySource: 'none', claude_code_version: '2.1.318'}));
  console.log(JSON.stringify({type: 'result', subtype: 'success', is_error: false, num_turns: 1, session_id: sid, result: '', terminal_reason: 'completed', stop_reason: 'end_turn', permission_denials: [], structured_output: ${JSON.stringify(VALID)}, total_cost_usd: 0}));
});
`;

let built = null;
function binary() {
  if (built) return built;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'init-checkout-bin-'));
  const exe = path.join(dir, 'kogen-setup');
  const r = cp.spawnSync('go', ['build', '-o', exe, './cmd/kogen-setup'], {cwd: ROOT, encoding: 'utf8', timeout: 240000});
  assert.equal(r.status, 0, `go build -o ${exe} ./cmd/kogen-setup failed with status ${r.status}: ${r.error || ''}${r.stdout}${r.stderr}`);
  built = exe;
  return exe;
}

function sync(cmd, args, cwd, env) {
  const r = cp.spawnSync(cmd, args, {cwd, env, encoding: 'utf8', timeout: 60000});
  assert.equal(r.status, 0, `${cmd} ${args.join(' ')}: ${r.error || ''}\n${r.stdout}${r.stderr}`);
  return r.stdout.trim();
}

function put(p, text, mode = 0o600) {
  fs.mkdirSync(path.dirname(p), {recursive: true});
  fs.writeFileSync(p, text, {mode});
}

async function runInit(action, opts = {}) {
  const exe = binary();
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'init-checkout-'));
  const repo = path.join(tmp, 'repo');
  const home = path.join(tmp, 'home');
  const bin = path.join(tmp, 'bin');
  for (const d of [repo, home, bin, path.join(tmp, 'cucumber')]) fs.mkdirSync(d, {recursive: true});
  try {
    const env = {
      ...process.env,
      HOME: home,
      GIT_CONFIG_GLOBAL: '/dev/null',
      GIT_CONFIG_NOSYSTEM: '1',
      KOGEN_CLAUDE_CODE_URL: 'http://127.0.0.1:1',
      CHECKOUT_FIXTURE_ACTION: action,
    };
    for (const k of Object.keys(env)) {
      if (/^(GIT_(AUTHOR|COMMITTER|DIR|WORK_TREE|CONFIG_COUNT|CONFIG_KEY_|CONFIG_VALUE_)|ANTHROPIC_|OPENAI_|CLAUDE_CODE_OAUTH|KOGEN_ACCEPTANCE_|KOGEN_QUINT|KOGEN_INIT_ROUTE)/.test(k)) {
        delete env[k];
      }
    }
    put(path.join(bin, 'node'), '#!/bin/sh\n[ -n "$KOGEN_ACCEPTANCE_REPORT" ] && echo \'{}\' > "$KOGEN_ACCEPTANCE_REPORT"\nexit 0\n', 0o755);
    env.PATH = bin + ':' + process.env.PATH;
    env.KOGEN_NODE = path.join(bin, 'node');
    env.KOGEN_CUCUMBER = path.join(tmp, 'cucumber');

    put(path.join(home, '.kogen/credentials/claude-code.json'), JSON.stringify({provider: 'claude-code', api_key: 'fixture-token'}));
    put(path.join(home, '.kogen/claude-code/2.1.318/claude'), claudeSource, 0o700);
    for (const d of ['.kogen/claude-code', '.kogen/claude-code/2.1.318']) fs.chmodSync(path.join(home, d), 0o700);

    const git = (...a) => sync('git', a, repo, env);
    git('init', '-q');
    git('config', 'user.name', 'Fixture');
    git('config', 'user.email', 'fixture@example.invalid');
    git('config', 'commit.gpgsign', 'false');
    put(path.join(repo, 'README.md'), '# Fixture\n', 0o644);
    if (opts.trackedCount) {
      for (let i = 1; i <= opts.trackedCount; i++) {
        const name = 'f' + String(i).padStart(2, '0') + '.txt';
        put(path.join(repo, name), `file ${i}\n`, 0o644);
      }
    }
    git('add', '-A');
    git('commit', '-qm', 'Seed');
    const headBefore = git('rev-parse', 'HEAD');

    if (opts.preexisting) {
      put(path.join(repo, 'README.md'), '# Fixture\npreexisting edit\n', 0o644);
      put(path.join(repo, 'preexisting.txt'), 'keep me\n', 0o644);
    }

    const child = await new Promise((resolve, reject) => {
      const p = cp.spawn(exe, [repo], {cwd: tmp, env, stdio: ['ignore', 'pipe', 'pipe']});
      let out = '', err = '';
      const timer = setTimeout(() => { p.kill('SIGKILL'); reject(new Error('kogen-setup exceeded 120 seconds')); }, 120000);
      p.stdout.on('data', b => out += b);
      p.stderr.on('data', b => err += b);
      p.on('error', reject);
      p.on('close', code => { clearTimeout(timer); resolve({code, out, err}); });
    });

    let result = null;
    try { result = JSON.parse(child.out); } catch (_) { /* checked by observers */ }
    const headAfter = git('rev-parse', 'HEAD');
    const readmeAfter = fs.existsSync(path.join(repo, 'README.md')) ? fs.readFileSync(path.join(repo, 'README.md'), 'utf8') : null;
    const preexistingExists = fs.existsSync(path.join(repo, 'preexisting.txt'));
    const preexistingContent = preexistingExists ? fs.readFileSync(path.join(repo, 'preexisting.txt'), 'utf8') : null;
    const scratchExists = fs.existsSync(path.join(repo, 'scratch.txt'));
    const kogenDir = path.join(repo, '.kogen');
    const kogenExists = fs.existsSync(kogenDir) && fs.readdirSync(kogenDir).some(name => name !== 'local');
    const kogenProjectExists = fs.existsSync(path.join(repo, '.kogen', 'project.yaml'));
    const kogenModelsExists = fs.existsSync(path.join(repo, '.kogen', 'models.yaml'));
    const kogenLocalNoteExists = fs.existsSync(path.join(repo, '.kogen', 'local', 'note.txt'));

    return {
      action,
      code: child.code,
      stdout: child.out,
      stderr: child.err,
      result,
      headBefore,
      headAfter,
      readmeAfter,
      preexistingExists,
      preexistingContent,
      scratchExists,
      kogenExists,
      kogenProjectExists,
      kogenModelsExists,
      kogenLocalNoteExists,
    };
  } finally {
    fs.rmSync(tmp, {recursive: true, force: true});
  }
}

function describe(o) {
  return `action=${o.action} exit=${o.code}\nstdout: ${o.stdout}\nstderr:\n${o.stderr}`;
}

function observeSuccess(o) {
  assert.equal(o.code, 0, describe(o));
  assert.ok(o.result && o.result.exit === 0 && o.result.error === null && o.result.configuration, `kogen-setup result: ${describe(o)}`);
  assert.equal(o.kogenProjectExists, true, `.kogen/project.yaml missing: ${describe(o)}`);
  assert.equal(o.kogenModelsExists, true, `.kogen/models.yaml missing: ${describe(o)}`);
}

function observeNoExtraOutput(o) {
  assert.ok(!o.stderr.includes('candidate/'), `unexpected candidate message: ${describe(o)}`);
  assert.ok(!/discovery (changed|moved)/i.test(o.stderr), `unexpected checkout message: ${describe(o)}`);
}

function observePreexistingIntact(o) {
  assert.equal(o.readmeAfter, '# Fixture\npreexisting edit\n', `pre-existing tracked edit altered: ${describe(o)}`);
  assert.equal(o.preexistingExists, true, `pre-existing untracked file missing: ${describe(o)}`);
  assert.equal(o.preexistingContent, 'keep me\n', `pre-existing untracked file altered: ${describe(o)}`);
}

function observeRejected(o, reason, token) {
  assert.equal(o.code, 1, `expected exit 1: ${describe(o)}`);
  assert.ok(o.result && o.result.exit === 1 && o.result.configuration === null && typeof o.result.error === 'string', `kogen-setup result: ${describe(o)}`);
  assert.ok(o.stderr.includes(`candidate/${reason}`), `stderr missing candidate/${reason}: ${describe(o)}`);
  assert.ok(o.stderr.includes(token), `stderr missing ${JSON.stringify(token)}: ${describe(o)}`);
  assert.match(o.stderr, /left in place/i, `stderr missing left in place: ${describe(o)}`);
  assert.match(o.stderr, /wrote nothing/i, `stderr missing wrote nothing: ${describe(o)}`);
  assert.equal(o.kogenProjectExists, false, `.kogen/project.yaml must not exist: ${describe(o)}`);
  assert.equal(o.kogenModelsExists, false, `.kogen/models.yaml must not exist: ${describe(o)}`);
}

function observeNoKogenDir(o) {
  assert.equal(o.kogenExists, false, `.kogen directory must not exist: ${describe(o)}`);
}

function observeHeadUnchanged(o) {
  assert.equal(o.headAfter, o.headBefore, `HEAD moved unexpectedly: ${describe(o)}`);
}

function observeScratchRemoved(o) {
  assert.equal(o.scratchExists, false, `scratch.txt was not removed: ${describe(o)}`);
}

function observeTrackedEditRemains(o) {
  assert.ok(o.readmeAfter && o.readmeAfter.includes('agent edit\n'), `tracked edit did not remain: ${describe(o)}`);
}

function observeOutputExcludes(o, text) {
  assert.ok(!o.stderr.includes(text), `stderr leaked ${JSON.stringify(text)}: ${describe(o)}`);
  assert.ok(!o.stdout.includes(text), `stdout leaked ${JSON.stringify(text)}: ${describe(o)}`);
}

function observeKogenLocalKept(o) {
  assert.equal(o.kogenLocalNoteExists, true, `.kogen/local/note.txt was removed: ${describe(o)}`);
}

function observeChangedBound(o, maxListed, remaining) {
  const all = o.stderr.split('\n').filter(l => l !== '');
  const changedIndices = [];
  for (let i = 0; i < all.length; i++) {
    if (/^\s*changed:\s+/.test(all[i])) changedIndices.push(i);
  }
  assert.equal(changedIndices.length, maxListed, `expected ${maxListed} changed lines, got ${changedIndices.length}: ${describe(o)}`);
  const lastIdx = changedIndices[changedIndices.length - 1];
  const trailing = all.slice(lastIdx + 1).join('\n');
  assert.match(trailing, new RegExp(`\\b${remaining}\\b`), `missing remaining count ${remaining} after listed paths: ${describe(o)}`);
  for (let i = maxListed + 1; i <= maxListed + remaining; i++) {
    const omitted = 'f' + String(i).padStart(2, '0') + '.txt';
    assert.ok(!o.stderr.includes(omitted), `omitted path ${omitted} should not be listed: ${describe(o)}`);
  }
}

if (require.main === module && process.argv[2] === '--control') {
  (async () => {
    const mode = process.argv[3];
    let clean;
    try {
      clean = await runInit('none', {preexisting: true});
      observeSuccess(clean);
      observeNoExtraOutput(clean);
      observePreexistingIntact(clean);
    } catch (e) {
      console.log('broken');
      console.error(e.stack);
      process.exitCode = 2;
      return;
    }
    const rejectedBase = {
      ...clean,
      code: 1,
      stdout: JSON.stringify({exit: 1, configuration: null, error: 'candidate/baseline_changed: discovery changed the checkout; the change was left in place and init wrote nothing'}),
      stderr: 'candidate/baseline_changed: discovery changed the checkout; the change was left in place and init wrote nothing\n  changed: README.md\n',
      result: {exit: 1, configuration: null, error: 'candidate/baseline_changed: discovery changed the checkout; the change was left in place and init wrote nothing'},
      headAfter: clean.headBefore,
      readmeAfter: '# Fixture\nagent edit\n',
      scratchExists: false,
      kogenExists: false,
      kogenProjectExists: false,
      kogenModelsExists: false,
    };
    const pinRejected = {
      ...rejectedBase,
      stderr: 'candidate/execution_state_changed: discovery changed Git execution state; the change was left in place and init wrote nothing\n  changed: core.hooksPath\n',
      result: {exit: 1, configuration: null, error: 'candidate/execution_state_changed: discovery changed Git execution state; the change was left in place and init wrote nothing'},
    };
    const twentyLines = Array.from({length: 20}, (_, i) => `  changed: f${String(i + 1).padStart(2, '0')}.txt`).join('\n');
    const twentyFiveLines = Array.from({length: 25}, (_, i) => `  changed: f${String(i + 1).padStart(2, '0')}.txt`).join('\n');
    const boundGood = {
      ...rejectedBase,
      stderr: `candidate/baseline_changed: discovery changed the checkout; the change was left in place and init wrote nothing\n${twentyLines}\n  ... and 5 more\n`,
    };
    const cases = mode === 'bad' ? [
      () => observeRejected({...rejectedBase, code: 0}, 'baseline_changed', 'README.md'),
      () => observeRejected({...rejectedBase, stderr: 'candidate/head_moved: discovery moved HEAD; the change was left in place and init wrote nothing\n  changed: HEAD\n'}, 'baseline_changed', 'README.md'),
      () => observeRejected({...rejectedBase, stderr: 'candidate/baseline_changed: discovery changed the checkout; the change was left in place and init wrote nothing\n  changed: other.txt\n'}, 'baseline_changed', 'README.md'),
      () => observeScratchRemoved({...rejectedBase, scratchExists: true}),
      () => observeTrackedEditRemains({...rejectedBase, readmeAfter: '# Fixture\n'}),
      () => observeNoKogenDir({...rejectedBase, kogenExists: true}),
      () => observeOutputExcludes({...pinRejected, stderr: pinRejected.stderr + '  /secret/hooks/sentinel-value\n'}, '/secret/hooks/sentinel-value'),
      () => observeChangedBound({...rejectedBase, stderr: `candidate/baseline_changed: discovery changed the checkout; the change was left in place and init wrote nothing\n${twentyFiveLines}\n`}, 20, 5),
      () => observeChangedBound({...rejectedBase, stderr: `candidate/baseline_changed: discovery changed the checkout; the change was left in place and init wrote nothing\n${twentyLines}\n`}, 20, 5),
    ] : [
      () => { observeRejected(rejectedBase, 'baseline_changed', 'README.md'); observeScratchRemoved(rejectedBase); observeTrackedEditRemains(rejectedBase); observeNoKogenDir(rejectedBase); observeHeadUnchanged(rejectedBase); },
      () => { observeRejected(pinRejected, 'execution_state_changed', 'core.hooksPath'); observeOutputExcludes(pinRejected, '/secret/hooks/sentinel-value'); },
      () => { observeRejected(boundGood, 'baseline_changed', 'f01.txt'); observeChangedBound(boundGood, 20, 5); },
    ];
    let accepted = 0;
    for (const c of cases) {
      try { c(); accepted++; } catch (e) { if (mode !== 'bad') console.error(e.stack); }
    }
    if (mode === 'bad') {
      if (accepted === 0) { console.log('rejected'); process.exitCode = 1; }
      else console.log('accepted');
    } else if (accepted === cases.length) {
      console.log('accepted');
    } else {
      console.log('rejected');
      process.exitCode = 1;
    }
  })();
} else if (require.main !== module) {
  const {When, Then} = require('@cucumber/cucumber');
  When(P + 'init runs with pre-existing changes and discovery action {string}', {timeout: 120000}, async function (action) {
    this.initCheckout = await runInit(action, {preexisting: true});
  });
  When(P + 'init runs with discovery action {string}', {timeout: 120000}, async function (action) {
    this.initCheckout = await runInit(action, {preexisting: false});
  });
  When(P + 'init runs with {int} tracked files and discovery action {string}', {timeout: 120000}, async function (count, action) {
    this.initCheckout = await runInit(action, {preexisting: false, trackedCount: count});
  });
  Then(P + 'init succeeds without checkout warnings', function () {
    observeSuccess(this.initCheckout);
    observeNoExtraOutput(this.initCheckout);
  });
  Then(P + 'pre-existing changes and untracked files remain intact', function () {
    observePreexistingIntact(this.initCheckout);
  });
  Then(P + 'init stops with exit 1, reason {string}, and mentions {string}', function (reason, token) {
    observeRejected(this.initCheckout, reason, token);
  });
  Then(P + 'the untracked file scratch.txt is removed', function () {
    observeScratchRemoved(this.initCheckout);
  });
  Then(P + 'the tracked file edit remains and nothing was written by init', function () {
    observeTrackedEditRemains(this.initCheckout);
    observeNoKogenDir(this.initCheckout);
    observeHeadUnchanged(this.initCheckout);
  });
  Then(P + 'nothing was written by init and HEAD is unchanged', function () {
    observeNoKogenDir(this.initCheckout);
    observeHeadUnchanged(this.initCheckout);
  });
  Then(P + 'no .kogen files were written by init', function () {
    observeNoKogenDir(this.initCheckout);
  });
  Then(P + 'output does not contain {string}', function (text) {
    observeOutputExcludes(this.initCheckout, text);
  });
  Then(P + 'the file under {string} remains', function (dir) {
    assert.equal(dir, '.kogen/local');
    observeKogenLocalKept(this.initCheckout);
  });
  Then(P + 'stderr lists at most {int} changed paths followed by a remaining count of {int}', function (maxListed, remaining) {
    observeChangedBound(this.initCheckout, maxListed, remaining);
  });
}
