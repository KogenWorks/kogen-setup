# Track variables cleared by unset

Slug: setup-unset-clears-tracked-var
Model: not applicable — assignment tracking is local to one static scan, with no persistent state or workflow.
Acceptance:
- .kogen/intents/setup-unset-clears-tracked-var/acceptance.feature
- features/steps/setup-unset-clears-tracked-var__scan.js
- features/steps/setup-unset-clears-tracked-var__driver/overlay.json
- features/steps/setup-unset-clears-tracked-var__driver/scan_test.go.txt

In `setup/init_unset_variable.go`, change `initUnsetVariables(command string, env []string) []string` so an unquoted `unset` in command position clears the named variables from the tracked set in plain and `-v` modes, including when one command names multiple variables. Report a later unguarded reference while the variable remains unset. A function-only `unset -f`, an argument spelled `unset`, and a quoted `unset` word do not clear tracked variables. Preserve separate assignments, guarded expansion handling, and reporting once per name in first refused reference order. Keep the current static scan: do not run the input or expand the scope to general shell interpretation (evidence: setup/init_unset_variable.go).

Acceptance calls that function with the scenario command text and `nil` environment. The Go observer presents its returned names as one ordered JSON array, using `[]` for zero names regardless of slice nilness.

## Decisions
- [all repositories] Reusable modules come before extracting a library (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files (source: request)
- `initUnsetVariables` does not treat `unset -f NAME` (unsetting a function) as unsetting the variable `NAME`, and does not treat the literal word `unset` in argument position (such as `echo unset FOO`) as an `unset` command (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above (source: request)

## Source comparison
- Addressed: The Problem reports that on `main` (`5668436`) `go test -v -run TestReproUnset ./setup` missed the reference after a plain unset. The plain-unset scenario uses the exact supplied reproducer and asserts its corrected result; the new observer independently reproduced the omission on the shaping checkout. The historical test invocation is evidence, not an acceptance prerequisite.
- Addressed: Wanted 1 maps to the plain, variable-mode and multiple-assignment scenarios, including the exact `unset FOO BAR` command and an output in expansion order. Wanted 2 maps to the function-mode and argument-position scenarios; the quoted-word scenario checks Wanted 1's unquoted boundary.
- Addressed: Wanted 3 maps to the four exact supplied commands in the feature and the native Go coverage in Tests. The two repository decisions recorded in the request from 10 and 11 Dec 2026 and the Not wanted restrictions are carried in Decisions. No requested outcome is omitted, conflicting or superseded; no protected configuration or existing acceptance artifact needs an edit (evidence: setup/init_unset_variable.go; setup/init_unset_variable_test.go; .kogen/project.yaml).

## Tests
- Plain `unset` exposes the later reference: add the exact reproducer to a table-driven `TestInitUnsetVariablesUnsetCommand` in `setup` (regression)
- `unset -v` and a list of multiple operands expose later references: cover the variable-mode and multiple-assignment scenarios in the same unit test with exact ordered results (unit)
- Function-mode, argument-position and quoted `unset` preserve tracked assignments: cover the three counterexamples in the same unit test with zero expected names (unit)
- Assignment and guarded expansion behavior stays intact: retain `TestInitUnsetVariablesAssignmentPosition` and `TestInitUnsetVariablesAssigningDefaults` (evidence: setup/init_unset_variable_test.go) (existing)

## Feasibility
- Go 1.27.2 and the configured Node/Cucumber tools were available. The neighboring scanner overlay test reproduced the empty array at the reported input (exit 0, 15.1 s).
- The final Go observer ran its named test on the unchanged scanner and emitted `unset-variables=[]` for the plain command; its source is gofmt-clean (exit 0, 25.5 s). The bounded implementation overlays are proof inputs only (generation exit 0).
- The exact final observer accepted the unchanged function-mode result (exit 0, 25.6 s) and rejected the same observation against a wrong nonempty expectation at the result comparison (exit 1, 27.6 s).
- evidence: {"id":"scanner-observer","kind":"observer","inputs":[".kogen/intents/setup-unset-clears-tracked-var/acceptance.feature"],"observers":["features/steps/setup-unset-clears-tracked-var__scan.js","features/steps/setup-unset-clears-tracked-var__driver/overlay.json","features/steps/setup-unset-clears-tracked-var__driver/scan_test.go.txt"],"checks":[{"name":"good","command":"d=$(mktemp -d) || exit 2; trap 'rm -rf \"$d\"' EXIT; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Function mode preserves the variable$' .kogen/intents/setup-unset-clears-tracked-var/acceptance.feature >\"$d/output\" 2>&1 && grep -qF '1 scenario (1 passed)' \"$d/output\" || { cat \"$d/output\"; exit 2; }; printf 'observer accepted []\\n'","exit":0,"output":"observer accepted []\n"},{"name":"bad","command":"d=$(mktemp -d) || exit 2; trap 'rm -rf \"$d\"' EXIT; sed 's/^[[:space:]]*\\[\\]$/      [\"FOO\"]/' .kogen/intents/setup-unset-clears-tracked-var/acceptance.feature >\"$d/bad.feature\" || exit 2; status=0; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Function mode preserves the variable$' \"$d/bad.feature\" >\"$d/output\" 2>&1 || status=$?; [ \"$status\" = 1 ] && grep -qF 'got [], want [\"FOO\"]' \"$d/output\" || { cat \"$d/output\"; exit 2; }; printf 'observer rejected [\"FOO\"]\\n'; exit 1","exit":1,"output":"observer rejected [\"FOO\"]\n"}]}
