# Recognize env chdir in remote host checks

Slug: setup-remote-env-chdir-option
Model: not applicable — the classifier returns a boolean for literal command text and has no persistent state.
Acceptance:
- .kogen/intents/setup-remote-env-chdir-option/acceptance.feature
- features/steps/setup-remote-env-chdir-option__remote.js
- features/steps/setup-remote-env-chdir-option__driver/observe_test.go.txt

`initContactsRemoteHost(command string) bool` classifies literal shell text without executing it. In `setup/init_remote_host.go`, `initPartsContactRemoteHost` must read the wrapped command rather than mistake a separate `env` directory operand for the command. Classify its actual target using the existing remote and loopback rules. Neither the directory nor the endpoint needs to exist.

## Decisions
- For `env -C <dir>` and `env --chdir <dir>`, skip exactly one separate directory operand. For `env -C<dir>` and `env --chdir=<dir>`, the directory is part of the option word; do not consume the command word. `--` ends option scanning for that `env` invocation; a following option-looking word is not another option for that invocation. (source: request)
- Keep existing `env -u` and `env --unset`, assignment handling and all unrelated wrapper and target classification behavior. (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. The listed flags are input syntax, not new Kogen options. (source: request)
- Reusable modules inside a codebase come before extracting a library. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. (source: request)
- Setup generates any stack that stack.menu covers, and learns what to run from stack.menu. There is no separate "starter" product. (source: request)

## Source comparison
- Addressed — Request problem and Wanted 1: the request reports a false negative on main (`078b493`) under `go test ./setup`. The current `env` branch consumes only the separate unset operands (`setup/init_remote_host.go:36-42`). The first Decision supersedes that behavior for the two separate directory forms, preserves the correct attached-form behavior, and ends option scanning at `--`. Acceptance covers all four forms and both sides of the terminator boundary.
- Addressed — Wanted 2: the separate short and long remote scenarios exercise `initContactsRemoteHost("env -C /tmp curl https://example.com")` and `initContactsRemoteHost("env --chdir /tmp curl https://example.com")`, respectively. The separate short loopback scenario preserves the exact counterexample; the other chdir spellings also retain the loopback result.
- Addressed — Wanted 3: Tests requires the `setup` unit regression and local/nonlocal coverage under the existing `go test ./...` check. Acceptance calls the actual classifier independently of the Build's unit tests and does not run a shell command or contact a target.
- Addressed — The four owner decisions and the Not wanted exclusions are retained in Decisions. No product behavior is deliberately omitted; the change and unit tests fit in the unprotected classifier and its ordinary test file. No change to the protected project settings, model lineup or existing acceptance bindings is required.

## Tests
- Separate chdir operands no longer hide a subsequent remote command: extend `TestInitContactsRemoteHost` in `setup/init_remote_host_test.go` with both supplied reproductions (evidence: setup/init_remote_host_test.go) (regression)
- Attached forms leave the command word available, and all four spellings preserve loopback classification: add the corresponding remote and loopback rows to `TestInitContactsRemoteHost` (evidence: setup/init_remote_host_test.go) (unit)
- The env terminator stops option scanning without discarding the following command: extend `TestInitContactsRemoteHost` with the two terminator cases (evidence: setup/init_remote_host_test.go) (unit)
- Existing command classification remains intact and the unit coverage passes under `go test ./...`: keep the existing tests and configured `go-test` check (evidence: setup/init_remote_host_test.go; .kogen/project.yaml) (existing)

## Feasibility
- Go 1.27.2, the configured Cucumber runner and the Go test overlay work in scratch. The unchanged focused classifier test and `GOFLAGS=-trimpath go test ./...` passed; the new helper matched gofmt and the step passed Node's syntax check. The overlay calls the real classifier on each single string, with no application scaffold, Git fixture or network target.
- The correct control and seven wrong-control patches were generated against the inspected classifier and each patch applied in a scratch `git apply --check`. The observer control captured a real loopback boolean; an initial draft diagnostic check expected an unindented line and did not recognize Cucumber's failure output. The final check requires that the actual assertion report reject the inverted boolean, rather than treating a fixture or process failure as rejection.
- evidence: {"id":"remote-env-chdir-observer","kind":"observer","inputs":[".kogen/intents/setup-remote-env-chdir-option/acceptance.feature"],"observers":["features/steps/setup-remote-env-chdir-option__remote.js","features/steps/setup-remote-env-chdir-option__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"feature=.kogen/intents/setup-remote-env-chdir-option/acceptance.feature; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Separate short option wraps a loopback command$' \"$feature\" 2>&1) && printf '%s\\n' \"$out\" | grep -Fxq '1 scenario (1 passed)' || { printf '%s\\n' \"$out\"; exit 2; }; printf '%s\\n' 'loopback observation accepted'","exit":0,"output":"loopback observation accepted\n"},{"name":"bad","command":"tmp=$(mktemp -d) || exit 2; trap 'rm -rf \"$tmp\"' EXIT; sed '/^  Scenario: Separate short option wraps a loopback command$/,+1 s/returns false$/returns true/' .kogen/intents/setup-remote-env-chdir-option/acceptance.feature > \"$tmp/bad.feature\" || exit 2; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require 'features/steps/*.js' --format progress --name '^Separate short option wraps a loopback command$' \"$tmp/bad.feature\" 2>&1); status=$?; if [ \"$status\" -eq 1 ] && printf '%s\\n' \"$out\" | grep -Fq 'got [\"false\"], want [\"true\"]; exit 0' && printf '%s\\n' \"$out\" | grep -Fq 'remote-host=false'; then printf '%s\\n' 'inverted loopback expectation rejected'; exit 1; fi; printf '%s\\n' \"$out\"; exit 2","exit":1,"output":"inverted loopback expectation rejected\n"}]}
