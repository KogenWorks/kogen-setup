# Detect remote commands inside shell groups

Slug: setup-remote-host-subshell-groups
Model: not applicable — classification is a stateless boolean result for a shell command string.
Acceptance:
- .kogen/intents/setup-remote-host-subshell-groups/acceptance.feature
- features/steps/setup-remote-host-subshell-groups__detect.js
- features/steps/setup-remote-host-subshell-groups__driver/observe_test.go.txt

`initContactsRemoteHost(command string) bool` in `setup/init_remote_host.go` must recognize literal remote commands inside subshells and brace groups. Group delimiters must no longer hide the command word or change how its target is classified. Loopback commands in either form must still return `false`. The classifier inspects the string without executing it.

## Decisions
- Treat shell grouping syntax as a command boundary for remote-host classification; quoted or escaped text and braces embedded in words are not grouping syntax. Keep the existing classification of command words and targets, including loopback. (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. (source: request)
- Reusable modules inside a codebase come before extracting a library. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- No hard limits on time, size or tries anywhere in Kogen; only soft targets. (source: request)
- Setup generates any stack that stack.menu covers, and learns what to run from stack.menu. There is no separate "starter" product. (source: request)

## Source comparison
- Addressed — The request diagnoses missing group boundaries in `initCommandParts` (`setup/init_remote_host.go:225-264`) and reports these four misses on main with `go test -v -run TestReproSubshellRemoteHost ./setup`. The current classifier signature and Init entry point are retained. The reported results below are superseded by the corresponding scenarios, each expecting `true`:
  - `cmd="(curl https://example.com)" -> false` maps to `initContactsRemoteHost("(curl https://example.com)")` in “Remote curl in a subshell”.
  - `cmd="(git clone https://github.com/org/repo.git)" -> false` maps to `initContactsRemoteHost("(git clone https://github.com/org/repo.git)")` in “Remote git clone in a subshell”.
  - `cmd="{ curl https://example.com; }" -> false` maps to `initContactsRemoteHost("{ curl https://example.com; }")` in “Remote curl in a brace group”.
  - `cmd="(ssh user@example.com id)" -> false` maps to `initContactsRemoteHost("(ssh user@example.com id)")` in “Remote ssh in a subshell”.
- Addressed — Both supplied loopback counterexamples are used verbatim in the final two scenarios. The Decisions preserve existing target rules, the five repository constraints and all scope exclusions. The necessary implementation and ordinary Go regression tests are outside the protected baseline; no change to project or model configuration is required.

## Tests
- Remote curl, Git clone and SSH in subshells and remote curl in a brace group return true: add the four acceptance inputs to the focused classifier coverage in `setup/init_remote_host_test.go` (regression)
- Loopback in either group form stays nonremote: add both loopback acceptance inputs to the focused classifier coverage in `setup/init_remote_host_test.go` (unit)
- Unrelated command and target classification remains unchanged: retain `TestInitContactsRemoteHost` and `TestInitValidatePullRemoteNames` in `setup/init_remote_host_test.go` (existing)

## Feasibility
- The existing `TestInitContactsRemoteHost` passed on Go 1.27.2 (probe exit 0). The configured Cucumber runner compiled an overlaid Go test helper and ran the real classifier against both literal loopback inputs. No command under classification was executed. The generated implementation overlays are scratch controls, not product edits; the correct overlay passed both existing focused tests and each wrong patch applied against it (probe exit 0).
- The final observer accepted both loopback results on the unchanged classifier (probe exit 0) and rejected both when the fixture expected the opposite boolean (probe exit 1 with both result assertions reached).
- evidence: {"id":"group-classification-observer","kind":"observer","inputs":[".kogen/intents/setup-remote-host-subshell-groups/acceptance.feature"],"observers":["features/steps/setup-remote-host-subshell-groups__detect.js","features/steps/setup-remote-host-subshell-groups__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"feature=.kogen/intents/setup-remote-host-subshell-groups/acceptance.feature; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^(IPv4 loopback curl in a subshell|Localhost curl in a brace group)$' \"$feature\" 2>&1) && printf '%s\\n' \"$out\" | grep -Fxq '2 scenarios (2 passed)' || { printf '%s\\n' \"$out\"; exit 2; }; printf '%s\\n' 'both loopback observations accepted'","exit":0,"output":"both loopback observations accepted\n"},{"name":"bad","command":"tmp=$(mktemp -d) || exit 2; trap 'rm -rf \"$tmp\"' EXIT; sed 's/the remote-host result is false$/the remote-host result is true/' .kogen/intents/setup-remote-host-subshell-groups/acceptance.feature > \"$tmp/bad.feature\" || exit 2; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^(IPv4 loopback curl in a subshell|Localhost curl in a brace group)$' \"$tmp/bad.feature\" 2>&1); status=$?; if [ \"$status\" -eq 1 ] && printf '%s\\n' \"$out\" | grep -Fxq '2 scenarios (2 failed)' && [ \"$(printf '%s\\n' \"$out\" | grep -F 'got \"remote-host=false' | grep -Fc 'want one remote-host=true line')\" -eq 2 ]; then printf '%s\\n' 'both inverted loopback expectations rejected'; exit 1; fi; printf '%s\\n' \"$out\"; exit 2","exit":1,"output":"both inverted loopback expectations rejected\n"}]}
