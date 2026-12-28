# Update init models and fail closed on setup

Slug: init-current-models-and-fail-closed
Model: not applicable — the change updates static route defaults, flag parsing, and fail-closed refusal guards with no multi-step state machine
Acceptance:
- .kogen/intents/init-current-models-and-fail-closed/acceptance.feature
- features/steps/init-current-models-and-fail-closed__init.js

Fix `kogen init` / `kogen-setup` so `setup/init_route.go` uses current default models from one central table (`claude-sonnet-5-6` for `claude-code` and `anthropic`, `gemini-4-neon-xhigh` for `antigravity`, keeping `project.DefaultModels()` for `chatgpt`) instead of retired or wrong defaults (`claude-sonnet-5-5`, `gemini-4-neon`, or the first catalog model), supports `--model`, and fails closed in `initCommitLeftover` when a leftover configuration lacks an acceptance runner.

Fetch `lab/init-current-models` (one commit on `24fad24b94e9a9a9795e35e1cfa5b1fb322d509d`, root tree `5ab0208f9878f025490f2e016211828ac2e7f7fc`) and apply its diff uncommitted with `git diff --binary 24fad24b94e9a9a9795e35e1cfa5b1fb322d509d FETCH_HEAD | git apply`; write nothing else. Keep every hunk of that diff across the 13 files in `README.md`, `cmd/kogen-setup/`, `contract/`, `setup/`, and `spec/`:

- centralize route default models in `setup/init_route.go` (`claude-code` and `anthropic` -> `claude-sonnet-5-6`, `antigravity` -> `gemini-4-neon-xhigh`, keeping `project.DefaultModels()` for `chatgpt`), refusing an empty model or one with whitespace or control characters (`provider/invalid_model`, exit 4);
- in an empty repository, `--model` or `KOGEN_INIT_ROUTE` selects the route and writes its lineup, refusing as a committed repository does;
- refuse `--model` when `models.yaml` exists, including one left by a failed commit (`environment/already_initialized`, exit 3);
- add `Model string` as the fifth field of `setup.InitInput`, refuse `--model` on initialized repositories (exit 3), and refuse leftover configurations lacking acceptance (`environment/acceptance_unavailable`, exit 3) with one sentence and no commit;
- add `--model <model>` to `cmd/kogen-setup/main.go` (`usage: kogen-setup [--model <model>] <checkout>`) with single-sentence exit-2 errors on bad flags, empty `--model`, or wrong arity;
- update `contract/`, `setup/`, `cmd/kogen-setup`, `spec/`, and `README.md`.

Earlier Intent `standalone-cli-json-usage-errors` pinned `usage: kogen-setup <checkout>`, which is replaced by `usage: kogen-setup [--model <model>] <checkout>`. Earlier Intents are history and are left untouched; unit, contract, and spec checks stay green. Unchanged: `generate/`, already-initialized exit 0 without `--model`, discovery prompts/tools, and CLI JSON keys.

Acceptance command verified end to end:

```sh
d=$(mktemp -d) && trap 'rm -rf "$d"' EXIT && go build -o "$d/s" ./cmd/kogen-setup && k="$d/h/.local/lib/kogen" && c="$k/lib/cucumber/node_modules/@cucumber/cucumber/bin/cucumber.js" && mkdir -p "$d/b" "$d/h" "$d/r1" "$d/r2" "$d/r3" "$k/bin" "${c%/*}" && for p in git sh tar cp rm mkdir cat env printf grep test wc tr; do t=$(command -v "$p" 2>/dev/null || true); [ -n "$t" ] && ln -s "$t" "$d/b/$p"; done && printf '#!/bin/sh\n[ "$1" = --version ]&&{ echo v24.0.0;exit 0; }\n[ -f "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js" ] && printf "{}\\n">"$KOGEN_ACCEPTANCE_REPORT"\n'>"$k/bin/node" && chmod +x "$k/bin/node" && printf '%s\n' "$k/bin/node">"$k/node-path" && :>"$c" && printf '#!/bin/sh\n[ "$1" = --version ] && echo 1.6.4 && exit 0\ncase "$*" in *"--model ${WANT_MODEL}"*) ;; *) exit 62;; esac\nIFS= read -r _ || true\nprintf '\''{"event":"result","result":{"status":"SUCCESS","conversation_id":"c","structured_output":{"setup":[],"fix":[],"checks":[],"protect":[]}}}\n'\''\n'>"$d/b/agy" && chmod +x "$d/b/agy" && export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 && git -C "$d/r1" init -q && printf '[user]\nname=F\nemail=f@e.test\n[commit]\ngpgsign=false\n'>>"$d/r1/.git/config" && printf 'x\n'>"$d/r1/README.md" && git -C "$d/r1" add -A && git -C "$d/r1" commit -qm seed && cp -R "$d/r1/." "$d/r2/" && cp -R "$d/r1/." "$d/r3/" && kd=.kogen m=models p=project && run() { env -i HOME="$d/h" PATH="$d/b" GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 "$@"; } && run KOGEN_INIT_ROUTE=antigravity WANT_MODEL=gemini-4-neon-xhigh "$d/s" "$d/r1" >/dev/null 2>"$d/e1" && grep -q 'model: gemini-4-neon-xhigh' "$d/r1/$kd/$m.yaml" && run KOGEN_INIT_ROUTE=antigravity WANT_MODEL=gemini-4-neon-high "$d/s" --model gemini-4-neon-high "$d/r2" >/dev/null 2>"$d/e2" && grep -q 'model: gemini-4-neon-high' "$d/r2/$kd/$m.yaml" && rc=0 && { run "$d/s" --model gemini-4-neon-high "$d/r1" >/dev/null 2>"$d/e3" || rc=$?; } && test "$rc" -eq 3 -a "$(wc -l<"$d/e3"|tr -d ' ')" -eq 1 && rc=0 && { run "$d/s" --model "" "$d/r1" >/dev/null 2>"$d/e4" || rc=$?; } && test "$rc" -eq 2 -a "$(wc -l<"$d/e4"|tr -d ' ')" -eq 1 && mkdir -p "$d/r3/$kd" && printf 'version: 1\ncommands:\n  setup: []\n  fix: []\n  checks: []\n  acceptance:\n    run: null\n    steps_dir: null\nprotect: []\n'>"$d/r3/$kd/$p.yaml" && cp "$d/r1/$kd/$m.yaml" "$d/r3/$kd/$m.yaml" && printf '%s/local/\n' "$kd">"$d/r3/.gitignore" && h3=$(git -C "$d/r3" rev-parse HEAD) && rc=0 && { run "$d/s" "$d/r3" >/dev/null 2>"$d/e5" || rc=$?; } && test "$rc" -eq 3 -a "$(wc -l<"$d/e5"|tr -d ' ')" -eq 1 -a "$(git -C "$d/r3" rev-parse HEAD)" = "$h3" && ! grep -qE 'claude-sonnet-5-5|"gemini-4-neon"' setup/init_route.go && grep -q 'claude-sonnet-5-6' setup/init_route.go
```

## Decisions
- Centralize route default models in setup/init_route.go (claude-code and anthropic to claude-sonnet-5-6, antigravity to gemini-4-neon-xhigh, keeping project.DefaultModels() for chatgpt) and refuse an empty model or one with whitespace or control characters with provider/invalid_model (exit 4) (decision: D1, round 1) (evidence: setup/init_route.go) (source: request)
- Add Model string as the fifth field of setup.InitInput, honor --model or KOGEN_INIT_ROUTE in empty repositories, refuse --model when models.yaml exists or a repo is initialized (environment/already_initialized, exit 3), and refuse leftover configs lacking acceptance (environment/acceptance_unavailable, exit 3) with one sentence and no commit (decision: D2, round 1) (evidence: setup/init.go; contract/api_test.go; contract/README.md) (source: request)
- Add --model <model> to cmd/kogen-setup/main.go with usage: kogen-setup [--model <model>] <checkout> and single-sentence exit-2 errors on bad flags, empty --model, or wrong arity, keeping CLI JSON keys and generate/ unchanged (decision: D3, round 1) (evidence: cmd/kogen-setup/main.go) (source: request)
- Apply the 13-file diff from lab/init-current-models uncommitted without modifying earlier Intents or generate/, and defer controls.json because the 36,424-byte diff spans 13 files above the 8-file limit (decision: D4, round 1) (evidence: setup/init_route.go; setup/init.go; cmd/kogen-setup/main.go; spec/check.sh) (source: request)

## Source comparison
- addressed: route default models in `setup/init_route.go` (`claude-code` and `anthropic` -> `claude-sonnet-5-6`, `antigravity` -> `gemini-4-neon-xhigh`, `chatgpt` keeps `project.DefaultModels()`) and invalid model refusal (`provider/invalid_model`, exit 4) replace retired `claude-sonnet-5-5`, `gemini-4-neon`, and first catalog model.
- addressed: `setup.InitInput` adds `Model string` as fifth field, empty-repo `--model` / `KOGEN_INIT_ROUTE` selection, already-initialized and existing `models.yaml` `--model` refusal (`environment/already_initialized`, exit 3), and leftover null-acceptance refusal in `initCommitLeftover` (`environment/acceptance_unavailable`, exit 3) with one sentence and no commit.
- addressed: `cmd/kogen-setup/main.go` adds `--model <model>` and `usage: kogen-setup [--model <model>] <checkout>` with single-sentence exit-2 usage errors, superseding `usage: kogen-setup <checkout>` pinned by earlier Intent `standalone-cli-json-usage-errors`.
- addressed: the 13-file diff from `lab/init-current-models` (base `24fad24b94e9a9a9795e35e1cfa5b1fb322d509d`, tree `5ab0208f9878f025490f2e016211828ac2e7f7fc`) in `README.md`, `cmd/kogen-setup/`, `contract/`, `setup/`, and `spec/` is applied verbatim; `generate/`, already-initialized exit 0 without `--model`, discovery prompts/tools, and CLI JSON keys stay unchanged.

## Tests
- Route default model table and invalid-model refusal: update route default and validation tests in setup/ (unit)
- Fifth Model field on setup.InitInput and exported contract coverage: update TestInitInputFields and contract tests in contract/ (integration)
- Empty-repo route and model selection, already-initialized --model refusal, and leftover null-acceptance fail-closed refusal: update init workflow tests in setup/ and spec/ (integration)
- Standalone CLI --model flag parsing and single-sentence exit-2 usage errors: update CLI tests in cmd/kogen-setup/ (integration)
- Current defaults, --model override, empty --model refusal, already-initialized --model refusal, and leftover null-acceptance refusal through the built CLI: run the acceptance scenario against the built kogen-setup binary (scenario)

## Feasibility
- none
