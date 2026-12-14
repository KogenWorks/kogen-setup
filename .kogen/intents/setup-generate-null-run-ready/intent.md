# Treat null run_ready as omitted in generate

Slug: setup-generate-null-run-ready
Model: not applicable — one stateless check on a decoded menu field; no state worth modelling
Acceptance:
- .kogen/intents/setup-generate-null-run-ready/acceptance.feature
- features/steps/setup-generate-null-run-ready__generate.js

`generate.Generate` in `generate/generate.go:123` decodes `run_ready` of `starting_points[0]` as raw JSON and treats any non-nil value as a readiness object. An explicit JSON `"run_ready": null` decodes to the raw bytes `null`, so it reaches `parseRunReady` and the four-command recipe fails with exit 1 and `invalid run_ready` instead of running its `run` command normally. This was observed on `kogen-setup` main at `9a88bf22` with `go run ./cmd/kogen-setup generate --menu http://127.0.0.1:<port> demo myapp <dir>` against `{"starting_points":[{"commands":{"create":"mkdir {{app}}","build":"true","test":"true","run":"true"},"run_ready":null}]}`, which printed `{"exit":1,"path":null,"error":"invalid run_ready"}` and exited 1.

An explicit `"run_ready": null` on a four-command recipe (a named `commands` object or a list of exactly four strings) must behave identically to an omitted `run_ready`: the four commands run in order and generation returns exit 0 and the generated app path. A non-null malformed `run_ready` (a string, a number, an empty object, or a url that is not a loopback HTTP address with an explicit port) keeps failing with exit 1, a null path and the errors `invalid run_ready` or `invalid run_ready url`, before the target is created. Nothing is retired and nothing else changes.

## Decisions
- An explicit JSON `null` for `run_ready` is treated exactly like an omitted field, for named and four-string recipes alike; no other value is reinterpreted. (decision: D1, round 1) (evidence: generate/generate.go; generate/readiness.go) (source: request)
- Malformed non-null declarations keep their current errors: `invalid run_ready` for a string, a number or an empty object, and `invalid run_ready url` for a non-loopback url, each with exit 1, a null path and no target created. (decision: D2, round 1) (evidence: generate/generate.go; generate/readiness.go; generate/readiness_test.go) (source: request)
- The fix is one condition in `Generate`; `parseRunReady` keeps rejecting `null` when called directly (existing `nonobject` case), and no setting, flag, fallback or comment is added. (decision: D3, round 1) (evidence: generate/generate.go; generate/readiness_test.go) (source: request)
- The Go tests live in the `generate` package beside the existing readiness tests and cover both `"run_ready": null` succeeding (running the `run` command) and malformed non-null values failing through `Generate`. (decision: D4, round 1) (evidence: generate/readiness_test.go; generate/four_commands_test.go) (assumption: the builder chooses the test names, since acceptance must not depend on tests that do not yet exist) (source: request)
- The acceptance runs the built standalone program against a local menu server with real shell commands; the `run` command writes a marker file so that a skipped `run` is visible. (decision: D5, round 1) (evidence: features/steps/setup-honor-stack-menu-command-arrays__generate.js) (source: request)

## Source comparison
- Request 1 (explicit null identical to omitted, `run` runs normally): addressed by D1 and the scenario outline "An explicit null or an omitted run_ready runs the run command normally", for named and four-string recipes with null and omitted compared.
- Request 2 (malformed non-null values still fail with exit 1 and `invalid run_ready` / `invalid run_ready url`): addressed by D2 and the scenario outline "A malformed non-null run_ready still fails before anything is created" (string, number, empty object, non-loopback url, for both recipe forms).
- Request 3 (Go tests in `generate` for null succeeding and malformed failing): addressed by D4 and the Tests section.
- Quoted decisions (model calls through kogen-executor, modules before library, no AGENTS.md or GEMINI.md, stack.menu drives setup): no conflict; nothing here touches them.
- Not wanted (comments, fallbacks, options, anything beyond the outcomes): honoured by D3.

## Tests
- `"run_ready": null` is identical to omitted and runs the `run` command: Go test in generate/readiness_test.go calling `Generate` with a null `run_ready` for named and four-string recipes, plus the scenario outline "An explicit null or an omitted run_ready runs the run command normally" (unit)
- Malformed non-null `run_ready` still fails with `invalid run_ready` or `invalid run_ready url`: Go test in generate/readiness_test.go calling `Generate` with a string, a number, an empty object and a non-loopback url, plus the scenario outline "A malformed non-null run_ready still fails before anything is created" (unit)
- The existing validation, readiness and Phoenix tests stay: TestRunReadyValidation, TestReadinessRetriesIncompleteWrongResponses, TestPhoenixIgnoresRunReady (existing)

## Feasibility
- evidence: {"id":"null-run-ready-observer","kind":"observer","inputs":["features/steps/setup-generate-null-run-ready__generate.js"],"observers":["features/steps/setup-generate-null-run-ready__generate.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/setup-generate-null-run-ready__generate.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/setup-generate-null-run-ready__generate.js bad","exit":1,"output":"rejected\n"}]}
