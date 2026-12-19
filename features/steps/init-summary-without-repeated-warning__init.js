const assert = require('node:assert/strict');
const cp = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');

const NEXT_CHECKS_LINE = "Next: add the project's checks to commands.checks in .kogen/project.yaml";

function linesAfterCommit(summary) {
  const lines = summary.split('\n').filter((line) => line.length > 0);
  const commitIdx = lines.findIndex((line) => line.startsWith('Commit: '));
  assert.ok(commitIdx >= 0, `summary has no Commit: line:\n${summary}`);
  return lines.slice(commitIdx + 1);
}

function checkSummaryWithoutWarning(exitCode, summary) {
  assert.equal(exitCode, 0, `expected exit 0, got ${exitCode}\nsummary:\n${summary}`);
  const afterCommit = linesAfterCommit(summary);
  assert.deepEqual(
    afterCommit,
    [NEXT_CHECKS_LINE],
    `expected only ${JSON.stringify(NEXT_CHECKS_LINE)} after Commit:, got ${JSON.stringify(afterCommit)}\nsummary:\n${summary}`
  );
  assert.ok(
    !summary.split('\n').some((line) => line.startsWith('Warning:')),
    `did not expect any line starting with Warning: in summary:\n${summary}`
  );
}

function checkNothingFoundPlainly(exitCode, summary) {
  assert.equal(exitCode, 0, `expected exit 0, got ${exitCode}\nsummary:\n${summary}`);
  const lines = summary.split('\n');
  assert.ok(
    lines.includes('Checks: none found'),
    `expected "Checks: none found" in summary:\n${summary}`
  );
  assert.ok(
    lines.includes(NEXT_CHECKS_LINE),
    `expected ${JSON.stringify(NEXT_CHECKS_LINE)} in summary:\n${summary}`
  );
}

function checkEarlierChangeKept(exitCode, requests, cfgContent, expectedFiles, checkName, checkRun) {
  assert.equal(exitCode, 0, `expected exit 0, got ${exitCode}`);
  assert.ok(Array.isArray(requests) && requests.length >= 2, `expected at least 2 model requests, got ${requests ? requests.length : 0}`);
  const firstBody = JSON.stringify(requests[0]);
  for (const file of expectedFiles) {
    assert.ok(firstBody.includes(file), `first model request did not include tracked file ${file}`);
  }
  assert.equal(typeof cfgContent, 'string', 'configuration content must be a string');
  assert.ok(
    cfgContent.includes(`name: ${checkName}`) && cfgContent.includes(checkRun),
    `expected check ${checkName} (${checkRun}) in .kogen/project.yaml:\n${cfgContent}`
  );
}

if (process.argv[2] === '--control') {
  const mode = process.argv[3];
  const goodNoChecksSummary = [
    'Initialized Kogen in /repo',
    'Setup: none',
    'Fix: none',
    'Checks: none found',
    'Protect: none',
    'Acceptance: Cucumber bridge added in features/steps',
    'Commit: 0359c383 Add Kogen configuration',
    NEXT_CHECKS_LINE,
  ].join('\n') + '\n';
  const goodReqs = [
    {
      tools: [{ name: 'submit_configuration' }, { name: 'read_file' }],
      input: [{ role: 'user', content: '# Tracked files\n\nSources/App.swift\nproject.yml\n' }],
    },
    {
      input: [{ type: 'function_call_output', call_id: 'call_read_1', output: 'name: Demo\n' }],
    },
  ];
  const goodCfg = "version: 1\ncommands:\n  checks:\n    - name: build\n      run: 'xcodebuild build -scheme Demo'\n";

  if (mode === 'good') {
    try {
      checkSummaryWithoutWarning(0, goodNoChecksSummary);
      checkNothingFoundPlainly(0, goodNoChecksSummary);
      checkEarlierChangeKept(0, goodReqs, goodCfg, ['project.yml', 'Sources/App.swift'], 'build', 'xcodebuild build -scheme Demo');
      console.log('accepted');
    } catch (e) {
      console.error(e.message);
      process.exitCode = 1;
    }
  } else {
    const withWarningSummary = goodNoChecksSummary.replace(
      NEXT_CHECKS_LINE,
      'Warning: no checks configured for this repository\n' + NEXT_CHECKS_LINE
    );
    const mutations = [
      () => checkSummaryWithoutWarning(0, withWarningSummary),
      () => checkSummaryWithoutWarning(1, goodNoChecksSummary),
      () => checkNothingFoundPlainly(0, goodNoChecksSummary.replace('Checks: none found\n', '')),
      () => checkNothingFoundPlainly(0, goodNoChecksSummary.replace(NEXT_CHECKS_LINE + '\n', '')),
      () => checkEarlierChangeKept(0, [{ tools: [], input: [{ role: 'user', content: '# Detected\n\n{}' }] }, goodReqs[1]], goodCfg, ['project.yml'], 'build', 'xcodebuild build -scheme Demo'),
      () => checkEarlierChangeKept(0, goodReqs, 'version: 1\ncommands:\n  checks: []\n', ['project.yml'], 'build', 'xcodebuild build -scheme Demo'),
    ];
    let allRejected = true;
    for (const fn of mutations) {
      try {
        fn();
        allRejected = false;
      } catch (_) {
        // expected rejection
      }
    }
    if (allRejected) {
      console.log('rejected');
      process.exitCode = 1;
    } else {
      console.log('accepted');
      process.exitCode = 0;
    }
  }
} else {
  const { Given, When, Then, After, AfterAll } = require('@cucumber/cucumber');
  const repoRoot = process.cwd();
  let binaryDir = null;
  let binaryPath = null;

  function ensureBinary() {
    if (binaryPath) return binaryPath;
    binaryDir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-setup-warn-bin-'));
    const out = path.join(binaryDir, 'kogen-setup');
    const r = cp.spawnSync('go', ['build', '-o', out, './cmd/kogen-setup'], {
      cwd: repoRoot,
      encoding: 'utf8',
      timeout: 120000,
    });
    assert.equal(r.status, 0, `go build ./cmd/kogen-setup failed (status ${r.status}):\n${r.stdout}${r.stderr}`);
    binaryPath = out;
    return binaryPath;
  }

  AfterAll(function () {
    if (binaryDir) fs.rmSync(binaryDir, { recursive: true, force: true });
  });

  After(async function () {
    if (this.warnServers) {
      for (const srv of this.warnServers) {
        await new Promise((resolve) => srv.close(resolve));
      }
      this.warnServers = [];
    }
    if (this.warnDirs) {
      for (const d of this.warnDirs) {
        fs.rmSync(d, { recursive: true, force: true });
      }
      this.warnDirs = [];
    }
  });

  function sseFrame(obj) {
    return `data: ${JSON.stringify(obj)}\n\n`;
  }

  function sseUsage() {
    return {
      usage: {
        input_tokens: 100,
        input_tokens_details: { cached_tokens: 0 },
        output_tokens: 20,
        output_tokens_details: { reasoning_tokens: 5 },
      },
    };
  }

  function sseToolCall(id, callId, name, argsObj) {
    const item = {
      type: 'function_call',
      id,
      call_id: callId,
      name,
      arguments: JSON.stringify(argsObj),
      status: 'completed',
    };
    return (
      sseFrame({ type: 'response.output_item.done', output_index: 0, item }) +
      sseFrame({ type: 'response.completed', response: sseUsage() })
    );
  }

  function makeFixture(world, files, programs) {
    const base = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-init-no-warn-')));
    world.warnDirs = world.warnDirs || [];
    world.warnDirs.push(base);

    const home = path.join(base, 'home');
    const bin = path.join(base, 'bin');
    const repo = path.join(base, 'repo');
    const hooks = path.join(base, 'hooks');
    const cucumber = path.join(base, 'cucumber');
    for (const d of [home, bin, repo, hooks, cucumber, path.join(home, '.kogen', 'credentials')]) {
      fs.mkdirSync(d, { recursive: true });
    }

    const creds = {
      client_id: 'oaiapp_fixture',
      access_token: 'fake-access',
      refresh_token: 'fake-refresh',
      expires_at: Math.floor(Date.now() / 1000) + 3600,
    };
    fs.writeFileSync(path.join(home, '.kogen', 'credentials', 'chatgpt.json'), JSON.stringify(creds), { mode: 0o600 });

    const allPrograms = {
      node: '[ -n "$KOGEN_ACCEPTANCE_REPORT" ] && echo \'{}\' > "$KOGEN_ACCEPTANCE_REPORT"\nexit 0',
      ...programs,
    };
    for (const [name, body] of Object.entries(allPrograms)) {
      fs.writeFileSync(path.join(bin, name), `#!/bin/sh\n${body}\n`, { mode: 0o755 });
    }

    const env = { ...process.env };
    for (const key of Object.keys(env)) {
      if (key.startsWith('GIT_') || key.startsWith('KOGEN_')) delete env[key];
    }
    env.HOME = home;
    env.PATH = `${bin}${path.delimiter}${process.env.PATH || ''}`;
    env.KOGEN_NODE = path.join(bin, 'node');
    env.KOGEN_CUCUMBER = cucumber;
    env.GIT_CONFIG_GLOBAL = '/dev/null';
    env.GIT_CONFIG_NOSYSTEM = '1';
    env.GIT_TERMINAL_PROMPT = '0';

    const git = (...args) => {
      const r = cp.spawnSync('git', args, { cwd: repo, env, encoding: 'utf8' });
      assert.equal(r.status, 0, `git ${args.join(' ')} failed: ${r.stderr}`);
    };
    git('init', '-q');
    git('config', 'user.name', 'Fixture');
    git('config', 'user.email', 'fixture@example.invalid');
    git('config', 'core.hooksPath', hooks);
    git('config', 'commit.gpgsign', 'false');

    for (const [rel, content] of Object.entries(files)) {
      const full = path.join(repo, rel);
      fs.mkdirSync(path.dirname(full), { recursive: true });
      fs.writeFileSync(full, content);
    }
    git('add', '-A');
    git('commit', '-qm', 'initial fixture');

    return { base, repo, env };
  }

  async function runInit(world, fixture, handler) {
    const requests = [];
    const server = http.createServer((req, res) => {
      let raw = '';
      req.on('data', (chunk) => { raw += chunk; });
      req.on('end', () => {
        let doc = {};
        try { doc = JSON.parse(raw); } catch (_) {}
        requests.push(doc);
        const turn = requests.length;
        const reply = handler(turn, doc, requests);
        if (!reply) {
          res.writeHead(400, { 'Content-Type': 'application/json' });
          res.end(JSON.stringify({ error: { message: 'no scripted reply', code: 'invalid_request_error' } }));
          return;
        }
        res.writeHead(200, { 'Content-Type': 'text/event-stream' });
        res.end(reply);
      });
    });
    await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
    world.warnServers = world.warnServers || [];
    world.warnServers.push(server);
    const port = server.address().port;

    const bin = ensureBinary();
    const env = { ...fixture.env, KOGEN_PROVIDER_URL: `http://127.0.0.1:${port}` };

    const proc = await new Promise((resolve, reject) => {
      const child = cp.spawn(bin, [fixture.repo], { cwd: fixture.base, env });
      let stdout = '';
      let stderr = '';
      child.stdout.on('data', (d) => { stdout += d.toString('utf8'); });
      child.stderr.on('data', (d) => { stderr += d.toString('utf8'); });
      child.on('error', reject);
      child.on('close', (code) => resolve({ status: code, stdout, stderr }));
    });

    let parsed = null;
    try { parsed = JSON.parse(proc.stdout); } catch (_) {}
    return {
      exit: proc.status,
      stdout: proc.stdout,
      stderr: proc.stderr,
      json: parsed,
      configContent: parsed && parsed.configuration ? parsed.configuration.content : null,
      requests,
    };
  }

  Given('init-summary-without-repeated-warning: a sample repository with no checks', function () {
    this.fx = makeFixture(this, { 'notes.txt': 'hello\n' }, {});
  });

  Given('init-summary-without-repeated-warning: a sample repository with none of the six formerly known file names', function () {
    this.fx = makeFixture(
      this,
      {
        'project.yml': 'name: Demo\ntargets:\n  Demo:\n    type: application\n',
        'Sources/App.swift': 'struct App {}\n',
      },
      {
        xcodebuild: 'echo "BUILD SUCCEEDED"; exit 0',
      }
    );
  });

  When('init-summary-without-repeated-warning: init runs with a scripted session that proposes no commands', { timeout: 120000 }, async function () {
    this.res = await runInit(this, this.fx, (turn) => {
      if (turn === 1) {
        return sseToolCall('fc_submit_1', 'call_submit_1', 'submit_configuration', {
          setup: [],
          fix: [],
          checks: [],
          protect: [],
        });
      }
      return null;
    });
  });

  When('init-summary-without-repeated-warning: init runs with a scripted session that reads project.yml and proposes a passing check', { timeout: 120000 }, async function () {
    this.res = await runInit(this, this.fx, (turn, doc) => {
      if (turn === 1) {
        return sseToolCall('fc_read_1', 'call_read_1', 'read_file', { path: 'project.yml' });
      }
      if (turn === 2) {
        const inputs = Array.isArray(doc.input) ? doc.input : [];
        const readOut = inputs.find((i) => i && i.type === 'function_call_output' && i.call_id === 'call_read_1');
        if (readOut && typeof readOut.output === 'string' && readOut.output.includes('name: Demo')) {
          return sseToolCall('fc_submit_1', 'call_submit_1', 'submit_configuration', {
            setup: [],
            fix: [],
            checks: [{ name: 'build', run: 'xcodebuild build -scheme Demo' }],
            protect: [],
          });
        }
        return sseToolCall('fc_submit_1', 'call_submit_1', 'submit_configuration', {
          setup: [],
          fix: [],
          checks: [],
          protect: [],
        });
      }
      return null;
    });
  });

  Then('init-summary-without-repeated-warning: init exits 0 with only the Next line after Commit and no Warning line', function () {
    checkSummaryWithoutWarning(this.res.exit, this.res.stderr);
  });

  Then('init-summary-without-repeated-warning: the output contains Checks: none found and the Next line for checks', function () {
    checkNothingFoundPlainly(this.res.exit, this.res.stderr);
  });

  Then('init-summary-without-repeated-warning: the scripted session received the tracked file list and the passing check is written to project config', function () {
    checkEarlierChangeKept(
      this.res.exit,
      this.res.requests,
      this.res.configContent,
      ['project.yml', 'Sources/App.swift'],
      'build',
      'xcodebuild build -scheme Demo'
    );
  });
}
