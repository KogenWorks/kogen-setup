const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const cp = require('node:child_process');
const {When, Then, setDefaultTimeout} = require('@cucumber/cucumber');

setDefaultTimeout(250000);

const P = 'validate-expansions-before-shell-assignment: ';
const PROBLEM = /^(?:check t \(.*\)|setup command .*|fix command .*) references variable ([A-Za-z_][A-Za-z0-9_]*), which is not set in the init environment; use a literal value or a project path instead$/s;

let driverBin = null;
function driver(input) {
  if (driverBin === null) {
    const outDir = fs.mkdtempSync(path.join(os.tmpdir(), 'validate-expansions-driver-'));
    process.on('exit', () => fs.rmSync(outDir, {recursive: true, force: true}));
    const bin = path.join(outDir, 'driver');
    const b = cp.spawnSync('go', ['build', '-o', bin,
      'features/steps/validate-expansions-before-shell-assignment__driver/main.go'],
    {encoding: 'utf8', timeout: 200000});
    assert.equal(b.status, 0, `go build of the Validate driver failed (status ${b.status}): ${b.error || ''}\n${b.stdout}\n${b.stderr}`);
    driverBin = bin;
  }
  const r = cp.spawnSync(driverBin, [], {input: JSON.stringify(input), encoding: 'utf8', timeout: 100000});
  assert.equal(r.status, 0, `driver ${JSON.stringify(input)} failed (status ${r.status}): ${r.error || ''}\n${r.stdout}\n${r.stderr}`);
  return JSON.parse(r.stdout).problems;
}

function validate(world, text, env) {
  const input = JSON.parse(text);
  world.validated = {role: input.role, command: input.command};
  world.problems = driver({role: input.role, command: input.command, env});
}

When(P + 'Validate this proposal with the init environment SET_ONE=1', function (text) {
  validate(this, text, ['SET_ONE=1']);
});

When(P + 'Validate this proposal with an unknown init environment', function (text) {
  validate(this, text, null);
});

Then(P + 'the reported unset variables are exactly', function (text) {
  const want = JSON.parse(text);
  const {role, command} = this.validated;
  const names = this.problems.map((p) => {
    const m = PROBLEM.exec(p);
    return m ? m[1] : null;
  });
  assert.deepEqual(names, want, `${role} command ${JSON.stringify(command)}: Validate problems ${JSON.stringify(this.problems)}, want unset variables ${JSON.stringify(want)} and no other problem`);
});
