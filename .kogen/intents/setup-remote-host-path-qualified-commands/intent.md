# Detect path-qualified remote commands

Slug: setup-remote-host-path-qualified-commands
Model: not applicable — the classifier returns a boolean for a command string and has no state transition.
Acceptance:
- .kogen/intents/setup-remote-host-path-qualified-commands/acceptance.feature
- features/steps/setup-remote-host-path-qualified-commands__classify.js
- features/steps/setup-remote-host-path-qualified-commands__driver/observe_test.go.txt

Replace literal word matching in `initPartsContactRemoteHost` in `setup/init_remote_host.go` with matching by base command name for unquoted literal path-qualified command and wrapper words. `initContactsRemoteHost(command string) bool` reports whether the command text contacts a remote host under the existing target rules. It classifies text without executing commands, checking whether executables exist, resolving hosts, or contacting the network. Recognize `"curl"`, `"wget"`, `"git"`, `"ping"`, `"nc"`, `"telnet"`, `"ssh"`, and the wrappers `"sudo"`, `"env"`, `"command"`, `"time"` in both bare and path-qualified form. Apply the same rules through successive wrappers. The wrapper options, assignments, command arguments, and targets keep their existing meanings. Invocations targeting only `localhost`, `127.0.0.1`, `::1`, `0.0.0.0` or a local path still return `false`.

## Decisions
- Match unquoted literal command and wrapper words by the base name of absolute or relative paths; do not interpret quoted words or change assignment, option, or target classification. (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go) (source: request)
- Reusable modules inside a codebase come before extracting a library. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)

## Source comparison
- Addressed — The request reports four `false` results on `main` (`ea57dc2`) in `go test -v ./setup -run TestReproPathQualifiedRemoteHost`. Acceptance exercises those exact curl, ssh, git, and env inputs through the actual classifier with the requested `true` results. The wget, ping, and sudo scenarios preserve the other exact Wanted 2 inputs.
- Superseded — The raw command and wrapper matches in `setup/init_remote_host.go` are replaced only for unquoted literal command and wrapper words. The remote scenarios also cover nc, telnet, command, and time to complete Wanted 1; the quoted-word and assignment scenarios check that path matching does not turn those words into executable names.
- Addressed — The nonremote scenarios cover each of the four specified loopback spellings and both a local Git path and a file URL, including path-qualified wrapper and network commands. The Tests require Go unit coverage in `setup/` in addition to the protected acceptance observer, as requested in Wanted 4.
- Addressed — Both repository decisions and the scope exclusions remain in Decisions. The production classifier and its ordinary Go tests are outside Acceptance; no protected project configuration or model lineup edits are needed.

## Tests
- Absolute and relative command paths reach the existing remote classifier rules for all seven named network commands, including the reported reproductions: add path-qualified cases in `setup/init_remote_host_test.go` (regression)
- Path-qualified sudo, env, command, and time expose the remote commands they wrap, including chains and the reported env reproduction: add path-qualified wrapper cases in `setup/init_remote_host_test.go` (regression)
- Loopback and local targets remain nonremote through path-qualified commands and wrappers: add nonremote cases in `setup/init_remote_host_test.go` (unit)
- Quoted command and wrapper words and assignments are not reinterpreted as literal executable paths: add boundary cases in `setup/init_remote_host_test.go` (unit)
- Existing bare command, wrapper option, and argument behavior remains intact: retain `TestInitContactsRemoteHost` in `setup/init_remote_host_test.go` (existing)

## Feasibility
- Go 1.27.2 and the configured Node/Cucumber runner are available; the unchanged `TestInitContactsRemoteHost` passed (probe: exit 0). The acceptance observer builds a temporary Go test binary for `./setup`, with the Go helper supplied through a test overlay; it passes the scenario's command as text and requires exactly one `remote-host=true` or `remote-host=false` result. The helper never runs that command.
- The protected observer accepted the actual localhost observation and rejected the same observation with the expected boolean inverted (scratch probes: good exit 0, bad exit 1). The proof patches apply in sequence to the inspected baseline in a scratch tree (probe: exit 0).
- evidence: {"id":"remote-result-observer","kind":"observer","inputs":[".kogen/intents/setup-remote-host-path-qualified-commands/acceptance.feature"],"observers":["features/steps/setup-remote-host-path-qualified-commands__classify.js","features/steps/setup-remote-host-path-qualified-commands__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"feature=.kogen/intents/setup-remote-host-path-qualified-commands/acceptance.feature; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Absolute curl targets localhost$' \"$feature\" 2>&1) && printf '%s\\n' \"$out\" | grep -Fxq '1 scenario (1 passed)' || { printf '%s\\n' \"$out\"; exit 2; }; printf '%s\\n' 'loopback observation accepted'","exit":0,"output":"loopback observation accepted\n"},{"name":"bad","command":"tmp=$(mktemp -d) || exit 2; trap 'rm -rf \"$tmp\"' EXIT; sed '/^  Scenario: Absolute curl targets localhost$/,+2 s/returns false$/returns true/' .kogen/intents/setup-remote-host-path-qualified-commands/acceptance.feature > \"$tmp/bad.feature\" || exit 2; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Absolute curl targets localhost$' \"$tmp/bad.feature\" 2>&1); status=$?; if [ \"$status\" -eq 1 ] && printf '%s\\n' \"$out\" | grep -Fq 'got [\"false\"], want [\"true\"]; exit 0; remote-host=false'; then printf '%s\\n' 'inverted loopback expectation rejected'; exit 1; fi; printf '%s\\n' \"$out\"; exit 2","exit":1,"output":"inverted loopback expectation rejected\n"}]}
