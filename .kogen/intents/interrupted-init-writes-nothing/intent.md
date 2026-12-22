# Leave no .kogen files on interrupted init

Slug: interrupted-init-writes-nothing
Model: not applicable — Init avoids leaving or removes its run record on an interrupted exit without adding state transitions.
Acceptance:
- .kogen/intents/interrupted-init-writes-nothing/acceptance.feature
- features/steps/interrupted-init-writes-nothing__interrupt.js
- features/steps/interrupted-init-writes-nothing__driver/overlay.json
- features/steps/interrupted-init-writes-nothing__driver/interrupt_test.go.txt

Update `kogen init` (`setup.Init` in `setup/init.go`) so an init that ends as interrupted (returning the session's `*sys.Interrupted` error, whatever the signal) leaves no path under `.kogen` that this init created: neither its run record under `.kogen/local/records/` nor the folders created for it.

Since `setup-writes-run-record` opens a run record before the model request, interrupting `kogen init` while the model request is in flight currently leaves `.kogen/local/records/` behind in a repository that had no `.kogen` at all. This breaks `TestInitInterruptsExitWithTheSignalsCode` in `kogen` (`cli/consumes/kogen-setup/exit_test.go`), which interrupts init with SIGTERM during the model request and requires that `.kogen` does not exist afterwards, `HEAD` is unchanged, and `git status` is empty.

Required behavior:
- When an init ends with `*sys.Interrupted` (for SIGTERM, SIGINT, SIGHUP, or any other signal), no path under `.kogen` created by this init remains: not its record file and not the directories made for it. In a repository without `.kogen`, `.kogen` does not exist afterwards, `HEAD` is unchanged, and `git status --porcelain` prints nothing.
- A `.kogen` directory that existed before the init, and files inside it that this init did not create (such as committed `.kogen/models.yaml`, pre-existing files in `.kogen/local/records/`, or committed `.kogen/project.yaml`), stay unchanged. (When `.kogen/project.yaml` is already committed at `HEAD`, `setup.Init` returns before `initConfigure` without opening a record; when `.kogen/models.yaml` is committed without `.kogen/project.yaml`, `initConfigure` runs and opens a record inside the existing `.kogen` directory.)
- The record of an interrupted init is not kept anywhere. This is the one exception to "every run leaves a record".
- How the record is held until exit (written late, or removed on the way out) is the Build's choice.
- Every scenario of `.kogen/intents/setup-writes-run-record` stays true: an init that ends in any other way (landed, refused check, failed) keeps its record with its `outcome` as today.

## Proof size
A Go test overlay (`features/steps/interrupted-init-writes-nothing__driver/overlay.json` and `interrupt_test.go.txt`) is required because no existing step or fixture in this repository can invoke `setup.Init` with the `setup/` package's scripted provider and temporary repository while interrupting an in-flight model request with SIGTERM, SIGINT, and SIGHUP, testing pre-existing `.kogen` files, and verifying refused-check record retention.

## Decisions
- An init that ends as interrupted leaves no path under .kogen that this init created and keeps no run record anywhere (decision: D1, round 1) (constraint: When setup.Init returns *sys.Interrupted for any signal (SIGTERM, SIGINT, SIGHUP, or any other), remove or avoid leaving the run record and any folders under .kogen that this init created) (constraint: The record of an interrupted init is not kept anywhere, making interruption the one exception to "every run leaves a record") (constraint: Leave the mechanism (writing the record late or removing created files and folders on exit) to the Build) (evidence: setup/init.go; contract/exit_test.go) (source: request)
- A .kogen directory that existed before an interrupted init, and files in it that this init did not create, stay unchanged (decision: D2, round 1) (constraint: Preserve pre-existing files under .kogen (such as .kogen/models.yaml, prior files in .kogen/local/records/, and committed .kogen/project.yaml) without removing pre-existing directories) (constraint: Remove only the record file and newly created empty folders under .kogen that the interrupted init itself created) (evidence: setup/init.go; setup/init_test.go) (source: request)
- Every scenario of .kogen/intents/setup-writes-run-record stays true for every non-interrupted init ending (decision: D3, round 1) (constraint: An init that lands, stops on a refused check, or fails with any non-interrupted error keeps its run record under .kogen/local/records/ with its outcome as today) (constraint: Restore the .kogen absence assertion in contract/exit_test.go for interrupted init cases without weakening any non-interrupted test) (evidence: .kogen/intents/setup-writes-run-record/intent.md; .kogen/intents/setup-writes-run-record/acceptance.feature; contract/exit_test.go) (source: request)

## Source comparison
- Addressed: `kogen init` interrupted during the model request in a repository without `.kogen` leaves no `.kogen` directory (removing `.kogen/local/records/` and created parent folders), keeps `HEAD` unchanged, and keeps `git status` / `git status --porcelain` empty, restoring `TestInitInterruptsExitWithTheSignalsCode` (`kogen` `cli/consumes/kogen-setup/exit_test.go`).
- Addressed: all signals (SIGTERM, SIGINT, SIGHUP, and any `*sys.Interrupted`) leave no created path under `.kogen` and keep no record of the interrupted init anywhere (explicitly stated as the one exception to "every run leaves a record").
- Addressed: pre-existing `.kogen` directories and files inside them (`.kogen/project.yaml`, `.kogen/models.yaml`, prior files under `.kogen/local/records/`) stay unchanged while no record of the interrupted init remains.
- Addressed: implementation strategy (writing late or cleaning up on exit) left to the Build.
- Addressed: every scenario of `.kogen/intents/setup-writes-run-record` (`setup-writes-run-record`) stays true, including a refused check still leaving its record with `outcome` failed.
- Addressed: all acceptance cases verified by Go tests in `setup/` with the package's scripted provider and a temporary repository.

## Tests
- Interrupted init with SIGTERM, SIGINT, or SIGHUP during the model request in a repository without `.kogen` leaves no `.kogen`, unchanged `HEAD`, and empty `git status --porcelain`: add Go integration test in `setup/` (integration)
- Interrupted init in a repository with pre-existing `.kogen` files leaves those files unchanged and leaves no record file or folder created by this init: add Go integration test in `setup/` (integration)
- Refused check still leaves its run record with `outcome` failed: add or keep Go integration test in `setup/` (regression)
- Contract interrupt cases require `.kogen` absent on interrupt during model request and verification command: update `TestInitInterruptsExitWithTheSignalsCode` in `contract/exit_test.go` (regression)

## Feasibility
- evidence: {"id":"interrupt-observer","kind":"observer","inputs":[],"observers":["features/steps/interrupted-init-writes-nothing__interrupt.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/interrupted-init-writes-nothing__interrupt.js --control good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/interrupted-init-writes-nothing__interrupt.js --control bad","exit":1,"output":"rejected\n"}]}
