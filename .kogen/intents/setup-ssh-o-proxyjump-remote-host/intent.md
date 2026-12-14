# Detect remote SSH ProxyJump option hosts

Slug: setup-ssh-o-proxyjump-remote-host
Model: not applicable — a literal command string is classified without state or state transitions.
Acceptance:
- .kogen/intents/setup-ssh-o-proxyjump-remote-host/acceptance.feature
- features/steps/setup-ssh-o-proxyjump-remote-host__classify.js
- features/steps/setup-ssh-o-proxyjump-remote-host__driver/observe_test.go.txt
- features/steps/setup-ssh-o-proxyjump-remote-host__driver/overlay.json

`initContactsRemoteHost(command string) bool` must recognize remote jump hosts in literal SSH `-o` options. Recognize `-o ProxyJump=<host>` and `-oProxyJump=<host>`, match the option name case-insensitively, and accept a space between `ProxyJump` and its value when they are in the same quoted option argument. Consider every hop of a comma-separated value. A hop's login and port are not part of its hostname. Any non-loopback jump host makes the command remote even when the destination is loopback. `none`, in any case, names no jump; a loopback destination with `none` or only loopback hops remains non-remote. Neither case hides a remote destination. Preserve existing `-J` and other SSH option handling.

## Decisions
- Keep the classifier literal and local: recognize ProxyJump in SSH command text without executing SSH, resolving hosts, reading SSH configuration or changing destination classification. (decision: D1, round 1) (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go) (source: request)
- [all repositories] Reusable modules come before extracting a library: Reusable modules inside a codebase come before extracting a library. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files: No AGENTS.md or GEMINI.md files. (source: request)
- [all repositories] Commits carry his real identity and are signed by a plain git commit; no AI attribution: Every commit is authored as Almir Sarajcic (no diacritics), signed with his GitHub-enrolled GPG key, and shows Verified on GitHub. A plain git commit does the signing (commit.gpgsign set in every checkout on every host); no special flags, no amend, re-sign or rewrite workarounds. No AI or Claude attribution, ever. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)

## Source comparison
- Addressed — The Request's reported `go test -v -run ^TestReproSSHProxyJumpOption$ ./setup` establishes the separate-option defect; “A separate ProxyJump option names a remote jump” exercises the exact reproducing input with the requested true result. The historical test name is evidence, not a required new test name.
- Addressed — Wanted 1 is represented by the first six scenarios: separate and attached values, login and port, a remote hop after a loopback hop, mixed-case keyword, and the quoted space-separated option argument.
- Addressed — Wanted 2 is represented by the lowercase and mixed-case `none` scenarios and the all-loopback chain with login and port. The remote-destination scenario ensures a non-remote jump does not override a remote target.
- Superseded — The blanket treatment of SSH `-o` values as opaque in `initRemotePositional` is superseded only for ProxyJump. Wanted 3 preserves the existing `-J` and unrelated SSH option coverage, including the last four scenarios and the unchanged native cases. (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go)
- Addressed — The owner decisions and Not wanted boundaries appear in Decisions. The implementation and focused regression belong in `setup/init_remote_host.go` and `setup/init_remote_host_test.go`; no change to the protected configuration, previous Intents or configured gates is needed. (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go; .kogen/project.yaml)

## Tests
- A remote ProxyJump is detected even with a loopback destination in the reported separate-option form: add the reproduction to `TestInitContactsRemoteHost` in `setup/init_remote_host_test.go` (regression)
- Remote hops are detected for login and port, comma-separated hops, attached values, case-insensitive option names and quoted space separators: extend `TestInitContactsRemoteHost` (unit)
- Disabled and all-loopback jumps leave the destination decisive: extend `TestInitContactsRemoteHost` (unit)
- Existing jump flags and other SSH option values retain their results: retain the corresponding cases in `TestInitContactsRemoteHost` (existing)

## Feasibility
- Go 1.27.2 is available; `go test -run '^TestInitContactsRemoteHost$' ./setup` passed on the unchanged code. The acceptance builds the `setup` test binary with a Go overlay from the repository root using the configured Cucumber route. Each scenario passes literal command text to the injected test and consumes its exact classifier result; neither the shell command nor an SSH connection is run. The observer controls exercised the unchanged behavior with a correct expectation and its inverse, independently of the missing feature.
- evidence: {"id":"ssh-classifier-observer","kind":"observer","inputs":[".kogen/intents/setup-ssh-o-proxyjump-remote-host/acceptance.feature","features/steps/setup-ssh-o-proxyjump-remote-host__driver/overlay.json","setup/init_remote_host.go"],"observers":["features/steps/setup-ssh-o-proxyjump-remote-host__classify.js","features/steps/setup-ssh-o-proxyjump-remote-host__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"set -eu; dir=$(mktemp -d); trap 'rm -rf \"$dir\"' EXIT; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format \"message:$dir/report.ndjson\" --name '^An unrelated option leaves a loopback destination local$' .kogen/intents/setup-ssh-o-proxyjump-remote-host/acceptance.feature >\"$dir/log\" 2>&1 || { cat \"$dir/log\"; exit 2; }; grep -Fx '1 scenario (1 passed)' \"$dir/log\"","exit":0,"output":"1 scenario (1 passed)\n"},{"name":"bad","command":"set -eu; dir=$(mktemp -d); trap 'rm -rf \"$dir\"' EXIT; sed 's/BatchMode=yes localhost\" reports false/BatchMode=yes localhost\" reports true/' .kogen/intents/setup-ssh-o-proxyjump-remote-host/acceptance.feature >\"$dir/inverted.feature\"; rc=0; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format \"message:$dir/report.ndjson\" --name '^An unrelated option leaves a loopback destination local$' \"$dir/inverted.feature\" >\"$dir/log\" 2>&1 || rc=$?; if [ \"$rc\" -eq 1 ] && grep -Fq 'got \"remote-host=false\\nPASS\\n\", want \"remote-host=true\\nPASS\\n\"' \"$dir/log\"; then printf 'inverted expectation rejected\\n'; exit 1; fi; cat \"$dir/log\"; exit 2","exit":1,"output":"inverted expectation rejected\n"}]}
