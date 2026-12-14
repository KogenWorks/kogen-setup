# Recognize replay drivers in subshell groups

Slug: setup-spec-driver-subshell-group
Model: not applicable — recognition maps shell text and tracked driver paths to a Boolean without persistent state.
Acceptance:
- .kogen/intents/setup-spec-driver-subshell-group/acceptance.feature
- features/steps/setup-spec-driver-subshell-group__discovery.js
- features/steps/setup-spec-driver-subshell-group__driver/discovery_test.go.txt

`initRunsDriver(text string, drivers []string) bool` must recognize a tracked replay driver in a subshell group. An unquoted, unescaped parenthesis no longer attaches to a command or driver word. The change is limited to recognition and regression coverage; no other behavior is removed.

## Decisions
- Treat unquoted, unescaped `(` and `)` outside comments as command boundaries, flushing and checking the current command just like `;`, `&`, `|`, and `\n`. Return `true` for both reported reproductions, each with the specified singleton driver list. (evidence: setup/init_spec.go) (source: request)
- Parentheses inside single or double quotes or comments do not split words or falsely match a driver. Quoted or escaped parentheses that are part of a driver word remain literal; comment contents remain inert. (evidence: setup/init_spec.go) (source: request)
- The same recognition applies to committed `package.json` scripts and Makefile recipes. Discovery reads the declarations without executing them and retains the existing `npm run` and `make` invocation forms. (evidence: setup/init_spec.go; setup/init_spec_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. The prohibition on added comments does not change handling of shell comments in input. (source: request)
- Reusable modules inside a codebase come before extracting a library. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. (source: request)
- Setup generates any stack that stack.menu covers, and learns what to run from stack.menu. There is no separate "starter" product. (source: request)

## Source comparison
- Addressed — Wanted 1–2: the reported `TestWakeRepro` calls for `setup/init_spec.go:240-292` are `initRunsDriver("(cd . && node spec/replay.js)", []string{"spec/replay.js"})` and `initRunsDriver("(sh spec/replay.sh)", []string{"spec/replay.sh"})`. The first two rows of “Discover grouped replay without splitting literal parentheses” run discovery on the exact command text and singleton driver paths. The adjacent redirection row distinguishes a closing boundary from just discarding the character. The first Decision states the direct Boolean result and boundary rule.
- Addressed — Wanted 3: the same scenario checks both quote styles with literal driver paths and with near matches that must not qualify. It excludes a replay mentioned only in a comment and preserves an escaped literal driver path; the second Decision preserves those literal/comment semantics.
- Addressed — Wanted 4: Tests identifies the `setup` regression coverage and the existing `go test ./...` suite. The acceptance scenario independently observes replay discovery through both declaration sources.
- Addressed — Not wanted and the four request Decisions: the scope excludes added comments, fallbacks, options, new libraries, agent instruction files, and changes to model calls or stack generation. No required outcome is omitted, conflicting, or superseded.

## Tests
- Unquoted parentheses delimit commands: extend `TestInitRunsDriver` in `setup/init_spec_test.go` with both reproductions using the exact singleton driver lists and the adjacent-redirection case (regression)
- Parentheses in either quote style, in comments or escaped do not introduce command boundaries: cover the scenario's literal and non-matching cases in `TestInitRunsDriver` in `setup/init_spec_test.go` (unit)
- Committed scripts and recipes qualify only when recognition finds a tracked driver: “Discover grouped replay without splitting literal parentheses” compares the exact discovery results (scenario)
- Existing replay recognition remains supported and the package tests pass under `go test ./...`: keep existing `TestInitRunsDriver` cases and the configured Go test check (existing)

## Feasibility
- Go 1.27.2 and the configured Node/Cucumber runner are available; the focused existing shared-bindings discovery test passed (probe exit 0, 10.2 s). Baseline `go test ./...` passed (probe exit 0, 77.3 s).
- The acceptance helper uses local Git fixture commits with a tracked `spec/model.qnt`, one driver, and one declaration per row. It calls `initDiscoverSpec` on the committed inputs; it does not run the declaration, its interpreter, or a model. The compiled test reads JSON rows on stdin and emits one `replay-results: ` line containing one ordered replay array per row. The observer requires actual discovery data, not just a successful exit. The focused good/bad fixture probe accepted real discovery results and rejected an unexpected replay after two matching results; the Go helper was gofmt-clean (probe exit 0, 21.9 s).
- The bounded correct and seven single-fault controls were generated from the tracked matcher (probe exit 0, 0.1 s).
- evidence: {"id":"discovery-observer","kind":"observer","inputs":[".kogen/intents/setup-spec-driver-subshell-group/observer-fixtures.json"],"observers":["features/steps/setup-spec-driver-subshell-group__discovery.js","features/steps/setup-spec-driver-subshell-group__driver/discovery_test.go.txt"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/setup-spec-driver-subshell-group__discovery.js .kogen/intents/setup-spec-driver-subshell-group/observer-fixtures.json good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/setup-spec-driver-subshell-group__discovery.js .kogen/intents/setup-spec-driver-subshell-group/observer-fixtures.json bad","exit":1,"output":"rejected\n"}]}
