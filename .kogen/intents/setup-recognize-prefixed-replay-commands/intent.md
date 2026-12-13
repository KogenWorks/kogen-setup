# Recognize prefixed replay commands

Slug: setup-recognize-prefixed-replay-commands
Model: not applicable — recognizing a replay driver in command text is a stateless filtering rule with no state transitions.
Acceptance:
- .kogen/intents/setup-recognize-prefixed-replay-commands/acceptance.feature
- features/steps/setup-recognize-prefixed-replay-commands__init.js
- features/steps/setup-recognize-prefixed-replay-commands__driver/driver_test.go.txt

Change `initRunsDriver` in `setup/init_spec.go` so that a package.json script or Makefile recipe counts as a replay command when it executes a tracked replay driver behind an environment assignment prefix (`NODE_ENV=test node spec/replay.js`), behind the `env` wrapper with assignments (`env CI=true node spec/replay.js`), or with interpreter flags before the script (`node --enable-source-maps spec/replay.js`). Discovery only reads the command text and executes nothing. The registered check stays the declared script or target, so qualification runs the complete declared command, including its environment and flags. A syntax check such as `node --check spec/replay.js`, an `echo` or `printf` of the path, a commented command and a mere mention are still not admitted. Retain the existing direct invocation and separator cases. Nothing is retired and no setting, option or fallback is added.

## Decisions
- Recognize three execution forms in a declared command's command position: leading `NAME=value` assignment words, the `env` wrapper followed by assignment words, and interpreter flags before the script operand; after the prefix the existing rule applies, so a driver run directly or as the first non-flag operand of a known interpreter qualifies. (decision: D1, round 1) (evidence: setup/init_spec.go; setup/init_spec_test.go) (source: request)
- Discovery only reads command text and executes nothing; the registered check remains the declared `npm run <script>` or `make <target>`, so the complete declared command, with its environment and flags, is what qualification runs. (decision: D2, round 1) (evidence: setup/init_spec.go; setup/init_test.go) (source: request)
- Do not admit syntax checks, echo or printf of the driver path, commented commands or mere mentions; an interpreter invocation carrying `--check`, `-c` or `-n` before its script operand is not an execution. (decision: D3, round 1) (evidence: setup/init_spec.go) (assumption: `-c` and `-n` are treated as syntax-check flags beside `--check`, as the same kind of non-executing invocation for the other listed interpreters) (source: request)
- Exercise the existing `specFixture` repository (`spec/replay.js` beside `spec/model.qnt`) through the real Init entry point with local recording `node` and `npm` stubs and real `make`, and observe the configured checks and what the stub recorded; retain the existing direct invocation and separator cases. (decision: D4, round 1) (evidence: setup/init_spec_test.go; setup/init_test.go) (source: request)
- No comments in new code, no fallbacks, no options and nothing beyond the three forms and their exclusions. (decision: D5, round 1) (source: request)

## Source comparison
- Addressed — Request Wanted 1: the three forms `NODE_ENV=test node spec/replay.js`, `env CI=true node spec/replay.js` and `node --enable-source-maps spec/replay.js` are registered for both package scripts and Make recipes, with the executions recorded by stubs carrying the declared environment and flags (scenario "Prefixed execution forms"). Discovery executes nothing and keeps the declared command (D1, D2).
- Addressed — Request Wanted 2: `node --check spec/replay.js`, echo, printf, commented commands and mentions stay out and record no execution (scenario "Syntax checks and mentions"; D3).
- Addressed — Request Wanted 3: the existing spec fixture and local recording stubs are used; direct invocation and separator cases are retained (scenario "Direct invocation and separators"; D4).
- Addressed — Request Not wanted: no comments, fallbacks or options (D5). Request Decisions (no library extraction, no AGENTS.md or GEMINI.md, no hard limits) are not affected by this change and add nothing.
- Omitted or conflicting: none. Superseded: only the single-operand interpreter rule, which becomes the first non-flag operand.

## Tests
- Prefixed forms are recognized and syntax checks and mentions are not: add rows to the table in TestInitRunsDriver in setup/init_spec_test.go for the three forms, `node --check spec/replay.js` and prefixed echo (unit)
- Registered through Init with the complete declared command executed, and rejected commands execute nothing: scenarios "Prefixed execution forms" and "Syntax checks and mentions" (scenario)
- Direct invocation and separator cases are retained: the existing TestInitRunsDriver rows and the scenario "Direct invocation and separators" (existing)

## Feasibility
- A scratch copy with the correct overlay ran the compiled helper through Init for 19 declared commands across both sources in 11.5 s and recorded real stub executions; six wrong overlays were each rejected by exactly the intended scenario's observer. The observer fixture holds values trimmed from that observed run (diagnostics omitted) and deliberately corrupted counterparts; the corrupted ones are synthetic controls, not product output.
- evidence: {"id":"registration-observer","kind":"observer","inputs":[".kogen/intents/setup-recognize-prefixed-replay-commands/observer-fixtures.json","features/steps/setup-recognize-prefixed-replay-commands__driver/driver_test.go.txt"],"observers":["features/steps/setup-recognize-prefixed-replay-commands__init.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/setup-recognize-prefixed-replay-commands__init.js --observer .kogen/intents/setup-recognize-prefixed-replay-commands/observer-fixtures.json good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/setup-recognize-prefixed-replay-commands__init.js --observer .kogen/intents/setup-recognize-prefixed-replay-commands/observer-fixtures.json bad","exit":1,"output":"rejected\n"}]}
