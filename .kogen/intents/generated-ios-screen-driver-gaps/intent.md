# Fix generated iOS screen driver and test gaps

Slug: generated-ios-screen-driver-gaps
Model: not applicable — template text fixes and request/cleanup guards have no multi-step state machine beyond single-flag shutdown
Acceptance:
- .kogen/intents/generated-ios-screen-driver-gaps/acceptance.feature
- features/steps/generated-ios-screen-driver-gaps__steps.js

Fix four defects in the embedded `swift-swiftui-ios` screen templates and strengthen `TestCaptureScriptsGenerated` in `generate/generate_test.go` (a reference commit exists on branch `lab/screen-driver-gaps-20261225` as a convenience, while this Intent and its acceptance scenarios are the authority):

1. In `generate/templates/screen/driver.js`, reject a `/result` JSON body when it is an array or when it has neither a truthy `error` nor an array `elements`, resolving the pending command with an invalid-reply error (containing `invalid`) for both `launch` and `snapshot` instead of ignoring or returning the malformed body, while still ignoring stale replies with a mismatched `id`.
2. In `generate/templates/screen/driver.js`, set `stopping = true` before `killAll()` in the preparation catch handler so no sibling branch can spawn another process after preparation fails.
3. In `generate/templates/screen/driver/ScreenDriverUITests.swift`, require `SCREEN_CONTROL_URL` via `XCTUnwrap` to parse as a URL with a non-nil `host` (`?.host != nil`) instead of defaulting to an empty string, so missing, empty or hostless values fail the UI test run, while keeping `app.terminate()` inside `defer`.
4. In `generate/templates/screen/README.md`, state that an identifier that is `empty or duplicated` fails every sentence, and one that is absent or zero-sized fails every sentence except "is not shown", which passes when no non-zero element has that identifier.
5. In `generate/generate_test.go`, update `TestCaptureScriptsGenerated` for `swift-swiftui-ios` to verify:
   - generated `features/screen/driver.js` rejects array replies, requires `error` or an `elements` array, and sets `stopping = true` before `killAll()` in the preparation catch handler;
   - generated `features/screen/README.md` contains `Exact numbers and "same left edge"` and `empty or duplicated` (replacing the weaker `"same left edge"` and `"duplicated"` checks);
   - generated `features/screen/driver/ScreenDriverUITests.swift` calls `app.terminate()` inside `defer` and contains `?.host != nil` (replacing the standalone `"app.terminate()"` check).

Unchanged: the seven generated file paths, the sixteen sentence wordings and matching rules in `features/screen/steps.js`, `Host.swift`, `project.yml`, `load.js`, `generate.go`, the repository `README.md`, `scripts` files, other stacks, and refusals. Earlier Intents are history and the unit tests stay green.

## Decisions
- Validate /result JSON replies and stop sibling spawns on preparation failure in generate/templates/screen/driver.js (decision: D1, round 1) (constraint: Reject array replies and objects with neither a truthy error nor an array elements with an invalid-reply error for both launch and snapshot while ignoring stale wrong-id replies) (constraint: Set stopping = true before killAll() in the preparation catch handler so no sibling branch can spawn another process after preparation rejects) (evidence: generate/templates/screen/driver.js; generate/generate.go) (source: request)
- Require a host-bearing SCREEN_CONTROL_URL via XCTUnwrap in generate/templates/screen/driver/ScreenDriverUITests.swift (decision: D2, round 1) (constraint: Require SCREEN_CONTROL_URL via XCTUnwrap to parse as a URL with a non-nil host (?.host != nil) instead of defaulting to an empty string, while keeping app.terminate() inside defer) (evidence: generate/templates/screen/driver/ScreenDriverUITests.swift) (source: request)
- Align the identifier matching rule in generate/templates/screen/README.md with features/screen/steps.js (decision: D3, round 1) (constraint: State that an empty or duplicated identifier fails every sentence, and an absent or zero-sized identifier fails every sentence except "is not shown", which passes when no non-zero element has that identifier) (evidence: generate/templates/screen/README.md; generate/templates/screen/steps.js) (source: request)
- Strengthen TestCaptureScriptsGenerated in generate/generate_test.go for swift-swiftui-ios while leaving all other generated files, stacks, and tests unchanged (decision: D4, round 1) (constraint: Verify generated features/screen/driver.js rejects array replies, requires error or an elements array, and sets stopping = true before killAll() in the preparation catch handler; verify generated features/screen/README.md contains Exact numbers and "same left edge" and empty or duplicated; verify generated features/screen/driver/ScreenDriverUITests.swift calls app.terminate() inside defer and contains ?.host != nil) (constraint: Keep the seven generated file paths, sixteen sentence wordings and matching rules in features/screen/steps.js, Host.swift, project.yml, load.js, generate.go, README.md, scripts files, other stacks, refusals, and earlier Intents unchanged) (evidence: generate/generate_test.go; generate/generate.go; README.md) (source: request)

## Source comparison
- `generate/templates/screen/driver.js` (`/result` rejecting arrays and objects with neither truthy `error` nor array `elements` with an invalid-reply error, and `stopping = true` before `killAll()` in the preparation catch handler): addressed in D1, Tests, and acceptance scenarios 1 and 2.
- `generate/templates/screen/driver/ScreenDriverUITests.swift` (`SCREEN_CONTROL_URL` via `XCTUnwrap` with non-nil `host` and `?.host != nil`, plus `app.terminate()` inside `defer`): addressed in D2, Tests, and acceptance scenario 3.
- `generate/templates/screen/README.md` (`empty or duplicated` failing every sentence, absent or zero-sized failing every sentence except `"is not shown"`, and `Exact numbers and "same left edge"`): addressed in D3, Tests, and acceptance scenario 3.
- `generate/generate_test.go` (`TestCaptureScriptsGenerated` checking `features/screen/driver.js`, `features/screen/README.md`, and `features/screen/driver/ScreenDriverUITests.swift` for `swift-swiftui-ios`): addressed in D4, Tests, and acceptance scenario 3.
- Acceptance execution via `kogen-setup` `generate` for `swift-swiftui-ios` under `KOGEN_NODE` with shimmed `xcrun`, `xcodegen`, `xcodebuild`, and `plutil`, and unchanged files/stacks/refusals: addressed in D4 and acceptance scenarios 1, 2, and 3.

## Tests
- Generated `features/screen/driver.js` rejects array, empty-object, and non-array `elements` replies to `/result` with an invalid-reply error while resolving `elements` replies and rejecting `error` replies with that error: Cucumber acceptance scenario running generated `driver.js` under `KOGEN_NODE` with shimmed `xcrun`, `xcodegen`, `xcodebuild`, and `plutil` (scenario)
- Generated `features/screen/driver.js` sets `stopping = true` before `killAll()` in the preparation catch handler so failing `simctl bootstatus` kills the runner build and prevents `xcodebuild` from spawning after app `xcodegen` closes: Cucumber acceptance scenario running generated `driver.js` under `KOGEN_NODE` with shimmed tools (scenario)
- Generated `features/screen/README.md` and `features/screen/driver/ScreenDriverUITests.swift` contain the corrected identifier rule and host-checked `SCREEN_CONTROL_URL` unwrap with `defer` termination for named and unnamed `swift-swiftui-ios` commands: updated `TestCaptureScriptsGenerated` in `generate/generate_test.go` and Cucumber acceptance scenario (integration)
- `TestCaptureScriptsGenerated` fails when any of the four fixes, the `"same left edge"` tolerance wording, or `defer` termination is reverted: Cucumber acceptance scenario mutating temporary repo copies and running `go test ./generate -run TestCaptureScriptsGenerated` (regression)

## Proof size
The step file exceeds 500 lines because it exercises generated `driver.js` without a simulator using shimmed `xcrun`, `xcodegen`, `xcodebuild`, and `plutil`, a fake runner HTTP client for `/result` replies, a detached stdout-holder race fixture for `bootstatus` failure, and six temporary-copy revert checks for `TestCaptureScriptsGenerated`.

## Feasibility
- none
