# Recognize env options before replay drivers

Slug: setup-spec-driver-env-options
Model: not applicable — recognition is a stateless mapping from command text and tracked driver paths to a Boolean.
Acceptance:
- .kogen/intents/setup-spec-driver-env-options/acceptance.feature
- features/steps/setup-spec-driver-env-options__discovery.js
- features/steps/setup-spec-driver-env-options__driver/discovery_test.go.txt

In `setup/init_spec.go`, make `initRunsDriver(text string, drivers []string) bool` recognize tracked driver execution after the listed `env` options. Today the `env` prefix recognizes assignments only, so both `package.json` scripts and Makefile recipes can miss actual replay commands. Discovery still inspects committed declarations and does not execute them; recognized declarations retain their existing script or target invocation for normal qualification. Existing environment assignments, direct and interpreter-driven replay recognition, and non-execution exclusions stay supported. Nothing is retired.

## Decisions
- After `env`, recognize `-i`, `--ignore-environment`, `-u VAR`, `--unset VAR`, and `--unset=VAR`; a separate unset operand is part of its option, and `--` ends option recognition. Existing assignment and command recognition still apply to the remainder. (evidence: setup/init_spec.go; setup/init_spec_test.go) (source: request)
- Commands that do not execute a tracked driver still return `false`; Node inline evaluation is not a replay. Both declaration sources use the same rule and retain their existing replay command form. (evidence: setup/init_spec.go; setup/init.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. The specified `env` options are command text to recognize, not a new Kogen setting. (source: request)
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. (source: request)
- Reusable modules inside a codebase come before extracting a library. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- No hard limits on time, size or tries anywhere in Kogen; only soft targets. (source: request)
- Setup generates any stack that stack.menu covers, and learns what to run from stack.menu. There is no separate "starter" product. (source: request)

## Source comparison
- Addressed — Wanted 1–4 and the standalone terminator reproduction: the first five rows of “Discover replay behind env options” preserve the exact command texts and tracked paths. They observe those declarations through `initDiscoverSpec` after reading the committed tree, covering both call sites for `initRunsDriver`. The prior assignment-only recognition is expanded, not removed.
- Addressed — Wanted 5: the final row preserves the exact inline Node command with a tracked driver present and requires an empty replay list. Existing assignment and execution recognition stay covered by `TestInitRunsDriver`.
- Addressed — Not wanted and repository decisions: the change is limited to recognition and its regression coverage; no provider, generator, configuration, or dependency change. No omitted or conflicting behavior.

## Tests
- Supported env options and the standalone terminator allow replay, and inline Node evaluation does not: extend the existing `TestInitRunsDriver` table in `setup/init_spec_test.go` with the acceptance inputs and tracked paths (regression)
- Committed package scripts and Makefile recipes are included only when they execute a tracked driver: “Discover replay behind env options” checks exact discovered replay lists for each fixture (scenario)
- Existing env assignments and replay execution rules remain supported: keep the existing `TestInitRunsDriver` cases (existing)

## Feasibility
- Go 1.27.2 compiled the focused discovery helper with a test overlay. Local Git fixtures use tracked `spec/model.qnt`, the listed driver files, and the declared script or recipe; no interpreter, model provider, or replay runtime is called by discovery. The helper emits one JSON record per fixture with `source`, `command`, and an ordered `replay` array. The unchanged discovery helper run emitted empty replay arrays for both the probed valid Python replay and the Node inline evaluation. The observer fixtures record the corresponding full-table runs with a scratch correct overlay and with only the inline-evaluation exclusion broken.
- evidence: {"id":"discovery-observer","kind":"observer","inputs":[".kogen/intents/setup-spec-driver-env-options/observer-fixtures.json","features/steps/setup-spec-driver-env-options__driver/discovery_test.go.txt"],"observers":["features/steps/setup-spec-driver-env-options__discovery.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/setup-spec-driver-env-options__discovery.js .kogen/intents/setup-spec-driver-env-options/observer-fixtures.json good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/setup-spec-driver-env-options__discovery.js .kogen/intents/setup-spec-driver-env-options/observer-fixtures.json bad","exit":1,"output":"rejected\n"}]}
