# Recognize wrapper flags in remote host checks

Slug: setup-remote-host-prefix-options
Model: not applicable — classification is a stateless boolean result for a literal command string.
Acceptance:
- .kogen/intents/setup-remote-host-prefix-options/acceptance.feature
- features/steps/setup-remote-host-prefix-options__remote.js
- features/steps/setup-remote-host-prefix-options__driver/observe_test.go.txt

`initContactsRemoteHost(command string) bool` classifies literal shell text without running it. The detector must see the wrapped command even when `sudo`, `command`, or `time` has the execution flags below, rather than stop at the first option. A wrapped command that targets only loopback or a local path still returns `false`. Preserve the existing bare wrappers, `env` and assignment handling and all unrelated target rules. No comments, no fallbacks, no options, nothing beyond the requested outcomes; the flags are input syntax to recognize, not new Kogen settings.

## Decisions
- Recognize `sudo` options `-u USER`, `-g GROUP`, `-C NUM`, `-h HOST`, `-E`, `-H`, and `-n`, and recognize `-p` for `command` and `time`. Each separate operand belongs to its option, even if it looks like a command or host. For all three wrappers, `--` ends that wrapper's options. Consecutive supported options and wrappers remain transparent. Do not treat other modes such as `command -v` as wrapped execution. (source: request)
- Honor the explicit `true` result for the literal `origin` fetch when reached through `sudo` with supported options, without looking up Git configuration or generalizing named-fetch detection. Bare named fetches keep their existing result. (decision: D1, round 1) (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go) (assumption: the explicit sudo example changes only option-bearing sudo's classification of this named fetch, not the general rules for Git remote names) (source: request)
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. (source: request)
- Reusable modules inside a codebase come before extracting a library. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)

## Source comparison
- Addressed — The request reports `TestReproSudoFlags` on main `2e566d5`, where the prefix scan stopped at flags. The three opening scenarios exercise its exact inputs with the requested `true` results. The Decisions and the remaining remote scenarios cover the supplied option forms and their operand and end-of-options boundaries.
- Conflicting baseline, superseded in scope — The explicit `sudo -E git fetch origin` result differs from the current literal Git classification, which also returns `false` without the wrapper. The named-fetch decision and the two named-fetch scenarios separate the required sudo result from the retained bare result. This does not change remote lookup or add a new Git policy for other commands.
- Addressed — The request's loopback curl and local fetch inputs are preserved verbatim in acceptance; the `time` pair completes the requested remote/nonremote coverage for each wrapper. The Tests require Go unit coverage in `setup` separately from this acceptance observer.
- Addressed — The request's three repository decisions and all scope exclusions remain in Decisions and the scope above. No protected project configuration or model lineup needs to change; the classifier and its ordinary Go tests stay outside Acceptance.

## Tests
- Supported wrapper flags leave the literal remote command visible: extend `TestInitContactsRemoteHost` in `setup/init_remote_host_test.go` to cover the supplied flags, consuming option operands, and the reported sudo, command, and time remote cases (regression)
- Loopback and local targets stay nonremote behind flagged sudo, command, and time: add negative cases to `TestInitContactsRemoteHost` (unit)
- The specified option-bearing sudo named fetch changes without widening bare named fetch detection: cover both outcomes in `TestInitContactsRemoteHost` (unit)
- Existing command and target behavior stays intact: retain `TestInitContactsRemoteHost` and `TestInitValidatePullRemoteNames` coverage (existing)

## Feasibility
- Go 1.27.2 and the configured Node/Cucumber tools are available. The unchanged `TestInitContactsRemoteHost` passes. The acceptance helper uses the observed Go test overlay route in a scratch directory to call the real classifier and requires a single `remote-host=true` or `remote-host=false` result. It never executes the command strings and requires no Git fixture, credentials or network target.
- The final observer accepted the actual loopback result and rejected the same observation with the expected boolean inverted. These checks exercise the result assertion even though the remote cases are red on the unchanged tree.
- evidence: {"id":"remote-result-observer","kind":"observer","inputs":[".kogen/intents/setup-remote-host-prefix-options/acceptance.feature"],"observers":["features/steps/setup-remote-host-prefix-options__remote.js","features/steps/setup-remote-host-prefix-options__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"feature=.kogen/intents/setup-remote-host-prefix-options/acceptance.feature; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Sudo run-as user wraps loopback$' \"$feature\" 2>&1) && printf '%s\\n' \"$out\" | grep -Fxq '1 scenario (1 passed)' || { printf '%s\\n' \"$out\"; exit 2; }; printf '%s\\n' 'loopback observation accepted'","exit":0,"output":"loopback observation accepted\n"},{"name":"bad","command":"tmp=$(mktemp -d) || exit 2; trap 'rm -rf \"$tmp\"' EXIT; sed '/^  Scenario: Sudo run-as user wraps loopback$/,+2 s/returns false$/returns true/' .kogen/intents/setup-remote-host-prefix-options/acceptance.feature > \"$tmp/bad.feature\" || exit 2; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Sudo run-as user wraps loopback$' \"$tmp/bad.feature\" 2>&1); status=$?; if [ \"$status\" -eq 1 ] && printf '%s\\n' \"$out\" | grep -Fq 'got [\"false\"], want [\"true\"]; exit 0; remote-host=false'; then printf '%s\\n' 'inverted loopback expectation rejected'; exit 1; fi; printf '%s\\n' \"$out\"; exit 2","exit":1,"output":"inverted loopback expectation rejected\n"}]}
