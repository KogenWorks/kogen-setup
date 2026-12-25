const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');
const crypto = require('node:crypto');
const assert = require('node:assert/strict');
const {Then} = require('@cucumber/cucumber');

const OLD_PROJECT_YAML_SHA256 = '5f4240670f46fa1b97fe56053f83183748783decaaf648ddb58562e34e5af0ba';
const BASELINE_SHA256 = {
  'go.mod': '3515525f6abbc8721398b5cb2d90db3eb8d1bd88298b580975ce66d8f43df47b',
  'go.sum': '4b9be9720668555b1b165795b0df0abb10db372e7b9125c03428d88dfcc19f7f',
  'Makefile': '52414b86657369cb4f3a4c0f36f2f0fb7fcbc6d7e8045df81399fc73c4c3bac9',
};

const FEATURE_FILES = [
  'spec/features/init-workflow.feature',
  'spec/features/discovery-and-verification.feature',
  'spec/features/generate.feature',
];

const INVALID_FEATURE_CASES = [
  {
    name: 'unexpected line before Feature:',
    body: [
      'stray line before feature',
      'Feature: Invalid header',
      '  Scenario: Stray header',
      '    Then Init exits with code 0',
      '',
    ].join('\n'),
  },
  {
    name: 'unexpected line before a scenario first step',
    body: [
      'Feature: Invalid scenario preamble',
      '  Scenario: Stray line before step',
      '    stray line before first step',
      '    Then Init exits with code 0',
      '',
    ].join('\n'),
  },
  {
    name: 'missing Then',
    body: [
      'Feature: Missing Then',
      '  Scenario: No Then step',
      '    Given an empty Git repository with identity',
      '    When setup Init runs',
      '',
    ].join('\n'),
  },
  {
    name: 'unbound step',
    body: [
      'Feature: Unbound step',
      '  Scenario: Unknown sentence',
      '    Then this step sentence is not bound anywhere',
      '',
    ].join('\n'),
  },
  {
    name: 'broken assertion',
    body: [
      'Feature: Broken assertion',
      '  Scenario: Wrong exit code',
      '    Given an empty Git repository with identity',
      '    When setup Init runs',
      '    Then Init exits with code 99',
      '',
    ].join('\n'),
  },
];

function sha256File(filePath) {
  return crypto.createHash('sha256').update(fs.readFileSync(filePath)).digest('hex');
}

function stripGoStringLiterals(src) {
  let out = '';
  for (let i = 0; i < src.length; i++) {
    const ch = src[i];
    if (ch === '`') {
      i++;
      while (i < src.length && src[i] !== '`') i++;
      out += '""';
    } else if (ch === '"') {
      i++;
      while (i < src.length && src[i] !== '"') {
        if (src[i] === '\\') i++;
        i++;
      }
      out += '""';
    } else if (ch === '\'') {
      i++;
      while (i < src.length && src[i] !== '\'') {
        if (src[i] === '\\') i++;
        i++;
      }
      out += '\'x\'';
    } else {
      out += ch;
    }
  }
  return out;
}

Then(
  'living-spec-checked-by-every-build: the living spec script {string} is executable, runs offline, and passes all 21 scenarios across the three feature files',
  {timeout: 90000},
  function (scriptPath) {
    assert.ok(fs.existsSync(scriptPath), `missing ${scriptPath}`);
    const stat = fs.statSync(scriptPath);
    assert.ok(stat.isFile(), `${scriptPath} is not a regular file`);
    assert.ok((stat.mode & 0o111) !== 0, `${scriptPath} is not executable`);
    const scriptBody = fs.readFileSync(scriptPath, 'utf8');
    assert.ok(scriptBody.includes('GOFLAGS=-trimpath go test ./spec'), `${scriptPath} must run GOFLAGS=-trimpath go test ./spec`);

    let totalScenarios = 0;
    for (const file of FEATURE_FILES) {
      assert.ok(fs.existsSync(file), `missing ${file}`);
      const text = fs.readFileSync(file, 'utf8');
      const count = (text.match(/^\s*Scenario:/gm) || []).length;
      assert.equal(count, 7, `${file} scenario count: got ${count}, want 7`);
      totalScenarios += count;
    }
    assert.equal(totalScenarios, 21, `total scenarios: got ${totalScenarios}, want 21`);

    const run = cp.spawnSync('sh', [scriptPath], {
      cwd: process.cwd(),
      encoding: 'utf8',
      timeout: 80000,
    });
    const combined = `${run.stdout || ''}\n${run.stderr || ''}`;
    assert.equal(run.status, 0, `sh ${scriptPath} exited ${run.status}\n${combined}`);
    assert.ok(!/\[no test files\]|NO TESTS RAN|no tests to run/i.test(combined), `go test ran zero tests:\n${combined}`);
  },
);

Then(
  'living-spec-checked-by-every-build: {string} reuses the warm Go test cache from go-test and finishes in under {int} seconds',
  {timeout: 90000},
  function (scriptPath, maxSeconds) {
    const sharedEnv = {...process.env, GOFLAGS: '-trimpath'};
    const warm = cp.spawnSync('go', ['test', './spec'], {
      cwd: process.cwd(),
      env: sharedEnv,
      encoding: 'utf8',
      timeout: 80000,
    });
    assert.equal(warm.status, 0, `go test ./spec exited ${warm.status}\n${warm.stdout || ''}\n${warm.stderr || ''}`);

    const start = Date.now();
    const run = cp.spawnSync('sh', [scriptPath], {
      cwd: process.cwd(),
      env: process.env,
      encoding: 'utf8',
      timeout: 30000,
    });
    const elapsedMs = Date.now() - start;
    const combined = `${run.stdout || ''}\n${run.stderr || ''}`;
    assert.equal(run.status, 0, `warm sh ${scriptPath} exited ${run.status}\n${combined}`);
    assert.ok(combined.includes('(cached)'), `expected cached go test run in output:\n${combined}`);
    assert.ok(elapsedMs < maxSeconds * 1000, `warm sh ${scriptPath} took ${elapsedMs}ms, want < ${maxSeconds * 1000}ms`);
  },
);

Then(
  'living-spec-checked-by-every-build: {string} fails on unexpected lines before Feature or a scenario step, missing Then, unbound steps, and broken assertions',
  {timeout: 90000},
  function (specTestPath) {
    assert.ok(fs.existsSync(specTestPath), `missing ${specTestPath}`);
    const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'living-spec-parse-'));
    try {
      for (const entry of ['go.mod', 'go.sum', 'cmd', 'generate', 'setup', 'spec']) {
        fs.cpSync(path.join(process.cwd(), entry), path.join(tmp, entry), {recursive: true});
      }
      const featuresDir = path.join(tmp, 'spec', 'features');
      for (const name of fs.readdirSync(featuresDir)) {
        fs.rmSync(path.join(featuresDir, name), {force: true});
      }
      const badFile = path.join(featuresDir, 'bad.feature');
      for (const tc of INVALID_FEATURE_CASES) {
        fs.writeFileSync(badFile, tc.body, 'utf8');
        const run = cp.spawnSync('go', ['test', '-count=1', './spec'], {
          cwd: tmp,
          env: {...process.env, GOFLAGS: '-trimpath'},
          encoding: 'utf8',
          timeout: 30000,
        });
        const combined = `${run.stdout || ''}\n${run.stderr || ''}`;
        assert.notEqual(run.status, 0, `expected go test ./spec to fail for ${tc.name}, got exit 0:\n${combined}`);
        assert.ok(!combined.includes('[build failed]') && !combined.includes('[setup failed]'), `unexpected build/setup failure for ${tc.name}:\n${combined}`);
      }
    } finally {
      fs.rmSync(tmp, {recursive: true, force: true});
    }
  },
);

Then(
  'living-spec-checked-by-every-build: {string} explains why no separate Quint model runs and the three prose files cover init recovery, discovery, and generate',
  function (readmePath) {
    assert.ok(fs.existsSync(readmePath), `missing ${readmePath}`);
    const readme = fs.readFileSync(readmePath, 'utf8');
    assert.ok(readme.includes('Quint'), `${readmePath} must mention Quint`);
    assert.ok(readme.includes('sh spec/check.sh'), `${readmePath} must mention sh spec/check.sh`);

    const initProse = fs.readFileSync('spec/prose/init-workflow.md', 'utf8');
    for (const token of ['.kogen/local/init-recovery.json', '.kogen/project.yaml', '.kogen/models.yaml', '.gitignore', 'features/steps/README.md']) {
      assert.ok(initProse.includes(token), `spec/prose/init-workflow.md missing ${token}`);
    }

    const discoveryProse = fs.readFileSync('spec/prose/discovery-and-verification.md', 'utf8');
    assert.ok(discoveryProse.includes('spec/check.sh'), 'spec/prose/discovery-and-verification.md missing spec/check.sh');

    const generateProse = fs.readFileSync('spec/prose/generate.md', 'utf8');
    assert.ok(generateProse.includes('spec/'), 'spec/prose/generate.md missing spec/');
  },
);

Then(
  'living-spec-checked-by-every-build: {string} has no comments or TODOs and {string}, {string}, and {string} are unchanged',
  function (specTestPath, goModPath, goSumPath, makefilePath) {
    assert.ok(fs.existsSync(specTestPath), `missing ${specTestPath}`);
    const src = fs.readFileSync(specTestPath, 'utf8');
    assert.ok(src.includes('/setup"') && src.includes('/generate"'), `${specTestPath} must import setup and generate`);
    assert.ok(src.includes('cmd/kogen-setup'), `${specTestPath} must read cmd/kogen-setup for cache invalidation`);
    const stripped = stripGoStringLiterals(src);
    assert.ok(!stripped.includes('//') && !stripped.includes('/*'), `${specTestPath} must contain no comments`);
    assert.ok(!/\bTODO\b/.test(src), `${specTestPath} must contain no TODOs`);

    for (const p of [goModPath, goSumPath, makefilePath]) {
      assert.equal(sha256File(p), BASELINE_SHA256[p], `${p} must remain unchanged`);
    }
  },
);

Then(
  'living-spec-checked-by-every-build: {string} registers the {string} check running {string} after {string} with SHA-256 {string}',
  function (projectYamlPath, checkName, checkRun, afterName, expectedSha) {
    const text = fs.readFileSync(projectYamlPath, 'utf8');
    const block = `    - name: ${afterName}\n      run: 'GOFLAGS=-trimpath go test ./...'\n    - name: ${checkName}\n      run: '${checkRun}'\n`;
    assert.ok(text.includes(block), `${projectYamlPath} missing ${checkName} check block directly after ${afterName}`);
    assert.equal(sha256File(projectYamlPath), expectedSha, `sha256 of ${projectYamlPath}`);
  },
);

Then(
  'living-spec-checked-by-every-build: {string} records SHA-256 {string}',
  function (stepPath, expectedSha) {
    const text = fs.readFileSync(stepPath, 'utf8');
    assert.ok(text.includes(expectedSha), `${stepPath} does not record ${expectedSha}`);
    assert.ok(!text.includes(OLD_PROJECT_YAML_SHA256), `${stepPath} still contains old hash ${OLD_PROJECT_YAML_SHA256}`);
  },
);
