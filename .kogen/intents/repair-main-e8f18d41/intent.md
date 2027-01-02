# Give slow Go spec checks time to finish

Slug: repair-main-e8f18d41
Model: not applicable — the change only relaxes a test time limit
Acceptance:
- .kogen/intents/repair-main-e8f18d41/acceptance.feature
- features/steps/repair-main-e8f18d41__slow_go.js

Repair red `main` of `KogenWorks/kogen-setup` at commit `e8f18d41fb5a47a2ca71966b5e776bb2d508de83`. The declared check `GOFLAGS=-trimpath go test ./...` failed because a Go service starter spec check was killed by the time limit of its test on a slow host. The Go CLI test runs a real Go compile under the same limit and is repaired with it. The product's behavior does not change.

The reported failure:

```
tup/features/steps/validate-expansions-before-shell-assignment__driver	[no test files]
--- FAIL: TestGoServiceSpecRejectsOccupiedPort (34.31s)
    spec_test.go:449: go-service spec check failed on starter handler: signal: killed
FAIL
FAIL	github.com/KogenAI/kogen-setup/generate	562.410s
ok  	github.com/KogenAI/kogen-setup/setup	479.383s
ok  	github.com/KogenAI/kogen-setup/spec	66.789s
FAIL

exit 1
```

## Decisions
- So that every declared check passes on `main`, the five `runSpecCheck` calls in `TestGoServiceSpecRejectsOccupiedPort` and `TestGoCLISpecRejectsStderrOnly` wait up to `2*time.Minute` instead of `20*time.Second`, as a hang guard only (decision: D1, round 1) (constraint: Keep every assertion and every spec check run of both tests, with no skip) (evidence: generate/spec_test.go; .kogen/project.yaml) (assumption: the cause is inferred from the kill signal and the 34.31s duration; a Shape probe with a go command delayed by 22 s failed on the unchanged test and passed with 2 minutes, and the load of the failing host was not observed) (source: request)
- Generation code, the spec templates, the declared checks and the limits of the Astro and Next spec tests stay unchanged, because only the two Go tests compile a real program under the limit (decision: D2, round 1) (evidence: generate/spec_test.go; generate/templates/spec/go-service.go.tmpl) (assumption: the `generate` package took 562.410s in the failing run, close to the default 10 minute package limit of go test, which did not fail and is not changed here) (source: request)
- The Go service and Go CLI spec check tests do not kill a starter spec check because its go command is slow; the Build chooses the limit or removes it (decision: D3, round 2) (constraint: Keep every assertion and every spec check run of both tests, with no skip) (evidence: generate/spec_test.go)  (revises: D1 because D1 fixed a particular limit that the request does not ask for and that would rule out other correct repairs) (assumption: the cause is inferred from the kill signal and the 34.31s duration, and the load of the failing host was not observed) (source: request)

## Source comparison
- The request's failing test and its `signal: killed` message: addressed by D3 and the first scenario.
- The request's "every declared check passes on `main`": addressed by D3; the configured checks remain the final gate.
- The `[no test files]` and `ok` lines of the output are not failures and need no change.

## Tests
- the Go service starter spec check is not killed when the go command is slow: `TestGoServiceSpecRejectsOccupiedPort` in `generate/spec_test.go` (regression)
- the Go CLI starter spec check is not killed when the go command is slow: `TestGoCLISpecRejectsStderrOnly` in `generate/spec_test.go` (regression)

## Feasibility
- none
