# Remove repeated no-checks warning from init

Slug: init-summary-without-repeated-warning
Model: not applicable — removing one summary line from init output introduces no new state or state transitions
Acceptance:
- .kogen/intents/init-summary-without-repeated-warning/acceptance.feature
- features/steps/init-summary-without-repeated-warning__init.js

`kogen init` removes the `Warning: no checks configured for this repository` line (`initNoChecksWarning`) that commit `30e5ec7` (`init-finds-checks-for-any-stack`) added to `initConfigure` in `setup/init.go` after the `Commit:` line. When no checks are configured, init exits 0 and prints its earlier summary using the existing `Checks: none found` (or `Checks: none passed` when checks were left out) line and `Next: add the project's checks to commands.checks in .kogen/project.yaml` after `Commit:`, with no line starting with `Warning:`.

Everything else from `init-finds-checks-for-any-stack` stays: the tracked-file list sent to the init agent session, `read_file` for committed tracked files at `HEAD`, and their tests. Exact stdout expectations in `setup/init_test.go`, `setup/init_no_tests_test.go`, `setup/init_no_tests_runners_test.go`, and `contract/files_test.go` are updated to remove the `Warning:` line, and protected earlier acceptance files for `init-finds-checks-for-any-stack` and `k-setup-protect-left-out-reason` are updated via `protected-changes.json` so "Nothing found is said plainly" is verified by the existing summary lines instead of the removed warning line.

## Decisions
- Remove initNoChecksWarning and its s.Puts call from initConfigure in setup/init.go so init prints no Warning line when no checks are configured (decision: D1, round 1) (constraint: Print only Next: add the project's checks to commands.checks in .kogen/project.yaml between Commit: and any readiness lines when acceptance is configured and no checks are found) (constraint: Emit no line starting with Warning:) (evidence: setup/init.go; setup/init_test.go; setup/init_no_tests_test.go; setup/init_no_tests_runners_test.go; contract/files_test.go) (source: request)
- Keep the existing Checks: none found and Checks: none passed summary lines and initNextChecks line as the plain zero-check report, and preserve the tracked-file list and read_file tool added in init-finds-checks-for-any-stack (decision: D2, round 1) (constraint: Keep the tracked-file list in the init prompt, committed-HEAD read_file handling, and their tests) (constraint: Update protected earlier acceptance files for init-finds-checks-for-any-stack and k-setup-protect-left-out-reason via protected-changes.json so every other assertion stays equally strict) (evidence: setup/init.go; features/steps/init-finds-checks-for-any-stack__init.js; .kogen/intents/init-finds-checks-for-any-stack/acceptance.feature; .kogen/intents/init-finds-checks-for-any-stack/controls.json; .kogen/intents/k-setup-protect-left-out-reason/acceptance.feature) (source: request)

## Source comparison
- Addressed: init with no checks exits 0 and prints only `Next: add the project's checks to commands.checks in .kogen/project.yaml` after `Commit:`, with no line starting with `Warning:` (scenario "Init with no checks prints the earlier summary").
- Addressed: zero-check output still plainly reports `Checks: none found` and `Next: add the project's checks to commands.checks in .kogen/project.yaml` (scenario "Nothing found is still said plainly").
- Addressed: tracked-file list in the init prompt, `read_file` for tracked files, and writing a passing proposed check in a repo without any of the six preloaded source files remain intact (scenario "The rest of the earlier change is kept").
- Addressed: narrow updates in `setup/init.go`, `setup/init_test.go`, `setup/init_no_tests_test.go`, `setup/init_no_tests_runners_test.go`, `contract/files_test.go`, and exact protected replacements for `features/steps/init-finds-checks-for-any-stack__init.js`, `.kogen/intents/init-finds-checks-for-any-stack/acceptance.feature`, `.kogen/intents/init-finds-checks-for-any-stack/controls.json`, and `.kogen/intents/k-setup-protect-left-out-reason/acceptance.feature`.

## Tests
- Init summary with no checks omits the Warning line and prints only the Next line after Commit: update stdout expectations in `setup/init_test.go`, `setup/init_no_tests_test.go`, `setup/init_no_tests_runners_test.go`, and `contract/files_test.go` (integration)
- End-to-end init summary without Warning line, plain zero-check reporting, and preserved tracked-file list with passing proposed check through `./cmd/kogen-setup`: acceptance scenarios in `.kogen/intents/init-summary-without-repeated-warning/acceptance.feature` (scenario)
- Existing tracked-file `read_file` lookup, multi-turn conversation, and known-stack init behavior remain intact: existing tests in `setup/` and `contract/` pass unchanged (existing)

## Feasibility
- evidence: {"id":"init-summary-observer","kind":"observer","inputs":["features/steps/init-summary-without-repeated-warning__init.js"],"observers":["features/steps/init-summary-without-repeated-warning__init.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/init-summary-without-repeated-warning__init.js --control good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/init-summary-without-repeated-warning__init.js --control bad","exit":1,"output":"rejected\n"}]}
