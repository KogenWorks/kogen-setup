const assert = require('node:assert/strict');
const cp = require('node:child_process');
const fs = require('node:fs');
const http = require('node:http');
const os = require('node:os');
const path = require('node:path');

function checkChecksConfigured(cfgContent, expectedChecks, forbiddenChecks) {
  assert.equal(typeof cfgContent, 'string', 'configuration content must be a string');
  for (const c of expectedChecks) {
    assert.ok(
      cfgContent.includes(`name: ${c.name}`) && cfgContent.includes(c.run),
      `expected check ${c.name} (${c.run}) in .kogen/project.yaml:\n${cfgContent}`
    );
  }
  for (const name of forbiddenChecks) {
    assert.ok(
      !new RegExp(`^\\s*-\\s*name:\\s*${name}\\b`, 'm').test(cfgContent),
      `did not expect check ${name} in .kogen/project.yaml:\n${cfgContent}`
    );
  }
}

function checkAgentVisibility(requests, expectedFiles, requestedPath, expectedContent) {
  assert.ok(Array.isArray(requests) && requests.length >= 2, `expected at least 2 model requests (read_file then submit_configuration), got ${requests ? requests.length : 0}`);
  const firstBody = JSON.stringify(requests[0]);
  for (const file of expectedFiles) {
    assert.ok(firstBody.includes(file), `first model request did not include tracked file ${file}`);
  }
  const tools = Array.isArray(requests[0].tools) ? requests[0].tools : [];
  assert.ok(tools.some((t) => t && t.name === 'read_file'), `first model request did not declare read_file tool: ${JSON.stringify(tools.map((t) => t && t.name))}`);
  const secondInput = Array.isArray(requests[1].input) ? requests[1].input : [];
  const toolOut = secondInput.find((item) => item && item.type === 'function_call_output' && item.call_id === 'call_read_1');
  assert.ok(toolOut && typeof toolOut.output === 'string', `second model request had no function_call_output for read_file (${requestedPath})`);
  assert.ok(toolOut.output.includes(expectedContent), `read_file output for ${requestedPath} did not include expected content:\n${toolOut.output}`);
}

function checkLeftOutFailure(summary, name, run, status) {
  const leftOut = summary.split('\n').find((line) => line.startsWith('Left out: '));
  assert.ok(leftOut, `summary has no "Left out:" line:\n${summary}`);
  const expected = `${name} (${run}) failed with status ${status}`;
  assert.ok(leftOut.includes(expected), `Left out line did not include ${JSON.stringify(expected)}:\n${leftOut}`);
}

function checkNoChecksPlainlyReported(exitCode, summary, expectedChecksLine) {
  assert.equal(exitCode, 0, `expected exit 0, got ${exitCode}\nsummary:\n${summary}`);
  const lines = summary.split('\n');
  assert.ok(
    lines.includes(expectedChecksLine),
    `expected ${JSON.stringify(expectedChecksLine)} in summary:\n${summary}`
  );
  assert.ok(
    lines.includes("Next: add the project's checks to commands.checks in .kogen/project.yaml"),
    `expected Next line for commands.checks in summary:\n${summary}`
  );
  assert.ok(
    !lines.some((line) => line.startsWith('Warning:')),
    `did not expect a Warning: line in summary:\n${summary}`
  );
}

if (process.argv[2] === '--control') {
  const mode = process.argv[3];
  const goodCfg = 'version: 1\ncommands:\n  checks:\n    - name: build\n      run: \'xcodebuild build -scheme Demo\'\n';
  const goodReqs = [
    {
      tools: [{ name: 'submit_configuration' }, { name: 'read_file' }],
      input: [{ role: 'user', content: '# Tracked files\n\nSources/App.swift\nTests/AppTests.swift\nproject.yml\n' }],
    },
    {
      input: [{ type: 'function_call_output', call_id: 'call_read_1', output: 'name: Demo\ntargets:\n  Demo:\n' }],
    },
  ];
  const goodSummary = "Initialized Kogen in /repo\nChecks: none found\nLeft out: test (xcodebuild test -scheme Demo) failed with status 65\nNext: add the project's checks to commands.checks in .kogen/project.yaml\n";

  if (mode === 'good') {
    try {
      checkChecksConfigured(goodCfg, [{ name: 'build', run: 'xcodebuild build -scheme Demo' }], ['test']);
      checkAgentVisibility(goodReqs, ['project.yml', 'Sources/App.swift', 'Tests/AppTests.swift'], 'project.yml', 'name: Demo');
      checkLeftOutFailure(goodSummary, 'test', 'xcodebuild test -scheme Demo', 65);
      checkNoChecksPlainlyReported(0, goodSummary, 'Checks: none found');
      checkNoChecksPlainlyReported(0, "Initialized Kogen in /repo\nChecks: none passed\nNext: add the project's checks to commands.checks in .kogen/project.yaml\n", 'Checks: none passed');
      console.log('accepted');
    } catch (e) {
      console.error(e.message);
      process.exitCode = 1;
    }
  } else {
    const mutations = [
      () => checkChecksConfigured(goodCfg, [{ name: 'test', run: 'xcodebuild test -scheme Demo' }], []),
      () => checkChecksConfigured(goodCfg, [], ['build']),
      () => checkAgentVisibility([goodReqs[0]], ['project.yml'], 'project.yml', 'name: Demo'),
      () => checkAgentVisibility([{ ...goodReqs[0], tools: [{ name: 'submit_configuration' }] }, goodReqs[1]], ['project.yml'], 'project.yml', 'name: Demo'),
      () => checkLeftOutFailure('Initialized Kogen in /repo\nChecks: build\n', 'test', 'xcodebuild test -scheme Demo', 65),
      () => checkNoChecksPlainlyReported(0, "Initialized Kogen in /repo\nChecks: none found\nWarning: no checks configured for this repository\nNext: add the project's checks to commands.checks in .kogen/project.yaml\n", 'Checks: none found'),
      () => checkNoChecksPlainlyReported(0, 'Initialized Kogen in /repo\nChecks: none found\n', 'Checks: none found'),
      () => checkNoChecksPlainlyReported(0, "Initialized Kogen in /repo\nNext: add the project's checks to commands.checks in .kogen/project.yaml\n", 'Checks: none found'),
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
    binaryDir = fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-setup-bin-'));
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
    if (this.initServers) {
      for (const srv of this.initServers) {
        await new Promise((resolve) => srv.close(resolve));
      }
      this.initServers = [];
    }
    if (this.initDirs) {
      for (const d of this.initDirs) {
        fs.rmSync(d, { recursive: true, force: true });
      }
      this.initDirs = [];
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
    const base = fs.realpathSync(fs.mkdtempSync(path.join(os.tmpdir(), 'kogen-init-any-stack-')));
    world.initDirs = world.initDirs || [];
    world.initDirs.push(base);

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
    world.initServers = world.initServers || [];
    world.initServers.push(server);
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

  const PROJECT_YML = 'name: Demo\ntargets:\n  Demo:\n    type: application\n    platform: iOS\n    sources: [Sources]\n  DemoTests:\n    type: bundle.unit-test\n    platform: iOS\n    sources: [Tests]\n';

  Given('init-finds-checks-for-any-stack: a repository whose only manifest is project.yml with stand-in build and test tools', function () {
    this.fx = makeFixture(
      this,
      {
        'project.yml': PROJECT_YML,
        'Sources/App.swift': 'struct App {}\n',
        'Tests/AppTests.swift': 'struct AppTests {}\n',
      },
      {
        xcodebuild: 'case "$1" in\n  build) echo "BUILD SUCCEEDED"; exit 0;;\n  test) echo "Executed 2 tests, with 0 failures"; exit 0;;\nesac\nexit 1',
      }
    );
  });

  Given('init-finds-checks-for-any-stack: a repository whose only manifest is project.yml where the stand-in test tool fails', function () {
    this.fx = makeFixture(
      this,
      {
        'project.yml': PROJECT_YML,
        'Sources/App.swift': 'struct App {}\n',
        'Tests/AppTests.swift': 'struct AppTests {}\n',
      },
      {
        xcodebuild: 'case "$1" in\n  build) echo "BUILD SUCCEEDED"; exit 0;;\n  test) echo "TEST FAILED" >&2; exit 65;;\nesac\nexit 1',
      }
    );
  });

  Given('init-finds-checks-for-any-stack: a package.json repository with stand-in npm', function () {
    this.pkgFx = makeFixture(
      this,
      {
        'package.json': '{"scripts":{"test":"node --test","lint":"eslint ."}}',
        'package-lock.json': '{}\n',
      },
      {
        npm: 'case "$*" in\n  "ci --no-audit --no-fund") exit 0;;\n  "run test") echo "1 passing"; exit 0;;\n  "run lint") exit 2;;\nesac\nexit 3',
      }
    );
  });

  Given('init-finds-checks-for-any-stack: a mix.exs repository with stand-in mix', function () {
    this.mixFx = makeFixture(
      this,
      {
        'mix.exs': 'defmodule Demo.MixProject do\n  def project, do: [app: :demo, deps: []]\nend\n',
        '.formatter.exs': '[inputs: ["lib/*.ex"]]\n',
        'lib/demo.ex': 'defmodule Demo do\nend\n',
      },
      {
        mix: 'case "$*" in\n  "deps.get") exit 0;;\n  "format") exit 0;;\n  "format --check-formatted") exit 0;;\n  "compile --warnings-as-errors") exit 0;;\n  "test") echo "1 test, 0 failures"; exit 0;;\nesac\nexit 3',
      }
    );
  });

  When('init-finds-checks-for-any-stack: init runs with a stand-in agent that reads project.yml and proposes build and test checks', { timeout: 120000 }, async function () {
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
            checks: [
              { name: 'build', run: 'xcodebuild build -scheme Demo' },
              { name: 'test', run: 'xcodebuild test -scheme Demo' },
            ],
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

  When('init-finds-checks-for-any-stack: init runs with no proposed checks and with only a failing check', { timeout: 120000 }, async function () {
    this.noneProposedRes = await runInit(this, this.fx, (turn) => {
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

    const failingFx = makeFixture(
      this,
      {
        'project.yml': PROJECT_YML,
        'Sources/App.swift': 'struct App {}\n',
      },
      {
        xcodebuild: 'echo "BUILD FAILED" >&2; exit 1',
      }
    );
    this.nonePassedRes = await runInit(this, failingFx, (turn) => {
      if (turn === 1) {
        return sseToolCall('fc_submit_1', 'call_submit_1', 'submit_configuration', {
          setup: [],
          fix: [],
          checks: [{ name: 'build', run: 'xcodebuild build -scheme Demo' }],
          protect: [],
        });
      }
      return null;
    });
  });

  When('init-finds-checks-for-any-stack: init runs on both known-stack repositories with an empty stand-in proposal', { timeout: 120000 }, async function () {
    const emptyProposal = (turn) => {
      if (turn === 1) {
        return sseToolCall('fc_submit_1', 'call_submit_1', 'submit_configuration', {
          setup: [],
          fix: [],
          checks: [],
          protect: [],
        });
      }
      return null;
    };
    this.pkgRes = await runInit(this, this.pkgFx, emptyProposal);
    this.mixRes = await runInit(this, this.mixFx, emptyProposal);
  });

  Then('init-finds-checks-for-any-stack: init exits 0 and writes the build and test checks', function () {
    assert.equal(this.res.exit, 0, `expected exit 0, got ${this.res.exit}\nstderr:\n${this.res.stderr}`);
    checkChecksConfigured(
      this.res.configContent,
      [
        { name: 'build', run: 'xcodebuild build -scheme Demo' },
        { name: 'test', run: 'xcodebuild test -scheme Demo' },
      ],
      []
    );
  });

  Then('init-finds-checks-for-any-stack: the agent session received the tracked file names and the contents of project.yml', function () {
    checkAgentVisibility(
      this.res.requests,
      ['project.yml', 'Sources/App.swift', 'Tests/AppTests.swift'],
      'project.yml',
      'name: Demo'
    );
  });

  Then('init-finds-checks-for-any-stack: only the passing check is written and the summary names the failed check', function () {
    assert.equal(this.res.exit, 0, `expected exit 0, got ${this.res.exit}\nstderr:\n${this.res.stderr}`);
    checkChecksConfigured(
      this.res.configContent,
      [{ name: 'build', run: 'xcodebuild build -scheme Demo' }],
      ['test']
    );
    checkLeftOutFailure(this.res.stderr, 'test', 'xcodebuild test -scheme Demo', 65);
  });

  Then('init-finds-checks-for-any-stack: both runs plainly report no checks in the summary with the Next line and no Warning line', function () {
    checkNoChecksPlainlyReported(this.noneProposedRes.exit, this.noneProposedRes.stderr, 'Checks: none found');
    checkNoChecksPlainlyReported(this.nonePassedRes.exit, this.nonePassedRes.stderr, 'Checks: none passed');
  });

  Then('init-finds-checks-for-any-stack: both known-stack repositories receive their unchanged configurations', function () {
    assert.equal(this.pkgRes.exit, 0, `package.json init failed:\n${this.pkgRes.stderr}`);
    assert.equal(this.pkgRes.requests.length, 1, 'package.json init should complete in 1 request');
    assert.ok(this.pkgRes.configContent.includes('npm ci --no-audit --no-fund'), this.pkgRes.configContent);
    const npmTestCmd = ['npm', 'run', 'test'].join(' ');
    checkChecksConfigured(this.pkgRes.configContent, [{ name: 'test', run: npmTestCmd }], ['lint']);

    assert.equal(this.mixRes.exit, 0, `mix.exs init failed:\n${this.mixRes.stderr}`);
    assert.equal(this.mixRes.requests.length, 1, 'mix.exs init should complete in 1 request');
    assert.ok(this.mixRes.configContent.includes('mix deps.get'), this.mixRes.configContent);
    assert.ok(this.mixRes.configContent.includes('mix format'), this.mixRes.configContent);
    assert.ok(this.mixRes.configContent.includes('.formatter.exs'), this.mixRes.configContent);
    const mixTestCmd = ['mix', 'test'].join(' ');
    checkChecksConfigured(
      this.mixRes.configContent,
      [
        { name: 'format', run: 'mix format --check-formatted' },
        { name: 'compile', run: 'mix compile --warnings-as-errors' },
        { name: 'test', run: mixTestCmd },
      ],
      []
    );
  });
}
