# Recognize Deno and Bun run replay targets

Slug: discover-typescript-run-replay-drivers
Model: not applicable — recognizing a replay driver in recipe text is a stateless filtering rule with no state transitions.
Acceptance:
- .kogen/intents/discover-typescript-run-replay-drivers/acceptance.feature
- features/steps/discover-typescript-run-replay-drivers__replay.js
- features/steps/discover-typescript-run-replay-drivers__driver/driver_test.go.txt

Change `initRunsDriver` in `setup/init_spec.go` so that a package.json script or a Makefile recipe counts as a replay command when it runs `deno run` or `bun run` on a tracked replay driver beside a Quint model. With committed `spec/model.qnt` and `spec/replay.ts`, a package.json script `verify-spec` and a Makefile target `audit` that each run `deno run spec/replay.ts` give the discovered replay commands `npm run verify-spec` and `make audit`; `bun run spec/replay.ts` gives the same. Existing recognition stays: direct `tsx spec/replay.ts`, `mix run spec/replay.exs` and the other interpreter forms, and the rejection of a printed command, `deno check`, a different script and an untracked driver. Nothing is retired. No runtime requirement, setting, option or fallback is added, and qualification of replay commands is unchanged.

## Decisions
- `deno run` and `bun run` followed by the script operand are interpreter invocations of the driver, with the same flag handling as the other interpreters: the driver is the first non-flag operand after `run`, and `--check`, `-c` and `-n` before it still mean no execution. (decision: D1, round 1) (evidence: setup/init_spec.go; setup/init_spec_test.go) (source: request)
- Only the `run` subcommand counts for `deno` and `bun`; other subcommands such as `deno check` do not, and `bun <script>` and `deno <script>` without `run` keep their current recognition. The registered check stays the declared `npm run <script>` or `make <target>`, so qualification runs the complete declared command. (decision: D2, round 1) (evidence: setup/init_spec.go) (source: request)
- Discovery reads the committed tree only: a driver that exists only in the worktree, a different file or a printed command does not create a replay command. (decision: D3, round 1) (evidence: setup/init_spec.go; setup/init_spec_test.go) (source: request)
- The acceptance drives the real `initTrackedManifests` and `initDiscoverSpec` on a real committed Git fixture holding both the package.json script and the Makefile target, and reads the discovered replay commands and the replay checks `initSpec.checks` builds from them; it does not run `deno`, `bun`, `npm` or `make`, so no new runtime is required. (decision: D4, round 1) (evidence: setup/init_spec_test.go; setup/init_test.go; .kogen/intents/discover-mix-run-replay-driver/intent.md) (assumption: discovery plus the checks it implies are the "Init discovers" observable; qualification of the command by running it is unchanged and not re-proved here) (source: request)
- No comments in new code, no fallbacks, no options and nothing beyond the outcomes above. (decision: D5, round 1) (source: request)

## Source comparison
- Addressed — Request: package.json script `verify-spec` and Makefile target `audit` running `deno run spec/replay.ts` or `bun run spec/replay.ts` with tracked `spec/model.qnt` and `spec/replay.ts` give `npm run verify-spec` and `make audit` (scenario "Deno and Bun run replay drivers"; D1, D4).
- Addressed — Request: direct `tsx spec/replay.ts` and Mix replay stay recognized (scenario "Deno and Bun run replay drivers").
- Addressed — Request: `echo deno run`, `echo bun run`, `deno check`, a different script and an untracked driver create no replay command (scenario "Not a replay run"; D2, D3).
- Addressed — Request: no new runtime requirement and no change to qualification (D4); no comments, fallbacks or options (D5). The Request's listed Room decisions (no library extraction, no AGENTS.md or GEMINI.md, no hard limits, setup covers stack.menu stacks) do not affect this change and add nothing.
- Omitted or conflicting: none.

## Tests
- `deno run` and `bun run` on a tracked driver are recognized and `echo deno run`, `deno check`, a different file and an untracked driver are not: add rows to the table in TestInitRunsDriver in setup/init_spec_test.go (unit)
- Init discovery over a committed tree returns `npm run verify-spec` and `make audit` for the Deno and Bun invocations, keeps tsx and Mix, and returns nothing for the rejected forms: scenarios "Deno and Bun run replay drivers" and "Not a replay run" (scenario)
- Existing recognition is retained: the existing TestInitRunsDriver rows, including the tsx and Mix rows (existing)

## Feasibility
- evidence: {"id":"discovery-observer","kind":"observer","inputs":[".kogen/intents/discover-typescript-run-replay-drivers/observer-fixtures.json","features/steps/discover-typescript-run-replay-drivers__driver/driver_test.go.txt"],"observers":["features/steps/discover-typescript-run-replay-drivers__replay.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/discover-typescript-run-replay-drivers__replay.js --observer .kogen/intents/discover-typescript-run-replay-drivers/observer-fixtures.json good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/discover-typescript-run-replay-drivers__replay.js --observer .kogen/intents/discover-typescript-run-replay-drivers/observer-fixtures.json bad","exit":1,"output":"rejected\n"}]}
