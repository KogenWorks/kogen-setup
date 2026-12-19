# Let init read tracked files for any stack

Slug: init-finds-checks-for-any-stack
Model: not applicable — init adds read-only committed file lookup to the setup conversation and a summary warning when no checks are configured; no new persistent state or interacting state transitions
Acceptance:
- .kogen/intents/init-finds-checks-for-any-stack/acceptance.feature
- features/steps/init-finds-checks-for-any-stack__init.js

`kogen init` works out a repository's setup, build, and test commands regardless of stack without adding any list of known stacks, manifest names, or per-language commands. In `setup/init.go`, `initConverse` exposes Kogen's generic `read_file` tool alongside `submit_configuration` (via `InitToolDefinitions(SubmitConfigurationTool, tools.ReadFileTool)`). The initial user prompt already includes `# Tracked files`, and when the agent calls `read_file` with a relative path, init answers with the committed bytes of that tracked file at `HEAD` (rejecting empty, absolute, escaping, or untracked paths with an `error:` string). File-reading turns do not consume the 2-attempt retry limit for missing or invalid `submit_configuration` calls. Update `setup/prompts/init.md` to tell the agent it may call `read_file` on any tracked file to inspect manifests, build files, or scripts, and regenerate `setup/testdata/prompts_golden.json` accordingly.

Proposed commands continue to be verified on a copy of the committed tree; any command that exits non-zero is left out of `.kogen/project.yaml` and named with its failure on the `Left out:` summary line. When `initConfigure` ends with zero configured checks (whether none were proposed or none passed), init prints `Warning: no checks configured for this repository` on stdout right after the `Commit:` line and before the `Next:` lines, while keeping exit status 0 and leaving empty-repository and already-initialized outputs unchanged. Existing behaviour for repositories that work today (such as `mix.exs` and `package.json`) stays unchanged.

## Decisions
- Expose Kogen's generic read_file tool alongside submit_configuration in setup/init.go initConverse, answering read_file calls with committed tracked file bytes at HEAD while keeping the 2-attempt retry limit for missing or invalid submit_configuration calls (decision: D1, round 1) (constraint: Never add a list of known stacks, manifest names, or per-language commands) (constraint: Read only committed tracked files at HEAD and reject absolute, escaping, or untracked paths) (evidence: setup/init.go; setup/policy.go; setup/prompts/init.md) (source: request)
- Keep exit status 0 when no checks are configured and print the clearly marked warning line "Warning: no checks configured for this repository" on stdout in initConfigure right before the Next lines (decision: D2, round 1) (constraint: Print the warning whenever initConfigure ends with zero configured checks) (constraint: Leave empty-repository and already-initialized outputs unchanged) (evidence: setup/init.go; contract/exit_test.go; contract/files_test.go; .kogen/intents/k-setup-protect-left-out-reason/acceptance.feature) (source: request)
- Preserve existing deterministic detection, source preloading, verification, and configuration rendering for repos with known manifests such as mix.exs and package.json (decision: D3, round 1) (constraint: Repos with mix.exs or package.json and the same stand-in agent answers produce the exact same .kogen/project.yaml as before) (evidence: setup/init.go; contract/files_test.go; setup/init_test.go) (source: request)

## Source comparison
- Addressed: non-known-stack repos (such as the motivating SwiftUI/XcodeGen example with `project.yml`, `xcodegen generate`, `xcodebuild build ...`, and `xcodebuild test ...`) get checks after the init agent reads their manifest via `read_file` and proposed commands pass verification (scenario "A repo with none of the known files still gets checks").
- Addressed: the init agent receives the repo's tracked file names and can read any tracked file by path at HEAD (scenario "The agent can see what the repo contains").
- Addressed: a proposed check that exits non-zero is omitted from `.kogen/project.yaml` and named with its failure in the summary (scenario "A proposed command that fails is not written").
- Addressed: when no check is proposed or none passes, init prints a clearly marked warning that the repo has no checks instead of a normal-looking summary (scenario "Nothing found is said plainly"; earlier intent `k-setup-protect-left-out-reason` updated for the new warning line).
- Addressed: repos with `mix.exs` or `package.json` and the same stand-in agent answers produce the same written configuration as before (scenario "Repos that work today are unchanged").
- Omitted: no new list of stacks, manifest names, or per-language commands is added.

## Tests
- Read-file path validation and committed-HEAD lookup in `initReadTrackedFile` accepts tracked relative paths and rejects absolute, escaping, and untracked paths: add unit tests in `setup/init_test.go` (unit)
- Multi-turn `read_file` followed by `submit_configuration` in `initConverse` succeeds without consuming invalid-submission retries and exposes both tools: add integration test in `setup/init_test.go` and update `contract/request_test.go` and `setup/init_test.go` tool-list assertions (integration)
- Updated init prompt instructions for `read_file` match the recorded golden: regenerate `setup/testdata/prompts_golden.json` so `setup/policy_golden_test.go` and `contract/policy_test.go` pass (unit)
- Zero-check summary warning printed on fresh init when no checks are proposed or none pass, while empty and already-initialized repos stay unchanged: update exact stdout expectations in `contract/files_test.go`, `setup/init_test.go`, `setup/init_no_tests_test.go`, and `setup/init_no_tests_runners_test.go` (integration)
- End-to-end init behaviour for unknown stacks, tracked-file visibility, failing checks, zero-check warning, and unchanged known stacks through `./cmd/kogen-setup`: acceptance scenarios in `.kogen/intents/init-finds-checks-for-any-stack/acceptance.feature` (scenario)
- Existing verification, isolation, and known-stack detection rules remain intact: remaining tests in `setup/` and `contract/` pass unchanged (existing)

## Feasibility
- evidence: {"id":"init-any-stack-observer","kind":"observer","inputs":["features/steps/init-finds-checks-for-any-stack__init.js"],"observers":["features/steps/init-finds-checks-for-any-stack__init.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/init-finds-checks-for-any-stack__init.js --control good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/init-finds-checks-for-any-stack__init.js --control bad","exit":1,"output":"rejected\n"}]}
