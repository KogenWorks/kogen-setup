# Write run record from kogen init

Slug: setup-writes-run-record
Model: not applicable — Init appends linear run-record events and closes the record on exit without adding state transitions.
Acceptance:
- .kogen/intents/setup-writes-run-record/acceptance.feature
- features/steps/setup-writes-run-record__record.js
- features/steps/setup-writes-run-record__driver/overlay.json
- features/steps/setup-writes-run-record__driver/record_test.go.txt

Update `kogen-setup` so `setup.Init` writes the `kogen-coordinator/record` run record under `.kogen/local/records/<id>.ndjson`.

Bump `github.com/KogenAI/kogen-coordinator` in `go.mod` and `go.sum` to `v0.0.0-20261221174219-eb4dee2db5a4` (`eb4dee2db5a42748d175f452b25ce7a64de59cfb`). Add `KogenVersion string` to `setup.InitInput` (updating `contract/api_test.go`, `contract/README.md`, and `cmd/kogen-setup/main.go`).

In `initConfigure` (`setup/init.go`), after route selection succeeds and after checking `s.Err()`, ensure `.kogen/local/` is present in `<gitDir>/info/exclude` before calling `record.Open(root, ...)` with `Command: "init"`, `Root: root`, `KogenVersion: in.KogenVersion`, `HEAD: head`, and `Lineup["init"]` describing the selected discovery role (`Tool`, `Model`, `Effort`). Keeping the ignore entry in `.git/info/exclude` before opening the record ensures `.kogen/local/records` never appears in `git status` and never dirties `.gitignore` if Init fails before committing; `initWriteFiles` continues to add `.kogen/local/` to `.gitignore` on success.

Record these standard events:
- `wait` (`kind: "person"`, `wall_ms`) when interactive route selection prompts the owner on standard input and succeeds.
- `model_turn` (`role: "init"`, `round`, `model`, `effort`, `wall_ms`, five-key `usage`: `input`, `cached`, `write`, `output`, `reasoning`) for every native provider request in `initConverse` and every external round in `initExternalConverse`. For external rounds, missing usage figures are `null` so `record.Writer` increments `unknown_requests`; when `Input`, `Cached`, and `Output` are all reported, an omitted `CacheWrite` or `Reasoning` is recorded as `0` (matching `initExternalUsageLine`).
- `tool_use` (`role: "init"`, `round`, `name`, `elapsed_ms`, `status` of `ok`, `refused`, or `failed`) for every `executor_tool` event delivered to the external executor observer (`executor.Sink`), forwarding other non-reserved `executor_*` events as custom events while still removing the temporary executor folder on exit.
- `check_run` (`name`, `command`, `wall_ms`, `exit`, `source: "run"`) for every command `initTimedExec` runs.

Always call `Close` on exit via `defer` with `outcome: "ok"` on success, or `outcome: "failed"`, `error_class`, `failed_stage` (the init step: `detect`, `ask`, `verify`, `write`, or `commit`), and `first_error` on failure.

Unchanged: the stderr usage line, `.kogen/local/init-recovery.json`, generated files, exit codes, `cmd/kogen-setup` JSON stdout, and what Init asks. Existing post-route failure tests in `setup/` and `contract/exit_test.go` that checked `exists(".kogen") == false` as a proxy for "no configuration written" must check that `.kogen/project.yaml` and `.kogen/models.yaml` do not exist (while keeping `git status` clean). Protected step-file replacements for `init-discovery-keeps-checkout` and `setup-init-invalid-refusal-names-problems` make the same scoped adjustment while keeping all other assertions unchanged.

## Proof size
A Go test overlay (`features/steps/setup-writes-run-record__driver/overlay.json` and `record_test.go.txt`) is required because no existing step or fixture can invoke `setup.Init` with scripted native token totals, scripted external rounds with missing usage and tool calls, a refused check, an interactive PTY route prompt, and `InitInput.KogenVersion` while reading `.kogen/local/records/*.ndjson` and `git status`.

## Decisions
- Open the kogen-coordinator/record run record in initConfigure after route selection and after adding .kogen/local/ to .git/info/exclude (decision: D1, round 1) (constraint: Bump github.com/KogenAI/kogen-coordinator to v0.0.0-20261221174219-eb4dee2db5a4 (eb4dee2db5a42748d175f452b25ce7a64de59cfb) in go.mod and go.sum) (constraint: Open the run record in initConfigure after route selection succeeds and after writing .kogen/local/ to <gitDir>/info/exclude so .kogen/local/records is ignored immediately without dirtying .gitignore on failure) (constraint: Keep initWriteFiles writing .kogen/local/ to .gitignore unchanged on success) (evidence: go.mod; setup/init.go; setup/init_route.go; setup/init_checkout.go) (assumption: github.com/KogenAI/kogen-coordinator/record at eb4dee2db5a42748d175f452b25ce7a64de59cfb provides Open, Event, Close, Options, LineupEntry, and Outcome) (source: request)
- Add KogenVersion to InitInput and forward it to run_start.kogen_version (decision: D2, round 1) (constraint: Add KogenVersion string to setup.InitInput after Home and pass it as record.Options.KogenVersion) (constraint: Pass KogenVersion from cmd/kogen-setup/main.go without changing its JSON stdout, stderr, or exit codes) (constraint: Update contract/api_test.go and contract/README.md for the new InitInput.KogenVersion field) (evidence: setup/init.go; cmd/kogen-setup/main.go; contract/api_test.go; contract/README.md) (assumption: cmd/kogen-setup uses "dev" as its release string, matching provider.NewClient("dev")) (source: request)
- Record standard model_turn, tool_use, check_run, wait, and run_end events for the init role (decision: D3, round 1) (constraint: Emit model_turn for role init on every native request and every external round with all five usage keys (input, cached, write, output, reasoning)) (constraint: Use null for missing external usage figures so record.Writer increments unknown_requests; default unreported write or reasoning to 0 only when input, cached, and output are all present, matching initExternalUsageLine) (constraint: Pass an executor.Sink observer to external executor Start that maps executor_tool events to tool_use events and forwards other non-reserved executor events, while still removing the temporary executor folder on exit) (constraint: Emit check_run with name, command, wall_ms, exit, and source run in initTimedExec for every verification command) (constraint: Emit wait with kind person and wall_ms when initSelectRouteTimed prompts the owner on stdin and succeeds) (constraint: Close the record via defer on every initConfigure exit with outcome ok on success or outcome failed, error_class, failed_stage, and one-line first_error on failure) (evidence: setup/init.go; setup/init_route.go; setup/init_antigravity_test.go; setup/init_route_test.go) (assumption: External executors emit executor_tool events to executor.Sink and may omit reasoning (claude-code) or cache_write (antigravity) on complete rounds) (source: request)
- Allow .kogen/local/records on post-route init failures while keeping configuration unwritten and git status clean (decision: D4, round 1) (constraint: Update post-route failure tests in setup/ and contract/exit_test.go to assert that no configuration files (.kogen/project.yaml, .kogen/models.yaml) exist instead of asserting that the .kogen directory does not exist) (constraint: Update the step files of init-discovery-keeps-checkout and setup-init-invalid-refusal-names-problems to allow .kogen/local while keeping all configuration, checkout, git status, and error assertions identically strict) (evidence: contract/exit_test.go; setup/init_test.go; setup/init_unset_variable_test.go; features/steps/init-discovery-keeps-checkout__checkout.js; features/steps/setup-init-invalid-refusal-names-problems__driver.js) (source: request)

## Source comparison
- Addressed: opening the run record (`command` init, `lineup` for init role) after writing the `.kogen/local` ignore entry so `.kogen/local/records` never appears in `git status` or tracked files.
- Addressed: `model_turn` for each native request and external round (five figures, `null` for unknown figures, `unknown_requests` folding), `tool_use` from external observer events, `check_run` in `initTimedExec` (`wall_ms`, `exit`, `source` run), and `wait` of kind `person` on interactive route prompt.
- Addressed: `Close` on every ending with `outcome`, `error_class`, `failed_stage`, one-line `first_error`, and usage totals; external executor temporary folder still removed.
- Addressed: `InitInput.KogenVersion` added and passed from `cmd/kogen-setup/main.go`.
- Addressed: unchanged stderr usage line, `init-recovery.json`, generated files, exit codes, JSON output of `cmd/kogen-setup`, and init prompts.
- Addressed: earlier scenarios — `init-discovery-keeps-checkout` and `setup-init-invalid-refusal-names-problems` previously asserted `!exists(".kogen")` on post-route failures; their step files are updated via protected-change replacements to allow `.kogen/local` while keeping all other assertions unchanged.
- Addressed: all five acceptance criteria from the request are covered by executable scenarios and Go tests in `setup/`.

## Tests
- Native two-turn init writes `run_start` (`command: init`, `kogen_version`, `lineup.init`), two `model_turn` events, `check_run` events, `run_end` totals, and leaves `git status` clean: add Go integration test in `setup/` (integration)
- External agent init records `model_turn` per round, `null` figures and `unknown_requests: 1` when usage is missing, `tool_use` via observer, removes temporary folder, and leaves `git status` clean: add Go integration test in `setup/` (integration)
- Refused check stops init and closes the record with `outcome: failed`, `error_class: provider`, `failed_stage`, and one-line `first_error` with clean `git status`: add Go integration test in `setup/` (integration)
- Interactive route selection records a `wait` event of kind `person`: add Go integration test in `setup/` (integration)
- `InitInput.KogenVersion` field and post-route failure contract assertions: update `contract/api_test.go`, `contract/exit_test.go`, and existing post-route failure tests in `setup/` (regression)

## Feasibility
- evidence: {"id":"record-observer","kind":"observer","inputs":[],"observers":["features/steps/setup-writes-run-record__record.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/setup-writes-run-record__record.js --control good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/setup-writes-run-record__record.js --control bad","exit":1,"output":"rejected\n"}]}
