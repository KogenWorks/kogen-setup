# Recognize end-of-options in unset commands

Slug: setup-unset-end-of-options
Model: not applicable — this changes which operands a single static scan recognizes, without adding state or a workflow.
Acceptance:
- .kogen/intents/setup-unset-end-of-options/acceptance.feature
- features/steps/setup-unset-end-of-options__scan.js
- features/steps/setup-unset-end-of-options__driver/overlay.json
- features/steps/setup-unset-end-of-options__driver/scan_test.go.txt

In `setup/init_unset_variable.go`, `initUnsetVariables(command string, env []string) []string` currently stops scanning the operands of `unset` at `--`, so subsequent references to the named variables are missed (evidence: setup/init_unset_variable.go). Recognize a standalone `--` before the names in plain `unset` and after `unset -v`. Clear all following variable name operands just as without the marker: `unset -- FOO` clears the same variable as `unset FOO`. In `unset -f --`, keep function mode: do not clear tracked variables. Keep scanning statically, preserving the existing reporting of each unset name once in first-reference order and all unaffected behavior (evidence: setup/init_unset_variable.go; setup/init_unset_variable_unset_test.go).

Acceptance exercises the scanner directly using scenario text as `command` and `nil` as `env`; it never runs the shell snippets. The Go observer prints one `unset-variables=` line containing an ordered JSON array, with `[]` for no names. The configured Cucumber runner uses `KOGEN_NODE`, `KOGEN_CUCUMBER`, `KOGEN_ACCEPTANCE_FEATURES`, and `KOGEN_ACCEPTANCE_REPORT` (evidence: .kogen/project.yaml); the observer uses Go 1.27.2 (evidence: go.mod).

## Decisions
- [all repositories] Reusable modules come before extracting a library. Reusable modules inside a codebase come before extracting a library (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files (source: request)
- [kogen] No hard limits on time, size or tries anywhere in Kogen; only soft targets (source: request)
- Setup generates any stack that stack.menu covers, and learns what to run from stack.menu. There is no separate "starter" product. This existing policy is unchanged by the scanner fix (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above (source: request)

## Source comparison
- Addressed: The Problem reports `go test -run TestReproUnsetEndOfOptions ./setup` on `main` (`981c9c59`) returning `OBSERVED unset--=[] unset-v--=[]` while POSIX `sh -c` clears both variables. The first two acceptance scenarios preserve the exact command strings `"FOO=1; unset -- FOO; echo $FOO"` and `"BAR=1; unset -v -- BAR; echo $BAR"` and assert the corrected scanner results; the historical test invocation is evidence, not an acceptance prerequisite. Wanted 1's `unset -v -- FOO BAR` is covered separately, with the result checked in reference rather than operand order.
- Addressed: Wanted 2's `unset -f -- FOO` is the function-mode scenario; its later reference must yield no unset name. Wanted 3 maps to the native unit coverage in Tests, in the requested file. The four named owner decisions (including `[kogen-setup] Setup covers every stack in stack.menu; no starter product`) and the Not wanted restrictions are carried in Decisions. No requested outcome is omitted, conflicting or superseded. Only the scanner and the named unit test file require implementation edits; protected configuration and existing acceptance assets need no edits (evidence: setup/init_unset_variable.go; setup/init_unset_variable_unset_test.go; .kogen/project.yaml).

## Tests
- Plain `unset` clears the variable after `--`: extend `TestInitUnsetVariablesUnsetCommand` in `setup/init_unset_variable_unset_test.go` with the plain reproducer from acceptance (regression)
- Variable mode clears every variable operand after `--`: extend the same table with both variable-mode scenarios and their exact ordered results (regression)
- Function mode leaves the variable set after `--`: extend the same table with the function-mode scenario and no unset names (unit)
- Marker-free unset and unaffected tracking still behave as before: retain the existing unset cases in `setup/init_unset_variable_unset_test.go` (existing)

## Feasibility
- Go 1.27.2, Node 24.21.0 and Cucumber 13.3.0 were available, and `go test -count=1 -run '^TestInitUnsetVariablesUnsetCommand$' ./setup` passed on the unchanged tree (exit 0, 28.0 s including tool checks).
- The final Go observer was gofmt-clean and emitted `unset-variables=[]` on both supplied reproductions against the unchanged scanner (exit 0, 9.0 s). Scratch implementation overlays were generated for the proof controls only (exit 0).
- The declared observer checks accepted the real passing function-mode output and rejected it against an incorrect expected array (control exits 0 and 1, 15.6 s combined).
- evidence: {"id":"scanner-observer","kind":"observer","inputs":[".kogen/intents/setup-unset-end-of-options/acceptance.feature"],"observers":["features/steps/setup-unset-end-of-options__scan.js","features/steps/setup-unset-end-of-options__driver/overlay.json","features/steps/setup-unset-end-of-options__driver/scan_test.go.txt"],"checks":[{"name":"good","command":"d=$(mktemp -d) || exit 2; trap 'rm -rf \"$d\"' EXIT; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Function mode preserves the variable after the marker$' .kogen/intents/setup-unset-end-of-options/acceptance.feature >\"$d/output\" 2>&1 && grep -qF '1 scenario (1 passed)' \"$d/output\" || { cat \"$d/output\"; exit 2; }; printf 'observer accepted []\\n'","exit":0,"output":"observer accepted []\n"},{"name":"bad","command":"d=$(mktemp -d) || exit 2; trap 'rm -rf \"$d\"' EXIT; sed 's/^[[:space:]]*\\[\\]$/      [\"FOO\"]/' .kogen/intents/setup-unset-end-of-options/acceptance.feature >\"$d/bad.feature\" || exit 2; status=0; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Function mode preserves the variable after the marker$' \"$d/bad.feature\" >\"$d/output\" 2>&1 || status=$?; [ \"$status\" = 1 ] && grep -qF 'got [], want [\"FOO\"]' \"$d/output\" || { cat \"$d/output\"; exit 2; }; printf 'observer rejected [\"FOO\"]\\n'; exit 1","exit":1,"output":"observer rejected [\"FOO\"]\n"}]}
