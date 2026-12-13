# Recognize Mix run replay targets

Slug: discover-mix-run-replay-driver
Model: not applicable — recognizing a replay driver in recipe text is a stateless filtering rule with no state transitions.
Acceptance:
- .kogen/intents/discover-mix-run-replay-driver/acceptance.feature
- features/steps/discover-mix-run-replay-driver__replay.js
- features/steps/discover-mix-run-replay-driver__driver/driver_test.go.txt

Change `initRunsDriver` in `setup/init_spec.go` so that a Makefile recipe (or package.json script) counts as a replay command when it runs `mix run` on a tracked replay driver beside a Quint model, for example a Makefile target `replay` whose recipe is `mix run spec/replay.exs`. Init then returns `make replay`, or `make <name>` when the target has another name, through discovery of the committed tree. Existing recognition stays: `elixir spec/replay.exs` and the other direct and interpreter forms, and the rejection of `echo mix run spec/replay.exs`, of a different file and of a driver that is not tracked. Nothing is retired and no setting, option or fallback is added.

## Decisions
- `mix run` followed by the script operand is an interpreter invocation of the driver, with the same flag handling as the other interpreters: the driver is the first non-flag operand after `run`, and `--check`, `-c` and `-n` before it still mean no execution. (decision: D1, round 1) (evidence: setup/init_spec.go; setup/init_spec_test.go) (source: request)
- Only the `run` subcommand of `mix` counts; the registered check stays the declared `make <target>` or `npm run <script>`, so qualification runs the complete declared command. (decision: D2, round 1) (evidence: setup/init_spec.go) (source: request)
- Discovery reads the committed tree only: a driver that exists only in the worktree, a different file or a printed path does not create a replay check. (decision: D3, round 1) (evidence: setup/init_spec.go; setup/init_spec_test.go) (source: request)
- The acceptance drives the real `initTrackedManifests` and `initDiscoverSpec` on a real committed Git fixture and reads the discovered replay commands and the replay checks `initSpec.checks` builds from them; it does not run `mix` or `make`. (decision: D4, round 1) (evidence: setup/init_spec_test.go; setup/init_test.go) (assumption: discovery plus the checks it implies are the "Init returns" observable; qualification of the command by running it is unchanged and not re-proved here) (source: request)
- No comments in new code, no fallbacks, no options and nothing beyond the outcomes above. (decision: D5, round 1) (source: request)

## Source comparison
- Addressed — Request: the Makefile target `replay` running `mix run spec/replay.exs` with a tracked `spec/replay.exs` beside `spec/model.qnt` yields `make replay`, and a target of another name yields `make <name>` (scenario "Mix run replay targets"; D1, D3).
- Addressed — Request: `elixir spec/replay.exs` stays recognized (scenario "Mix run replay targets"); `echo mix run spec/replay.exs`, a different file and an untracked driver create no replay check (scenario "Not a replay run"; D3).
- Addressed — Request: no comments, fallbacks or options (D5). The Request's listed Room decisions (no library extraction, no AGENTS.md or GEMINI.md, no hard limits, setup covers stack.menu stacks) do not affect this change and add nothing.
- Omitted or conflicting: none.

## Tests
- `mix run` on a tracked driver is recognized and `echo mix run`, a different file and an untracked driver are not: add rows to the table in TestInitRunsDriver in setup/init_spec_test.go (unit)
- Init discovery over a committed tree returns `make replay` and `make <other name>` for the Mix invocation and nothing for the rejected forms: scenarios "Mix run replay targets" and "Not a replay run" (scenario)
- Existing recognition is retained: the existing TestInitRunsDriver rows and the `elixir spec/replay.exs` row (existing)

## Feasibility
- evidence: {"id":"discovery-observer","kind":"observer","inputs":[".kogen/intents/discover-mix-run-replay-driver/observer-fixtures.json","features/steps/discover-mix-run-replay-driver__driver/driver_test.go.txt"],"observers":["features/steps/discover-mix-run-replay-driver__replay.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/discover-mix-run-replay-driver__replay.js --observer .kogen/intents/discover-mix-run-replay-driver/observer-fixtures.json good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/discover-mix-run-replay-driver__replay.js --observer .kogen/intents/discover-mix-run-replay-driver/observer-fixtures.json bad","exit":1,"output":"rejected\n"}]}
