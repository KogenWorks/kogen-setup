# Recognize replay scripts after shell options

Slug: setup-spec-driver-shell-o-option
Model: not applicable — replay recognition maps command text and driver paths to a Boolean without persistent state.
Acceptance:
- .kogen/intents/setup-spec-driver-shell-o-option/acceptance.feature
- features/steps/setup-spec-driver-shell-o-option__replay.js
- features/steps/setup-spec-driver-shell-o-option__driver/replay_test.go.txt

Fix `initRunsDriver(text string, drivers []string) bool` in `setup/init_spec.go`. It currently skips dash-prefixed flags without consuming the `-o` operand and can stop on the option name rather than the script. Recognize the shell's script operand after the named options without executing the command. The same recognizer continues to serve committed `package.json` scripts and Makefile recipes. Nothing is retired. (evidence: setup/init_spec.go)

## Decisions
- For `sh`, `bash`, `dash`, `zsh`, and `ksh`, standalone `-o` and `+o` before the script each consume the following option-name operand before checking the script operand against `drivers`. An option-name operand is not the script even if it matches a driver; without a script operand, return `false`. (source: request)
- Recognition remains unchanged for other interpreter options and non-shell interpreters. (evidence: setup/init_spec.go; setup/init_spec_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. `-o` and `+o` are command text the recognizer reads, not new Kogen options. (source: request)
- Reusable modules inside a codebase come before extracting a library. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. (source: request)
- Setup generates any stack that stack.menu covers, and learns what to run from stack.menu. There is no separate "starter" product. (source: request)

## Source comparison
- Addressed — Wanted 1 and 2: the positive rows in “Distinguish shell option names from replay scripts” pass both option spellings through `initRunsDriver` for every named shell. The two supplied positive commands and the exact singleton driver path are carried in the scenario.
- Addressed — Wanted 3: the operand-only negative row for Bash preserves the exact `-o` counterexample, and the `+o` counterpart applies the same rule. The Node rows protect the shell-only boundary rather than adding non-shell behavior.
- Addressed — Wanted 4: Tests calls for regression cases in `setup` that run under `go test ./...`. The acceptance helper independently checks the Boolean result through `initRunsDriver` without depending on tests the Build adds.
- Addressed — Not wanted and the four repository decisions: the fix and its tests are confined to replay recognition. No comments, fallbacks, new options, dependencies, generator or model-route changes, or agent instruction files. No requested behavior is omitted or in conflict.

## Tests
- Shell option names do not obscure a tracked script operand or count as one themselves: extend `TestInitRunsDriver` in `setup/init_spec_test.go` with the shell option rows from the scenario and keep it passing under `go test ./...` (regression)
- Only the specified shells get named option operand handling: include the non-shell rows from “Distinguish shell option names from replay scripts” in the same table (unit)
- Other replay discovery and non-execution behavior remains intact: retain existing recognizer and committed-discovery tests in `setup/init_spec_test.go` (existing)

## Feasibility
- Go 1.27.2 and the configured Node v24.21.0 are available. The existing focused committed-discovery test passed (exit 0). The acceptance helper, compiled into a local test binary with a Go test overlay, calls the actual recognizer with literal text and records the resulting Boolean list in a temporary file. No shell or replay runtime is needed.
- The same observer and helper accepted the known-good unchanged-tree result (exit 0) and rejected the deliberately incorrect expectation in the second row (exit 1). The production proof overlays are confined to the recognizer and retained separately in `controls.json`.
- evidence: {"id":"shell-replay-observer","kind":"observer","inputs":["features/steps/setup-spec-driver-shell-o-option__driver/replay_test.go.txt"],"observers":["features/steps/setup-spec-driver-shell-o-option__replay.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/setup-spec-driver-shell-o-option__replay.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/setup-spec-driver-shell-o-option__replay.js bad","exit":1,"output":"sh -n spec/replay.sh: got false, want true\n"}]}
