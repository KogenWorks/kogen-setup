# Detect uv and preloaded Node replay drivers

Slug: detect-uv-and-preloaded-node-replay-drivers
Model: not applicable — recognizing a replay driver in command text is a stateless filtering rule with no state transitions.
Acceptance:
- .kogen/intents/detect-uv-and-preloaded-node-replay-drivers/acceptance.feature
- features/steps/detect-uv-and-preloaded-node-replay-drivers__replay.js
- features/steps/detect-uv-and-preloaded-node-replay-drivers__driver/driver_test.go.txt

Change `initRunsDriver` in `setup/init_spec.go` so that Init discovery counts a Makefile recipe or package.json script as a replay command when it runs a tracked replay driver beside a Quint model through `uv run` or through `node`/`nodejs` with preload options.

`uv run spec/replay.py` and `uv run python` or `python3` followed by the tracked script are recognized, including a leading `./` and the existing environment-assignment and `env` handling. `uv` with another subcommand, `echo uv run ...`, untracked files, missing paths, `python -c`, `python -m`, and a different script followed by the driver as a later argument are not recognized.

For `node` and `nodejs`, the separate value of `--import`, `--require` and `-r` is consumed before the entry script is identified. `--import=tsx` keeps working and repeated preloads before the script work. A preload value that matches a driver is not enough by itself: `node -r spec/replay.js` and `node --import spec/replay.ts other.js` are not replay runs. Check-only and evaluation modes stay excluded.

Existing direct, shell, Mix, Bun and Deno recognition is kept. The Build adds regression rows for the new cases to `TestInitRunsDriver` in `setup/init_spec_test.go`, which calls the real helper, and keeps all current tests. Nothing is retired; no dependency, generated acceptance, unrelated check or shared setting changes.

## Decisions
- `uv run` counts only with the `run` subcommand, followed directly by a tracked driver (a leading `./` allowed) or by `python`/`python3` and then the same interpreter flag handling as `python` today; `uv` with any other subcommand, or `uv run` followed by another program, is not a replay run. (decision: D1, round 1) (evidence: setup/init_spec.go; setup/init_spec_test.go) (source: request)
- `python` and `python3` reject `-m` as well as `-c` and `--check`/`-n`, since a module name is not a script operand. (decision: D2, round 1) (evidence: setup/init_spec.go) (source: request)
- For `node` and `nodejs` only, the next word after a bare `--import`, `--require` or `-r` is consumed as the preload value; the `--import=value` form is a single flag word. The first remaining non-flag word must be a tracked driver. (decision: D3, round 1) (evidence: setup/init_spec.go; setup/init_spec_test.go) (source: request)
- Evaluation modes `-e`, `--eval`, `-p`, `--print` and `-pe` (also with `=value`) of `node`/`nodejs` never count as running a driver, like `--check` and `-c`. (decision: D4, round 1) (evidence: setup/init_spec.go) (assumption: the request's "evaluation modes" means node's eval and print flags) (source: request)
- The acceptance drives the real `initTrackedManifests` and `initDiscoverSpec` on a real committed Git fixture and reads the discovered replay commands and the replay checks built from them; it needs no network, provider, `uv`, `node` or Python runtime. (decision: D5, round 1) (evidence: setup/init_spec_test.go; setup/init_test.go) (source: request)
- Use {timeout:-1} for async steps and hooks including Promise returns, no child deadlines. The acceptance step file defines steps only and no hooks; each of its steps carries {timeout: -1} and its child processes are spawned without any deadline. (decision: D6, round 1) (source: request)
- No comments, no fallbacks, no options and nothing beyond the outcomes above. The listed Room decisions (no library extraction, no AGENTS.md or GEMINI.md, no hard limits) add nothing to this change. (decision: D7, round 1) (source: request)

## Source comparison
- Addressed — Request items 1: `uv run spec/replay.py`, `uv run python`/`python3` with the tracked script, `./`, env assignments and `env`, and the rejections of unrelated commands, untracked files, missing paths, `python -c`, `python -m`, `echo` and a different script before the driver (scenarios "uv run replay drivers" and "Not a uv run"; D1, D2).
- Addressed — Request item 2: consumed separate preload values, `--import=tsx`, repeated preloads, a preload argument matching a driver being insufficient, and check-only and evaluation modes excluded (scenarios "Node preloads" and "Not a node run"; D3, D4).
- Addressed — Request item 3: existing direct and Bun recognition kept in the "Node preloads" rows; `TestInitRunsDriver` and `TestInitSpecDiscovery` stay passing (existing); Go regression rows added to `TestInitRunsDriver`.
- Addressed — no comments, fallbacks or options (D7); `{timeout:-1}` for async steps and hooks, no child deadlines (D6).
- Omitted or conflicting: none.

## Tests
- `uv run` recognition and rejections: add rows to the table in TestInitRunsDriver in setup/init_spec_test.go (unit)
- Node preload consumption, `--import=tsx`, repeated preloads, insufficient preload match and excluded modes: add rows to the table in TestInitRunsDriver in setup/init_spec_test.go (unit)
- Init discovery over a committed tree returns `make replay` for the recognized forms and nothing for the rejected ones: scenarios "uv run replay drivers", "Not a uv run", "Node preloads" and "Not a node run" (scenario)
- Existing direct, shell, Mix, Bun and Deno recognition and discovery are retained: the existing TestInitRunsDriver rows and TestInitSpecDiscovery (existing)

## Feasibility
- evidence: {"id":"discovery-observer","kind":"observer","inputs":[".kogen/intents/detect-uv-and-preloaded-node-replay-drivers/observer-fixtures.json","features/steps/detect-uv-and-preloaded-node-replay-drivers__driver/driver_test.go.txt"],"observers":["features/steps/detect-uv-and-preloaded-node-replay-drivers__replay.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/detect-uv-and-preloaded-node-replay-drivers__replay.js --observer .kogen/intents/detect-uv-and-preloaded-node-replay-drivers/observer-fixtures.json good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/detect-uv-and-preloaded-node-replay-drivers__replay.js --observer .kogen/intents/detect-uv-and-preloaded-node-replay-drivers/observer-fixtures.json bad","exit":1,"output":"rejected\n"}]}
