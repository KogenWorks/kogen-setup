# Refuse setup without an acceptance runner

Slug: refuse-setup-without-an-acceptance-runner
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### refuse-setup-without-an-acceptance-runner

### Problem

On main (0ca1ed2), setup commits a null acceptance runner and exits 0 for an empty repository, or when acceptance tools are missing or fail; shaping then refuses every request.

### Need

Fetch branch `lab/setup-runner-refusal` (one commit on 0ca1ed2, root tree `c1e6f87d19ea138737fbf648aac8272c7b60e15a`) and apply its changes to the working tree, uncommitted, with `git diff --binary 0ca1ed2 FETCH_HEAD | git apply`; write nothing else. Keep every hunk of that diff, tests and message texts included. The commit:

- resolves empty Node and Cucumber paths from `KOGEN_NODE`, `KOGEN_CUCUMBER`, installed Kogen roots (of `kogen` on PATH, `$HOME/.local/share/kogen/qualified/current/lib/kogen`, `$HOME/.local/lib/kogen`, of the running executable), `node` on PATH, then a root's stale `node-path`;
- refuses before any write or model call, exit 3 (`environment/acceptance_unavailable`), when Node is absent, stale (reinstall Kogen), does not run, prints no version or one below 22 (10 minute hang guard), or, for Kogen's bridge, when no Cucumber path is found or the bridge path is taken;
- verifies the bridge in a scratch directory for an empty repository and commits it with the runner, else exit 3 writing nothing;
- refuses a committed repository whose runner check fails, committing nothing;
- teaches test Node stubs `--version`, adds tests, updates contract and spec.

10 files (67,588 diff bytes): `setup/init.go`, `setup/init_test.go`, `setup/init_omission_test.go`, `cmd/kogen-setup/main_test.go`, `contract/files_test.go`, `contract/helper_test.go`, `contract/README.md`, `spec/features/init-workflow.feature`, `spec/prose/init-workflow.md`, `spec/spec_test.go`.

For Shape: write no checkout files and submit no blocked report. The diff is 67,588 bytes over 10 files, above the 8-file and 65,536-byte limits. Defer the controls: in controls.json give a "deferred" reason naming that size and `lab/setup-runner-refusal`, omit "correct", and list every scenario of acceptance.feature under "unproven" with needs `setup/init.go`.

Unchanged: `setup.Init`/`setup.InitInput` signatures, already-initialized and leftover-commit paths, check verification, `cmd/kogen-setup/main.go`, `generate/`. Earlier Intents are history; unit tests and spec stay green.

### Acceptance

Runs from the repository root with nothing from the lab branch, fails on main because setup exits 0 with a null runner, passes after.

1. Empty and committed repositories find an installed Kogen unaided; absent Node, absent Cucumber, stale `KOGEN_NODE` and Node 20 exit 3 with no model call or change:

```sh
d=$(mktemp -d) && trap 'rm -rf "$d"' EXIT && go build -o "$d/s" ./cmd/kogen-setup && k1=$d/h1/.local/lib/kogen && k2=$d/h3/.local/share/kogen/qualified/current/lib/kogen && cm=$k1/lib/cucumber/node_modules && c=$cm/@cucumber/cucumber/bin/cucumber.js && mkdir -p "$d/b" "$d/b2" "$d/h2" "$d/e1" "${k2%/*}" "$k1/bin" "${c%/*}" && for p in git sh tar cp rm mkdir cat env ls; do ln -s "$(command -v "$p")" "$d/b/$p"; done && printf '#!/bin/sh\n[ "$1" = --version ]&&{ echo v24.0.0;exit 0; }\n[ -f "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js" ]&&printf "{}\\n">"$KOGEN_ACCEPTANCE_REPORT"\n' > "$k1/bin/node" && printf '#!/bin/sh\n[ "$1" = --version ]&&{ echo v24.0.0;exit 0; }\nexit 1\n' > "$d/b2/node" && printf '#!/bin/sh\n[ "$1" = --version ]&&{ echo v20.18.0;exit 0; }\nexit 0\n' > "$d/n20" && printf '#!/bin/sh\n[ "$1" = --version ]&&echo 1.5.30&&exit 0\n:>"%s/a"\nprintf '\''{"event":"result","result":{"status":"SUCCESS","conversation_id":"c","structured_output":{"setup":[],"fix":[],"checks":[],"protect":[]}}}\n'\''\n' "$d" > "$d/b2/agy" && chmod +x "$k1/bin/node" "$d/b2/node" "$d/n20" "$d/b2/agy" && printf '%s\n' "$k1/bin/node" > "$k1/node-path" && : > "$c" && cp -R "$k1" "$k2" && git -C "$d/e1" init -q && printf '[user]\nname=F\nemail=f@e.test\n[commit]\ngpgsign=false\n' >> "$d/e1/.git/config" && mkdir -p "$d/e1/.git/info" && printf 'keep\n' > "$d/e1/.git/info/exclude" && cp -R "$d/e1" "$d/e2" && cp -R "$d/e1" "$d/r1" && printf '{"name":"site"}\n' > "$d/r1/package.json" && git -C "$d/r1" add -A && git -C "$d/r1" commit -qm s && cp -R "$d/r1" "$d/r2" && be=$(ls -A "$d/e2") && br=$(ls -A "$d/r2") && hr=$(git -C "$d/r2" rev-parse HEAD) && run() { env -i HOME="$1" PATH="$2" KOGEN_INIT_ROUTE=antigravity GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 KOGEN_NODE="$4" KOGEN_CUCUMBER="$5" "$d/s" "$3" 2>"$d/e"; } && ok() { printf '%s' "$1" | grep -q "KOGEN_CUCUMBER.*steps_dir: 'features/steps'" && ! printf '%s' "$1" | grep -q 'run: null' && test -f "$2/features/steps/README.md"; } && bad() { rc=0; o=$(run "$d/h2" "$d/b2:$d/b" "$d/r2" "$1" "$2") || rc=$?; test "$rc" -eq 3 && test "$(git -C "$d/r2" rev-parse HEAD)" = "$hr" && test "$(ls -A "$d/r2")" = "$br" && test "$(cat "$d/r2/.git/info/exclude")" = keep && test ! -e "$d/a" && printf '%s' "$o" | grep -q '"configuration":null.*acceptance_unavailable.*'"$3"; } && o1=$(run "$d/h1" "$d/b" "$d/e1" "" "") && ok "$o1" "$d/e1" && rc=0 && { o2=$(run "$d/h2" "$d/b" "$d/e2" "" "") || rc=$?; } && test "$rc" -eq 3 && printf '%s' "$o2" | grep -q '"configuration":null.*acceptance_unavailable.*Node 22 or later' && test -z "$(git -C "$d/e2" rev-list --all)" && test "$(ls -A "$d/e2")" = "$be" && test "$(cat "$d/e2/.git/info/exclude")" = keep && o3=$(run "$d/h3" "$d/b2:$d/b" "$d/r1" "" "") && ok "$o3" "$d/r1" && rm -f "$d/a" && bad "" "" KOGEN_CUCUMBER && bad "$d/missing" "$cm" 'reinstall Kogen' && ! printf '%s' "$o" | grep -q PATH && bad "$d/n20" "$cm" 'Node 22 or later.*v20.18.0'
```
