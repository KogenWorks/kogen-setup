# Detect remote SSH jump hosts

Slug: setup-remote-ssh-proxyjump-host
Model: not applicable — classification of a literal command has no state transitions.
Acceptance:
- .kogen/intents/setup-remote-ssh-proxyjump-host/acceptance.feature
- features/steps/setup-remote-ssh-proxyjump-host__classify.js
- features/steps/setup-remote-ssh-proxyjump-host__driver/overlay.json
- features/steps/setup-remote-ssh-proxyjump-host__driver/observe_test.go.txt

`initContactsRemoteHost(command string) bool` in `setup/init_remote_host.go` must return `true` when the literal SSH destination or any literal host supplied through `-J` is remote. Recognize separate `-J <jump>` and attached `-J` values and each host in a comma-separated chain; a jump's login and port do not affect its host classification. When the destination and all jump hosts are loopback, return `false`. The classifier reads command text without executing SSH, resolving addresses, or reading SSH configuration. Preserve existing behavior outside this change.

## Decisions
- Replace the treatment of `-J` as an opaque option value, not the existing destination classification or the treatment of other SSH options. (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go) (source: request)
- Reusable modules come before extracting a library. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)

## Source comparison
- Addressed — Request problem and Wanted 1: the reported `ssh -J <remote-host> 127.0.0.1 ...` defect returned `false` for `initContactsRemoteHost("ssh -J jump.example.com 127.0.0.1 true")` on `main` (`5668436`) with `go test -v -run TestReproRemote ./setup`. The first acceptance scenario exercises that exact command text against the real classifier and requires `true`. The next three cover the requested mixed chain, login/port, and attached forms.
- Addressed — Wanted 2 and 3: acceptance asserts `false` for the supplied all-loopback invocation, a loopback chain with a login and port, and an attached loopback jump. The Tests section requires corresponding native `setup` regression coverage.
- Superseded — the previous native and historical acceptance expectations that a remote jump with a loopback destination returns `false`. Update the native expectation to `true`; the new feature supersedes that historical scenario without editing the old Intent. A loopback jump still does not hide a remote destination. (evidence: setup/init_remote_host_test.go; .kogen/intents/setup-ssh-option-values/acceptance.feature)
- Addressed — Request Decisions and Not wanted: the Decisions above preserve both owner decisions and the narrow scope. The historical reproduction test name is evidence, not a required test name. No changes to the configured checks or protected baseline are needed. (evidence: .kogen/project.yaml)

## Tests
- Any remote jump makes the command remote with a loopback destination, including a remote hop after a loopback hop and the login/port and attached forms: update and extend `TestInitContactsRemoteHost` in `setup/init_remote_host_test.go`. (regression)
- All-loopback jumps and a loopback destination remain non-remote, including when a jump includes a login and port or uses an attached value: extend `TestInitContactsRemoteHost` in `setup/init_remote_host_test.go`. (unit)
- A loopback jump does not hide a remote destination: retain the existing `TestInitContactsRemoteHost` case. (existing)

## Feasibility
- Go 1.27.2 is available, and the focused loopback-jump/remote-destination unit subtest ran and passed. (probe: exit 0)
- The acceptance Go overlay resolved its helper from the repository root. The configured Cucumber runner, scoped to the supplied all-loopback invocation with the final step and helper bytes, reported one scenario passed. Command text is only passed as a literal argument to the test helper; neither the helper nor the classifier launches SSH. (probes: exit 0)
