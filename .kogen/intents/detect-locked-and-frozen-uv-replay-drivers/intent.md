# Detect locked and frozen uv replay drivers

Slug: detect-locked-and-frozen-uv-replay-drivers
Model: not applicable — recognizing a replay driver in command text is a stateless filtering rule with no state transitions.
Acceptance:
- .kogen/intents/detect-locked-and-frozen-uv-replay-drivers/acceptance.feature
- features/steps/detect-locked-and-frozen-uv-replay-drivers__replay.js
- features/steps/detect-locked-and-frozen-uv-replay-drivers__driver/driver_test.go.txt

Change `initRunsDriver` in `setup/init_spec.go` so that Init discovery also counts a Makefile recipe or package.json script as a replay command when it runs a tracked replay driver through `uv run` with the standalone `--locked` or `--frozen` flag between `run` and the command, directly or through `python`/`python3`. The command stays verbatim for normal qualification.

Plain `uv run spec/replay.py` and `uv run python spec/replay.py` keep working. An absent command, an unrelated command taking a driver argument, `python -c`, `python -m`, an unknown option, a different script before the driver, a printed (`echo`) command and `uv` with another subcommand are not replay runs. The existing direct driver check and Python interpreter flag handling are reused; no menu or generate code changes.

The Build adds regression rows for the new cases to `TestInitRunsDriver` in `setup/init_spec_test.go`, which calls the real helper, and keeps all current tests. Nothing is retired; no dependency, generated acceptance, unrelated check or shared setting changes.

## Decisions
- Standalone `--locked` and `--frozen` words directly after `uv run` are skipped; the next word is then handled exactly as it is today after `uv run`: a tracked driver (a leading `./` allowed) counts, `python`/`python3` continue into the existing interpreter flag handling, and anything else does not count. (decision: D1, round 1) (evidence: setup/init_spec.go; setup/init_spec_test.go) (source: request)
- Any other option after `uv run` (for example `--no-sync`), and a flag with no command after it, is not a replay run. (decision: D2, round 1) (evidence: setup/init_spec.go) (source: request)
- The acceptance drives the real `initTrackedManifests` and `initDiscoverSpec` on a real committed Git fixture and reads the discovered replay commands and the replay checks built from them; it needs no network, provider, `uv`, `node` or Python runtime and installs or fetches nothing. (decision: D3, round 1) (evidence: setup/init_spec_test.go; setup/init_spec.go) (source: request)
- Each async acceptance step carries {timeout: -1}; the step file defines steps only, no hooks, and its child processes have no deadline. (decision: D4, round 1) (source: request)
- No comments, no options, no fallbacks and nothing beyond the outcomes above. (decision: D5, round 1) (source: request)

## Source comparison
- Addressed — `uv run --locked spec/replay.py`, `uv run --frozen python spec/replay.py`, `uv run --locked python3 ./spec/replay.py` and `uv run --frozen spec/replay.py` are recognized (scenario "Locked and frozen uv run"; D1).
- Addressed — plain `uv run` and `uv run python` are preserved (scenario "Plain uv run").
- Addressed — absent command, unrelated command (`pytest`) taking the driver, `python -c`, unknown option and `python other.py spec/replay.py` are not recognized (scenario "Not a locked uv run"; D2).
- Addressed — verbatim command kept: the discovered replay is `make replay` and the replay checks equal it, as today; Go regression rows added to `TestInitRunsDriver`; no menu or generate changes.
- Omitted or conflicting: none.

## Tests
- `uv run` with `--locked`/`--frozen` recognition and the rejections (absent command, unrelated command, `python -c`, unknown option, other script first): add rows to the table in TestInitRunsDriver in setup/init_spec_test.go (unit)
- Init discovery over a committed tree returns `make replay` for the recognized forms and nothing for the rejected ones: scenarios "Locked and frozen uv run" and "Not a locked uv run" (scenario)
- Plain `uv run` and `uv run python` stay recognized: scenario "Plain uv run" and the existing TestInitRunsDriver rows (existing)

## Feasibility
- evidence: {"id":"discovery-observer","kind":"observer","inputs":[".kogen/intents/detect-locked-and-frozen-uv-replay-drivers/observer-fixtures.json","features/steps/detect-locked-and-frozen-uv-replay-drivers__driver/driver_test.go.txt"],"observers":["features/steps/detect-locked-and-frozen-uv-replay-drivers__replay.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/detect-locked-and-frozen-uv-replay-drivers__replay.js --observer .kogen/intents/detect-locked-and-frozen-uv-replay-drivers/observer-fixtures.json good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/detect-locked-and-frozen-uv-replay-drivers__replay.js --observer .kogen/intents/detect-locked-and-frozen-uv-replay-drivers/observer-fixtures.json bad","exit":1,"output":"rejected\n"}]}
