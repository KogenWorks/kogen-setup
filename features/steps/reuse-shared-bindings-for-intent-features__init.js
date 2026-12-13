const fs = require('node:fs'), os = require('node:os'), path = require('node:path'), cp = require('node:child_process'), assert = require('node:assert/strict');
const P = 'reuse-shared-bindings-for-intent-features: ';
const TEST = 'TestSharedBindingsForIntentFeaturesDriver';
const COMMAND = `go test ./setup -run ^${TEST}$ -count=1`;
function acceptanceLine(out) {
  const lines = out.split('\n').filter(x => x.startsWith('Acceptance: '));
  assert.equal(lines.length, 1, `exactly one Acceptance line on stdout: ${out}`);
  return lines[0];
}
function acceptanceBlock(config) {
  const lines = config.split('\n');
  const start = lines.findIndex(x => x === '  acceptance:');
  if (start < 0) return null;
  let end = start + 1;
  while (end < lines.length && lines[end].startsWith('    ')) end++;
  return lines.slice(start, end).join('\n');
}
function observe(actual, expected) {
  assert.equal(actual.exit, expected.exit, `Init exit code; stderr: ${actual.stderr}`);
  if (expected.acceptanceIs !== undefined) assert.equal(acceptanceLine(actual.out), expected.acceptanceIs, 'Acceptance line');
  const block = acceptanceBlock(actual.config);
  for (const part of expected.acceptanceBlockContains || []) assert.ok(block !== null && block.includes(part), `project.yaml acceptance block ${JSON.stringify(block)} lacks ${JSON.stringify(part)}`);
  assert.deepStrictEqual(actual.files, expected.files || {}, 'file contents after Init (null = absent)');
  for (const f of expected.commitIncludes || []) assert.ok(actual.commit.includes(f), `commit lacks ${f}: ${actual.commit}`);
  for (const f of expected.commitExcludes || []) assert.ok(!actual.commit.includes(f), `commit touches ${f}: ${actual.commit}`);
}
function observePair(a, b) {
  assert.equal(a.exit, 0, `first Init exit code; stderr: ${a.stderr}`);
  assert.equal(b.exit, 0, `second Init exit code; stderr: ${b.stderr}`);
  assert.equal(acceptanceLine(a.out), acceptanceLine(b.out), 'Acceptance lines of the paired runs');
  const block = acceptanceBlock(a.config);
  assert.ok(block !== null, `first project.yaml has no acceptance block: ${a.config}`);
  assert.equal(acceptanceBlock(b.config), block, 'project.yaml acceptance blocks of the paired runs');
}
const driver = `package setup
import (
 "encoding/json"
 "os"
 "path/filepath"
 "testing"
)
func ${TEST}(t *testing.T) {
 var input struct { Files map[string]string; Untracked map[string]string; Read []string }
 if err := json.Unmarshal([]byte(os.Getenv("SHARED_BINDINGS_INPUT")), &input); err != nil { t.Fatal(err) }
 f := initNewFx(t, true, initNothing())
 for p, c := range input.Files { f.write(p, c) }
 f.commitAll("fixture")
 for p, c := range input.Untracked { f.write(p, c) }
 exit, out, stderr, err := f.run("")
 if err != nil { stderr += err.Error() }
 files := map[string]any{}
 for _, p := range input.Read {
  b, rerr := os.ReadFile(filepath.Join(f.repo, p))
  if rerr != nil { files[p] = nil } else { files[p] = string(b) }
 }
 config := ""
 if b, rerr := os.ReadFile(filepath.Join(f.repo, ".kogen/project.yaml")); rerr == nil { config = string(b) }
 commit := f.commitFiles()
 if commit == nil { commit = []string{} }
 data, err := json.Marshal(map[string]any{"exit": exit, "out": out, "stderr": stderr, "files": files, "config": config, "commit": commit})
 if err != nil { t.Fatal(err) }
 if err := os.WriteFile(os.Getenv("SHARED_BINDINGS_RESULT"), data, 0o600); err != nil { t.Fatal(err) }
}
`;
if (require.main === module) {
  const yaml = "version: 1\ncommands:\n  setup: []\n  fix: []\n  checks: []\n  acceptance:\n    run: 'NODE_PATH=x'\n    steps_dir: 'features/steps'\nprotect: []\n";
  const expected = {exit: 0, acceptanceIs: 'Acceptance: existing bindings, steps in features/steps', acceptanceBlockContains: ["steps_dir: 'features/steps'"], files: {'features/steps/README.md': 'mine\n'}, commitIncludes: ['.kogen/project.yaml'], commitExcludes: ['features/steps/README.md']};
  const good = {exit: 0, stderr: '', out: 'Initialized Kogen in /r\nAcceptance: existing bindings, steps in features/steps\n', config: yaml, files: {'features/steps/README.md': 'mine\n'}, commit: ['.gitignore', '.kogen/models.yaml', '.kogen/project.yaml']};
  const strip = r => { r.config = r.config.replace(/  acceptance:[\s\S]*?(?=protect:)/, ''); };
  const pairBad = [r => r.out = r.out.replace('existing bindings, steps in features/steps', 'not configured: features/steps/README.md already exists, so the Cucumber bridge was left out'), r => r.exit = 1, r => strip(r), r => r.config = r.config.replace("steps_dir: 'features/steps'", "steps_dir: 'other'")];
  if (process.argv[2] === 'good') {
    observe(good, expected);
    observePair(good, JSON.parse(JSON.stringify(good)));
    console.log('accepted');
  } else {
    const bads = [];
    for (const mutate of [r => r.exit = 1, r => r.out = 'Acceptance: Cucumber bridge added in features/steps\n', r => r.out = r.out.replace('existing bindings, steps in features/steps', 'not configured: features/steps/README.md already exists, so the Cucumber bridge was left out'), r => strip(r), r => r.config = r.config.replace("steps_dir: 'features/steps'", "steps_dir: 'other'"), r => r.files['features/steps/README.md'] = 'Cucumber step definitions\n', r => r.files['features/steps/README.md'] = null, r => r.commit.push('features/steps/README.md'), r => r.commit = []]) {
      const bad = JSON.parse(JSON.stringify(good)); mutate(bad); bads.push(() => observe(bad, expected));
    }
    for (const mutate of pairBad) {
      const bad = JSON.parse(JSON.stringify(good)); mutate(bad); bads.push(() => observePair(good, bad));
    }
    for (const bad of bads) {
      let rejected = false; try { bad(); } catch (_) { rejected = true; }
      if (!rejected) throw new Error('observer accepted bad control');
    }
    console.log('rejected'); process.exitCode = 1;
  }
} else {
  const {When, Then} = require('@cucumber/cucumber');
  When(P + 'Init runs as {string} on a committed fixture:', {timeout: -1}, function (name, text) {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'shared-bindings-'));
    try {
      for (const file of ['go.mod', 'go.sum', 'setup']) fs.cpSync(path.join(process.cwd(), file), path.join(dir, file), {recursive: true});
      fs.writeFileSync(path.join(dir, 'setup/shared_bindings_driver_test.go'), driver);
      const result = path.join(dir, 'result.json');
      const run = cp.spawnSync('go', ['test', './setup', '-run', `^${TEST}$`, '-count=1'], {cwd: dir, env: {...process.env, SHARED_BINDINGS_INPUT: text, SHARED_BINDINGS_RESULT: result}, encoding: 'utf8'});
      assert.equal(run.status, 0, `${TEST}: ${COMMAND} outcome ${run.status}: ${run.stdout}\n${run.stderr}`);
      assert.ok(fs.existsSync(result), `${TEST} absent/skipped/ran zero times: ${COMMAND} wrote no result: ${run.stdout}`);
      this.sharedBindings = this.sharedBindings || {};
      this.sharedBindings[name] = JSON.parse(fs.readFileSync(result, 'utf8'));
    } finally { fs.rmSync(dir, {recursive: true, force: true}); }
  });
  Then(P + 'the run {string} is:', {timeout: -1}, function (name, text) {
    assert.ok(this.sharedBindings && this.sharedBindings[name], `no run named ${name}`);
    observe(this.sharedBindings[name], JSON.parse(text));
  });
  Then(P + 'the runs {string} and {string} record the same acceptance', {timeout: -1}, function (first, second) {
    assert.ok(this.sharedBindings && this.sharedBindings[first] && this.sharedBindings[second], `missing run ${first} or ${second}`);
    observePair(this.sharedBindings[first], this.sharedBindings[second]);
  });
}
