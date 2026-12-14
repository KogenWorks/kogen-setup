# Fix SSH and ping destination detection

Slug: setup-remote-ssh-control-opts
Model: not applicable — the classifier maps command text to a boolean without persistent state.
Acceptance:
- .kogen/intents/setup-remote-ssh-control-opts/acceptance.feature
- features/steps/setup-remote-ssh-control-opts__classify.js
- features/steps/setup-remote-ssh-control-opts__driver/observe_test.go.txt

`initContactsRemoteHost(command string) bool` classifies literal command text without executing it or contacting a host. `initRemotePositional` currently can mistake a separate option value for the destination for the three requested flags (evidence: setup/init_remote_host.go). Classify the actual destination instead: remote returns `true` and loopback returns `false`.

## Decisions
- For `ssh -S` (ControlPath), `ssh -E` (log file), and `ping -S` (source address), the separate word immediately after the flag before the destination is that flag's value, not a destination. (source: request)
- Preserve all other classification behavior. No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)
- [all repositories] Reusable modules come before extracting a library: Reusable modules inside a codebase come before extracting a library. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. (source: request)
- [all components] Every model call goes through kogen-executor: Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. (source: request)
- [kogen-setup] Setup covers every stack in stack.menu; no starter product: Setup generates any stack that stack.menu covers, and learns what to run from stack.menu. There is no separate "starter" product. (source: request)

## Source comparison
- Addressed: Wanted 1–3 map to the flag-value rule and the six scenarios in `acceptance.feature`, preserving all supplied commands and remote and loopback expectations exactly. Wanted 4 maps to `## Tests`, including `go test ./...`.
- Superseded: The reported `false` results on main (`1f56b08`) with `go test -v -run TestReproCredsAndRemote ./setup` describe the bug, not the expected remote results. The acceptance calls the real classifier without depending on that historical test. The cited location `setup/init_remote_host.go:404` is the affected option handling (evidence: setup/init_remote_host.go).
- Addressed: `## Decisions` retains Not wanted and all four owner decisions. The production fix and its unit coverage belong in `setup/init_remote_host.go` and `setup/init_remote_host_test.go`; no protected file needs to change during Build (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go; .kogen/project.yaml).

## Tests
- `ssh -S` and `ssh -E` do not hide a remote destination: add both remote SSH cases from acceptance to `TestInitContactsRemoteHost` (evidence: setup/init_remote_host_test.go) (regression)
- `ping -S` does not hide a remote destination: add the remote ping case from acceptance to `TestInitContactsRemoteHost` (evidence: setup/init_remote_host_test.go) (regression)
- Loopback destinations after each named flag remain non-remote: add all three loopback cases from acceptance to `TestInitContactsRemoteHost` (evidence: setup/init_remote_host_test.go) (unit)
- Existing behavior and unit suite remain green: preserve useful coverage and pass `go test ./...` and the configured checks; the README also requires `make check` (evidence: setup/init_remote_host_test.go; .kogen/project.yaml; README.md) (existing)

## Feasibility
- Go 1.27.2, Node 24.21.0 and Cucumber 13.3.0 were available (version probe: exit 0, 0.5 s). The unchanged `go test -run '^TestInitContactsRemoteHost$' ./setup` passed (exit 0, 32.1 s).
- The acceptance compiles the `setup` package with an overlaid Go test, passes each command as one argument to the test binary, and checks the classifier's printed boolean and the Go runner's `PASS` line. No SSH or ping process runs. The observer accepted the real baseline loopback result (exit 0, 74.9 s) and rejected an inverted expectation (exit 1, 41.4 s). The implementation control patches were generated from the current source in scratch (exit 0, 0.1 s).
- evidence: {"id":"ssh-control-opts-observer","kind":"observer","inputs":[".kogen/intents/setup-remote-ssh-control-opts/acceptance.feature"],"observers":["features/steps/setup-remote-ssh-control-opts__classify.js","features/steps/setup-remote-ssh-control-opts__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"feature=.kogen/intents/setup-remote-ssh-control-opts/acceptance.feature; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^SSH control socket before a loopback destination$' \"$feature\" 2>&1) && printf '%s\\n' \"$out\" | grep -Fxq '1 scenario (1 passed)' || { printf '%s\\n' \"$out\"; exit 2; }; printf '%s\\n' 'real loopback result accepted'","exit":0,"output":"real loopback result accepted\n"},{"name":"bad","command":"dir=$(mktemp -d) || exit 2; trap 'rm -rf \"$dir\"' 0; sed 's/the remote-host result is false$/the remote-host result is true/' .kogen/intents/setup-remote-ssh-control-opts/acceptance.feature > \"$dir/bad.feature\" || exit 2; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^SSH control socket before a loopback destination$' \"$dir/bad.feature\" 2>&1); status=$?; if [ \"$status\" -eq 1 ] && printf '%s\\n' \"$out\" | grep -Fq 'got \"remote-host=false\\nPASS\\n\", want \"remote-host=true\\nPASS\\n\"'; then printf '%s\\n' 'inverted loopback expectation rejected'; exit 1; fi; printf '%s\\n' \"$out\"; exit 2","exit":1,"output":"inverted loopback expectation rejected\n"}]}
