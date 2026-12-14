# Track variables set by assigning defaults

Slug: setup-unset-var-assign-default
Model: not applicable — one static scan returns a list; assignment timing is observable within that call, with no state across calls.
Acceptance:
- .kogen/intents/setup-unset-var-assign-default/acceptance.feature
- features/steps/setup-unset-var-assign-default__scan.js
- features/steps/setup-unset-var-assign-default__driver/overlay.json
- features/steps/setup-unset-var-assign-default__driver/scan_test.go.txt

In `setup/init_unset_variable.go`, `initUnsetVariables(command string, env []string) []string` already treats assigning default expansions as defaulted but does not remember their target as set (evidence: setup/init_unset_variable.go). Both `${VAR=default}` and `${VAR:=default}` must count `VAR` as set after that expansion finishes, so later `$VAR` and `${VAR}` references in the same command are not refused. Scan references inside the default value before the enclosing assignment takes effect. An otherwise unset name read there, including the target itself, is still reported; a later assignment does not erase an earlier refusal. The four non-assigning operators `:-`, `-`, `:+` and `+` do not set the target. Preserve the static scan, other unset-variable rules and the unique first-refusal order (evidence: setup/init_unset_variable.go; setup/init_unset_variable_test.go). No change to the callers or diagnostics (evidence: setup/init.go).

Acceptance calls the real scanner with nil `env`, without executing the command. The Go observer encodes the ordered result as one `unset-variables=` line with a JSON array; a zero-length result is encoded as `[]` without imposing a Go slice nilness requirement. The focused overlay test runs with the repository's Go 1.27.2 and configured Node/Cucumber runner (evidence: go.mod; .kogen/project.yaml).

## Decisions
- [all repositories] Reusable modules come before extracting a library. Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- [all components] Every model call goes through kogen-executor. Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. Decided by Almir in chat on 9 Dec 2026, restated 11 Dec 2026. (source: request)
- [kogen-setup] Setup covers every stack in stack.menu; no starter product. Setup generates any stack that stack.menu covers, and learns what to run from stack.menu. There is no separate "starter" product. Decided by Almir in chat on 10 Dec 2026. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)

## Source comparison
- Addressed: The reported defect at `setup/init_unset_variable.go:154-166` on `main` (`e2c24f7`) and Wanted 1 map to the colon-equals and equals scenarios and the adjacent braced reference. The exact original invocation and expected output are in the first scenario. `go test -v -run TestReproAssignDefaultSetsVar ./setup` is the historical reproduction, not a test acceptance depends on. The current scanner reproduced the same failure through the owned observer.
- Addressed: Wanted 2 maps to “Scan a reference inside the default value,” with the requested `BAR` report and no later `FOO` report. The target's own reference and the nested closing-brace scenario distinguish assigning at the end of the expansion from assigning before the value has been scanned.
- Addressed: Wanted 3 maps to the four separate non-assigning operator scenarios. Wanted 4 maps to the two assigning regressions and the colon-minus case in the native unit tests below, included in `go test ./...`. The configured checks stay unchanged (evidence: .kogen/project.yaml). The carry-forward decisions and Not wanted limits are in Decisions. No requested behavior is omitted, conflicting or superseded.

## Tests
- Both assigning forms set their target for later bare and braced references: add the assigning acceptance cases to a table-driven unit test in `setup/init_unset_variable_test.go` (regression)
- References inside the default value are still scanned before assignment, including across a nested expansion: cover the three default-value cases in the same unit test (regression)
- Neither form of minus or plus sets the target: cover the four non-assigning cases in the same unit test (unit)
- Other unset-variable validation and ordinary assignment behavior remain unchanged: retain `TestValidateUnsetVariables` and `TestInitUnsetVariablesAssignmentPosition` (evidence: setup/init_unset_variable_test.go) (existing)

## Feasibility
- Go 1.27.2 and the configured Node/Cucumber tools were available. The existing validation and assignment-position tests passed on the unchanged tree (probe: exit 0, 26.7 s; evidence: go.mod; .kogen/project.yaml; setup/init_unset_variable_test.go).
- The focused Go overlay test ran the exact colon-equals reproduction through the unchanged scanner and emitted one `unset-variables` result with `FOO` (probe: exit 0, 0.6 s). The scratch control generator prepared a correct overlay and seven isolated wrong overlays for readiness (probe: exit 0, 0.1 s).
- The final observer accepted the real colon-minus result and rejected a changed expectation at the Then step, independently of regressions that fail on the unchanged tree (good probe: exit 0, 1.5 s; bad probe: exit 1, 2.3 s).
- evidence: {"id":"scanner-observer","kind":"observer","inputs":[".kogen/intents/setup-unset-var-assign-default/acceptance.feature"],"observers":["features/steps/setup-unset-var-assign-default__scan.js","features/steps/setup-unset-var-assign-default__driver/overlay.json","features/steps/setup-unset-var-assign-default__driver/scan_test.go.txt"],"checks":[{"name":"good","command":"d=$(mktemp -d) || exit 2; trap 'rm -rf \"$d\"' EXIT; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Colon-minus does not set the name$' .kogen/intents/setup-unset-var-assign-default/acceptance.feature >\"$d/output\" 2>&1 && grep -qF '1 scenario (1 passed)' \"$d/output\" || { cat \"$d/output\"; exit 2; }; printf 'observer accepted [\"FOO\"]\\n'","exit":0,"output":"observer accepted [\"FOO\"]\n"},{"name":"bad","command":"d=$(mktemp -d) || exit 2; trap 'rm -rf \"$d\"' EXIT; sed 's/^[[:space:]]*\\[\"FOO\"\\]$/      []/' .kogen/intents/setup-unset-var-assign-default/acceptance.feature >\"$d/bad.feature\" || exit 2; status=0; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Colon-minus does not set the name$' \"$d/bad.feature\" >\"$d/output\" 2>&1 || status=$?; [ \"$status\" = 1 ] && grep -qF 'got [\"FOO\"], want []' \"$d/output\" || { cat \"$d/output\"; exit 2; }; printf 'observer rejected []\\n'; exit 1","exit":1,"output":"observer rejected []\n"}]}
