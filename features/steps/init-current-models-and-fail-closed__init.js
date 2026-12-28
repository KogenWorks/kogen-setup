const assert = require('node:assert/strict');
const cp = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');
const { Given, When, Then } = require('@cucumber/cucumber');

const PREFIX = 'init-current-models-and-fail-closed: ';

const SCRIPT = [
  'd=$(mktemp -d) && trap \'rm -rf "$d"\' EXIT',
  'go build -o "$d/s" ./cmd/kogen-setup',
  'k="$d/h/.local/lib/kogen"',
  'c="$k/lib/cucumber/node_modules/@cucumber/cucumber/bin/cucumber.js"',
  'mkdir -p "$d/b" "$d/h" "$d/r1" "$d/r2" "$d/r3" "$k/bin" "${c%/*}"',
  'for p in git sh tar cp rm mkdir cat env printf grep test wc tr; do t=$(command -v "$p" 2>/dev/null || true); [ -n "$t" ] && ln -s "$t" "$d/b/$p"; done',
  'printf \'#!/bin/sh\\n[ "$1" = --version ]&&{ echo v24.0.0;exit 0; }\\n[ -f "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js" ] && printf "{}\\\\n">"$KOGEN_ACCEPTANCE_REPORT"\\n\'>"$k/bin/node"',
  'chmod +x "$k/bin/node"',
  'printf \'%s\\n\' "$k/bin/node">"$k/node-path"',
  ':>"$c"',
  'printf \'#!/bin/sh\\n[ "$1" = --version ] && echo 1.6.4 && exit 0\\ncase "$*" in *"--model ${WANT_MODEL}"*) ;; *) exit 62;; esac\\nIFS= read -r _ || true\\nprintf \'\\\'\'{"event":"result","result":{"status":"SUCCESS","conversation_id":"c","structured_output":{"setup":[],"fix":[],"checks":[],"protect":[]}}}\\n\'\\\'\'\\n\'>"$d/b/agy"',
  'chmod +x "$d/b/agy"',
  'export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1',
  'git -C "$d/r1" init -q',
  'printf \'[user]\\nname=F\\nemail=f@e.test\\n[commit]\\ngpgsign=false\\n\'>>"$d/r1/.git/config"',
  'printf \'x\\n\'>"$d/r1/README.md"',
  'git -C "$d/r1" add -A',
  'git -C "$d/r1" commit -qm seed',
  'cp -R "$d/r1/." "$d/r2/"',
  'cp -R "$d/r1/." "$d/r3/"',
  'kd=.kogen m=models p=project',
  'run() { env -i HOME="$d/h" PATH="$d/b" GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 "$@"; }',
  'run KOGEN_INIT_ROUTE=antigravity WANT_MODEL=gemini-4-neon-xhigh "$d/s" "$d/r1" >/dev/null 2>"$d/e1"',
  'grep -q \'model: gemini-4-neon-xhigh\' "$d/r1/$kd/$m.yaml"',
  'run KOGEN_INIT_ROUTE=antigravity WANT_MODEL=gemini-4-neon-high "$d/s" --model gemini-4-neon-high "$d/r2" >/dev/null 2>"$d/e2"',
  'grep -q \'model: gemini-4-neon-high\' "$d/r2/$kd/$m.yaml"',
  'rc=0',
  '{ run "$d/s" --model gemini-4-neon-high "$d/r1" >/dev/null 2>"$d/e3" || rc=$?; }',
  'test "$rc" -eq 3 -a "$(wc -l<"$d/e3"|tr -d \' \')" -eq 1',
  'rc=0',
  '{ run "$d/s" --model "" "$d/r1" >/dev/null 2>"$d/e4" || rc=$?; }',
  'test "$rc" -eq 2 -a "$(wc -l<"$d/e4"|tr -d \' \')" -eq 1',
  'mkdir -p "$d/r3/$kd"',
  'printf \'version: 1\\ncommands:\\n  setup: []\\n  fix: []\\n  checks: []\\n  acceptance:\\n    run: null\\n    steps_dir: null\\nprotect: []\\n\'>"$d/r3/$kd/$p.yaml"',
  'cp "$d/r1/$kd/$m.yaml" "$d/r3/$kd/$m.yaml"',
  'printf \'%s/local/\\n\' "$kd">"$d/r3/.gitignore"',
  'h3=$(git -C "$d/r3" rev-parse HEAD)',
  'rc=0',
  '{ run "$d/s" "$d/r3" >/dev/null 2>"$d/e5" || rc=$?; }',
  'test "$rc" -eq 3 -a "$(wc -l<"$d/e5"|tr -d \' \')" -eq 1 -a "$(git -C "$d/r3" rev-parse HEAD)" = "$h3"',
  '! grep -qE \'claude-sonnet-5-5|"gemini-4-neon"\' setup/init_route.go',
  'grep -q \'claude-sonnet-5-6\' setup/init_route.go',
].join(' && ');

Given(PREFIX + 'the repository checkout is ready', function () {
  assert.ok(fs.existsSync(path.join(process.cwd(), 'setup/init_route.go')));
  assert.ok(fs.existsSync(path.join(process.cwd(), 'cmd/kogen-setup/main.go')));
});

When(PREFIX + 'I run the current-models and fail-closed acceptance check', { timeout: 60000 }, function () {
  this.checkRun = cp.spawnSync('sh', ['-c', SCRIPT], {
    cwd: process.cwd(),
    env: process.env,
    encoding: 'utf8',
  });
  if (this.checkRun.error) throw this.checkRun.error;
});

Then(PREFIX + 'the acceptance check exits with code 0', function () {
  assert.equal(
    this.checkRun.status,
    0,
    `exit ${this.checkRun.status}\nstdout:\n${this.checkRun.stdout}\nstderr:\n${this.checkRun.stderr}`
  );
});
