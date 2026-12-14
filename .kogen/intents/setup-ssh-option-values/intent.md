# Fix SSH destination detection after option values

Slug: setup-ssh-option-values
Model: not applicable — classification maps literal command text to a boolean without persistent state.
Acceptance:
- .kogen/intents/setup-ssh-option-values/acceptance.feature
- features/steps/setup-ssh-option-values__classify.js
- features/steps/setup-ssh-option-values__driver/observe_test.go.txt

In `setup/init_remote_host.go`, `initRemotePositional` currently consumes separate SSH option values only for `-i`, `-F`, and `-l`. It can stop on the value of an unrecognized option, missing a remote destination or reporting a loopback destination as remote (evidence: setup/init_remote_host.go). Recognize the remaining requested value-taking flags so `initContactsRemoteHost(command string) bool` classifies the destination, not the option value. A literal remote destination returns `true`; a literal loopback destination returns `false`. The classifier reads command text without executing it.

## Decisions
- For `ssh`, skip the next word after each separate `-o`, `-p`, `-J`, `-b`, `-c`, `-W`, `-L`, `-R`, and `-D` flag before the destination, in addition to `-i`, `-F`, and `-l`. Treat the value as an opaque word, not a destination and not a value to validate. (decision: D1, round 1) (evidence: setup/init_remote_host.go) (source: request)
- Preserve the existing SSH destination rules, switches that do not consume a value, and handling of other commands. Attached or clustered option parsing is outside this change. (decision: D2, round 1) (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. The SSH flags are existing input syntax, not new Kogen options. (source: request)
- [all repositories] Reusable modules come before extracting a library: Reusable modules inside a codebase come before extracting a library. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. (source: request)
- [all components] Every model call goes through kogen-executor: Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. (source: request)
- [kogen-setup] Setup covers every stack in stack.menu; no starter product: Setup generates any stack that stack.menu covers, and learns what to run from stack.menu. There is no separate "starter" product. (source: request)

## Source comparison
- Addressed and superseded — The request cites `setup/init_remote_host.go:402` and `go test -v -run TestReproSSHOptValue ./setup` on `175df43` as historical evidence of two misclassifications. The first two scenarios in `acceptance.feature` preserve those exact command strings and assert Wanted 2 and 3 instead of the reported incorrect booleans. The historical test name is not an acceptance prerequisite; the scenarios call the real classifier independently of Build-authored tests.
- Addressed — Wanted 1 maps to the separate-word rule in Decisions and to both remote and loopback rows for every named SSH flag in `acceptance.feature`. Wanted 4 maps to the classifier coverage in Tests and to `go test ./...`.
- Addressed — The four owner decisions and all exclusions in Not wanted are retained in Decisions. The implementation and unit tests belong in the editable `setup` package; no Build changes to `.kogen/project.yaml`, `.kogen/models.yaml`, or Acceptance artifacts are needed (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go; .kogen/project.yaml).

## Tests
- SSH config values neither hide a remote destination nor make loopback remote: add the two request reproductions from the opening scenarios to `TestInitContactsRemoteHost` in `setup/init_remote_host_test.go` (evidence: setup/init_remote_host_test.go) (regression)
- Separate operands of the other named SSH flags are not destinations: extend the same unit coverage with remote and loopback cases for `-p`, `-J`, `-b`, `-c`, `-W`, `-L`, `-R`, and `-D`, including a nonnumeric operand for `-p` so an incidental numeric skip cannot stand in for recognizing the flag (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go) (unit)
- Previously recognized SSH operands, SSH switches that take no value, and non-SSH handling are unchanged: keep existing classifier cases and complete the loopback coverage for `-l` (evidence: setup/init_remote_host_test.go) (unit)
- Repository checks still pass: `go test ./...` and the existing configured checks; run `make check` as directed by the README (evidence: .kogen/project.yaml; README.md) (existing)

## Feasibility
- Go 1.27.2, Node 24.21.0, and Cucumber 13.3.0 were available; the unchanged `go test ./...` passed (version and baseline probe: exit 0, 104.9 s).
- The acceptance builds a named Go test with a temporary overlay and passes each literal SSH command as one argument to the resulting binary. It compares the classifier's printed boolean and the Go runner's `PASS` line; no SSH command runs. The exact observer accepted a real result on the unchanged tree and rejected that result against an inverted expectation (good: exit 0, 17.4 s; bad: exit 1, 17.5 s). The correct and wrong overlays were generated from the source in scratch (exit 0).
- evidence: {"id":"ssh-option-values-observer","kind":"observer","inputs":[".kogen/intents/setup-ssh-option-values/acceptance.feature"],"observers":["features/steps/setup-ssh-option-values__classify.js","features/steps/setup-ssh-option-values__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"feature=.kogen/intents/setup-ssh-option-values/acceptance.feature; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Value-less SSH switch keeps the destination$' \"$feature\" 2>&1) && printf '%s\\n' \"$out\" | grep -Fxq '1 scenario (1 passed)' || { printf '%s\\n' \"$out\"; exit 2; }; printf '%s\\n' 'real remote result accepted'","exit":0,"output":"real remote result accepted\n"},{"name":"bad","command":"dir=$(mktemp -d) || exit 2; trap 'rm -rf \"$dir\"' 0; sed 's/the remote-host result is true$/the remote-host result is false/' .kogen/intents/setup-ssh-option-values/acceptance.feature > \"$dir/bad.feature\" || exit 2; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Value-less SSH switch keeps the destination$' \"$dir/bad.feature\" 2>&1); status=$?; if [ \"$status\" -eq 1 ] && printf '%s\\n' \"$out\" | grep -Fq 'got \"remote-host=true\\nPASS\\n\", want \"remote-host=false\\nPASS\\n\"'; then printf '%s\\n' 'inverted remote result rejected'; exit 1; fi; printf '%s\\n' \"$out\"; exit 2","exit":1,"output":"inverted remote result rejected\n"}]}
