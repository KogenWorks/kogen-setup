# kogen-setup specification

`kogen-setup` owns Kogen's project initialization (`setup.Init` and `kogen-setup <checkout>`) and standalone application generation (`generate` and `kogen-setup generate`).

## Structure

- [Init workflow and recovery](prose/init-workflow.md) — repository preconditions, empty repository setup, idempotent reruns, failed-commit recovery ownership, and the standalone JSON CLI.
- [Discovery, validation, and verification](prose/discovery-and-verification.md) — deterministic command and spec asset detection, route selection, `submit_configuration` validation, and isolated verification on a copy of committed HEAD.
- [Application generation](prose/generate.md) — `kogen-setup generate` recipes, starting-point selection, extra flags, `--generator-help`, `run_ready` readiness checks, and Phoenix check-gated commits.
- `features/` — 21 executable Gherkin scenarios run against the real `setup`, `generate`, and `cmd/kogen-setup` packages by `spec/spec_test.go`:
  - `features/init-workflow.feature`
  - `features/discovery-and-verification.feature`
  - `features/generate.feature`
- `spec_test.go` — zero-dependency Go runner parsing every `.feature` file under `spec/features/` and executing all scenarios offline against the real packages and freshly built `kogen-setup` binary.
- `check.sh` — runs `GOFLAGS=-trimpath go test ./spec`.

## Running

```sh
sh spec/check.sh
```

`spec/spec_test.go` imports `setup` and `generate` and reads the non-test files in `cmd/kogen-setup` and `generate` so Go's test cache invalidates whenever production, template, or CLI code changes while reusing the warm cache from `go-test`.

## Why no separate Quint model

`spec/check.sh` does not run a separate Quint model. All initialization preconditions, rollback, and failed-commit recovery ownership invariants are verified directly against the real packages by the executable Gherkin scenarios and unit tests, avoiding Quint startup overhead and missing-`quint` failures on direct check reruns.

## Scope and boundaries

- Executable Gherkin scenarios exercise synthetic temporary Git repositories, loopback HTTP provider and stack-menu servers, and the compiled `kogen-setup` binary without contacting any live model or external network host.
- Live provider login flows, interactive terminal prompts, and real Elixir/Mix/PostgreSQL installations are outside this fast check.
