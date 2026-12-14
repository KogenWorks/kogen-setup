# Distinguish for arguments from loop keywords

Slug: setup-unset-for-arg-position
Model: not applicable — one static scan returns a list; there is no workflow or persistent state.
Acceptance:
- .kogen/intents/setup-unset-for-arg-position/acceptance.feature
- features/steps/setup-unset-for-arg-position__scan.js
- features/steps/setup-unset-for-arg-position__driver/overlay.json
- features/steps/setup-unset-for-arg-position__driver/scan_test.go.txt

In `initUnsetVariables(command string, env []string) []string`, an unquoted `for` used as a command argument must not set the word that follows it. Report the later reference if that name is otherwise unset. A genuine `for` at command position must still count its loop variable as set, including when a preceding command ends with a semicolon. Replace only the false declaration from argument-position `for`; preserve the other unset-variable rules and the existing unique, first-reference order of results (evidence: setup/init_unset_variable.go). Keep the scan static: command text is input, not something to execute.

## Decisions
- [all repositories] Reusable modules come before extracting a library (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files (source: request)
- [all components] Every model call goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key (source: request)
- [kogen-setup] Setup covers every stack in stack.menu; no starter product. Setup learns what to run from stack.menu (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above (source: request)

## Source comparison
- Addressed: The problem at `setup/init_unset_variable.go:82-90` and Wanted 1–2 map to the echo and printf argument scenarios, which exercise `initUnsetVariables("echo for SECRET; curl $SECRET", nil)` and `initUnsetVariables("printf %s for TOKEN && echo $TOKEN", nil)` respectively. They assert the exact ordered arrays in the feature. The reported `go test -v -run TestReproRemoteHostAndUnset .` in `setup` is historical reproduction evidence, not an assumed test in the checkout. The echo failure was independently reproduced through the protected observer.
- Addressed: Wanted 3 supplies `"for x in a b; do echo $x; done"` and `"true; for x in a b; do echo $x; done"`; these are the inputs to the two command-position scenarios, one at the start of input and the other after a semicolon. Both require no unset names. The observer encodes a zero-length result as `[]`; it does not impose a change on the Go slice's nilness.
- Addressed: Wanted 4 maps to the native `setup` tests below; they must pass under `go test ./...`. The existing configured checks remain in force (evidence: .kogen/project.yaml; Makefile; README.md). The four carry-forward decisions and Not wanted restrictions are in Decisions. No requested behavior is omitted, conflicting or superseded.

## Tests
- Argument-position `for` does not hide a later unset reference: add both argument scenarios to a table-driven `TestInitUnsetVariablesForPosition` in the `setup` package, comparing the exact result with nil environment input (regression)
- Command-position `for` still sets its loop variable: cover both loop scenarios in `TestInitUnsetVariablesForPosition` with nil environment input and no unset names (unit)
- Quoted `for` and quoted assignment text still do not set names, and real assignments and loops still do: retain `TestInitUnsetVariablesQuotedForAndAssign` (existing)

## Feasibility
- Go 1.27.2 and the configured Node/Cucumber tools were available, and `TestInitUnsetVariablesQuotedForAndAssign` passed on the unchanged tree (probe: exit 0, 19.9 s; evidence: go.mod; .kogen/project.yaml).
- The unchanged `go test ./...` passed (probe: exit 0, 168.9 s). The targeted Go overlay test ran the echo input and emitted `unset-variables=[]`, reproducing the defect without running the shell input (probe: exit 0, 144.4 s including dependency downloads).
- Generated a bounded correct implementation overlay and three wrong overlays in scratch for the readiness controls (probe: exit 0, 0.1 s). These are proof artifacts, not implementation to land.
- The first observer ran the full `setup` package build and passed local good/bad controls (exit 0 in 19.1 s and exit 1 in 18.4 s), but its cold build hit the step timeout in the self-check. The overlay now compiles the actual scanner file and protected driver without building unrelated packages. The focused Go probe reproduced the echo result with that file selection (exit 0, 0.5 s).
- The final observer controls exercise the actual loop observation on the unchanged tree. The bad fixture changes only the expected array in a temporary feature and fails at the comparison, not at compilation or test discovery (good probe: exit 0, 1.3 s; bad probe: exit 1, 1.3 s).
- evidence: {"id":"scanner-observer","kind":"observer","inputs":[".kogen/intents/setup-unset-for-arg-position/acceptance.feature"],"observers":["features/steps/setup-unset-for-arg-position__scan.js","features/steps/setup-unset-for-arg-position__driver/overlay.json","features/steps/setup-unset-for-arg-position__driver/scan_test.go.txt"],"checks":[{"name":"good","command":"d=$(mktemp -d) || exit 2; trap 'rm -rf \"$d\"' EXIT; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^A loop starts the input$' .kogen/intents/setup-unset-for-arg-position/acceptance.feature >\"$d/output\" 2>&1 && grep -qF '1 scenario (1 passed)' \"$d/output\" || { cat \"$d/output\"; exit 2; }; printf 'observer accepted []\\n'","exit":0,"output":"observer accepted []\n"},{"name":"bad","command":"d=$(mktemp -d) || exit 2; trap 'rm -rf \"$d\"' EXIT; sed 's/^[[:space:]]*\\[\\]$/      [\"x\"]/' .kogen/intents/setup-unset-for-arg-position/acceptance.feature >\"$d/bad.feature\" || exit 2; status=0; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^A loop starts the input$' \"$d/bad.feature\" >\"$d/output\" 2>&1 || status=$?; [ \"$status\" = 1 ] && grep -qF 'got [], want [\"x\"]' \"$d/output\" || { cat \"$d/output\"; exit 2; }; printf 'observer rejected [\"x\"]\\n'; exit 1","exit":1,"output":"observer rejected [\"x\"]\n"}]}
