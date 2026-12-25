# Add a living spec checked by every Build

Slug: living-spec-checked-by-every-build
Model: not applicable — adding living specification files and wiring one check hold no meaningful state
Acceptance:
- .kogen/intents/living-spec-checked-by-every-build/acceptance.feature
- features/steps/living-spec-checked-by-every-build__spec.js

Add a zero-dependency living behavioral specification under `spec/` and wire it into `.kogen/project.yaml` as the `spec` check so every Build runs it. Fetch branch `lab/living-spec` of this repository and apply its single commit's files under `spec/` to the working tree, uncommitted; its other two changes come only from the protected replacements below. What follows must hold whether or not `lab/living-spec` is reachable.

Add no new Go module dependencies, make no changes under `setup`, `generate`, or `cmd`, `go.mod`, `go.sum`, `Makefile`, or any existing file under `features/steps` other than the one recorded hash update below, and write no comments, docstrings, or TODOs in code:

- `spec/README.md` maps the product, the living spec layout, and `sh spec/check.sh`, and explains why `spec/check.sh` runs no separate Quint model (`grep -q 'Quint' spec/README.md`): the scenarios and unit tests check the same invariants against the real packages without Quint startup time or a missing-`quint` failure.
- Three prose topic files under `spec/prose/`:
  - `spec/prose/init-workflow.md` (stating accurately that without `.kogen/local/init-recovery.json`, legacy recovery permits `.kogen/project.yaml`, `.kogen/models.yaml`, and `.gitignore` alone while refusing other uncommitted setup paths such as `features/steps/README.md`),
  - `spec/prose/discovery-and-verification.md`,
  - `spec/prose/generate.md`.
  They also state that Init offers a tracked `spec/check.sh` as the `spec` check and that `generate` writes a starting `spec/` for its supported stacks.
- 21 executable Gherkin scenarios, 7 in each of:
  - `spec/features/init-workflow.feature` (preconditions, idempotency, usage errors, failed-commit recovery ownership),
  - `spec/features/discovery-and-verification.feature` (verification on a committed copy without uncommitted files, spec discovery, proposal validation and redaction, dropped checks and fixers, `KOGEN_INIT_ROUTE` selection and refusals),
  - `spec/features/generate.feature` (recipes, flags, input refusals, `run_ready` requiring the exact HTTP 200 body, `--generator-help`, and a Phoenix flow whose `make check` runs `format`, `compile` and `test` before one commit).
- Native Go runner `spec/spec_test.go` and executable `spec/check.sh` (mode 0755) running `GOFLAGS=-trimpath go test ./spec` (`test -x spec/check.sh && sh spec/check.sh`). `spec/spec_test.go` imports `setup` and `generate` and reads every non-test file in `../cmd/kogen-setup` and `../generate` so Go's test cache invalidates whenever production, template, or CLI code changes while reusing the warm cache from `go-test` in under 2 seconds, parses every `.feature` file in `spec/features/` (failing on any parse error including unexpected lines before `Feature:` or before a scenario's first step, missing `Then`, unbound step, or broken assertion), and runs every scenario offline against the real packages and freshly compiled `kogen-setup` binary using synthetic temporary repositories and loopback HTTP servers.

Wire the living spec into `.kogen/project.yaml` via `.kogen/intents/living-spec-checked-by-every-build/protected-changes.json` (`path`, `before`, `after` entries with standard padded base64 of the exact current and replacement bytes), keeping every existing line of `.kogen/project.yaml` byte for byte and inserting only these two lines directly after the `go-test` check (`grep -A1 'name: spec' .kogen/project.yaml | grep -q 'sh spec/check.sh'`):

```yaml
    - name: spec
      run: 'sh spec/check.sh'
```

That insertion changes the SHA-256 of `.kogen/project.yaml` from `5f4240670f46fa1b97fe56053f83183748783decaaf648ddb58562e34e5af0ba` to `8d69c6052fb743cc91fda9eb509678b3ec3aaddfdc149667d7fab98d4d312270`. Update only that recorded hash in `features/steps/setup-make-check-entry__make-check.js` of earlier Intent `setup-make-check-entry` (`grep -q 8d69c6052fb743cc91fda9eb509678b3ec3aaddfdc149667d7fab98d4d312270 features/steps/setup-make-check-entry__make-check.js`), recorded in `protected-changes.json`.

Init preconditions, discovery, validation, verification, recovery ownership, standalone JSON CLI output, application generation, existing unit and contract tests, and all other earlier Intents remain unchanged.

## Decisions
- Add the zero-dependency living specification under spec/ with spec/README.md, three prose files under spec/prose/, 21 scenarios across three .feature files under spec/features/, spec/spec_test.go, and executable spec/check.sh. (decision: D1, round 1) (constraint: No new Go module dependencies and no edits under setup, generate, cmd, go.mod, go.sum, Makefile, or other features/steps files) (constraint: No comments, docstrings, or TODOs in spec/spec_test.go) (evidence: .kogen/project.yaml) (source: request)
- Wire the spec check into .kogen/project.yaml directly after go-test via protected-changes.json, changing its SHA-256 to 8d69c6052fb743cc91fda9eb509678b3ec3aaddfdc149667d7fab98d4d312270, and update the recorded hash in features/steps/setup-make-check-entry__make-check.js via protected replacement. (decision: D2, round 1) (constraint: Preserve every existing line of .kogen/project.yaml byte for byte and insert only the two spec check lines after go-test) (evidence: .kogen/project.yaml; features/steps/setup-make-check-entry__make-check.js) (source: request)
- Run no separate Quint model in spec/check.sh and explain why in spec/README.md: the scenarios and unit tests check the same invariants directly against the real packages without Quint startup time or missing-quint failures. (decision: D3, round 1) (evidence: .kogen/project.yaml) (source: request)

## Source comparison
- Addressed: zero-dependency living spec under `spec/` (`spec/README.md`, `spec/prose/init-workflow.md`, `spec/prose/discovery-and-verification.md`, `spec/prose/generate.md`, `spec/features/init-workflow.feature`, `spec/features/discovery-and-verification.feature`, `spec/features/generate.feature`, `spec/spec_test.go`, `spec/check.sh`) with `lab/living-spec` source guidance, offline 21-scenario execution (`test -x spec/check.sh && sh spec/check.sh`, `grep -q 'Quint' spec/README.md`), warm-cache reuse in under 2 seconds, and strict feature parsing/failure rejection.
- Addressed: `.kogen/project.yaml` protected replacement adding `- name: spec` and `run: 'sh spec/check.sh'` after `go-test` (`grep -A1 'name: spec' .kogen/project.yaml | grep -q 'sh spec/check.sh'`, SHA-256 `8d69c6052fb743cc91fda9eb509678b3ec3aaddfdc149667d7fab98d4d312270`) via `.kogen/intents/living-spec-checked-by-every-build/protected-changes.json`.
- Addressed: `setup-make-check-entry` recorded hash update in `features/steps/setup-make-check-entry__make-check.js` (`grep -q 8d69c6052fb743cc91fda9eb509678b3ec3aaddfdc149667d7fab98d4d312270 features/steps/setup-make-check-entry__make-check.js`).
- Addressed: `controls.json` lists scenarios asserting `.kogen/project.yaml` and `features/steps/setup-make-check-entry__make-check.js` under `unproven` with matching `needs` paths from `protected-changes.json`.

## Tests
- Living spec script runs 21 offline Gherkin scenarios across init-workflow, discovery-and-verification, and generate without new dependencies: spec/spec_test.go run via sh spec/check.sh and scenario "Living spec runs all 21 scenarios offline and is wired into .kogen/project.yaml" (scenario)
- Warm Go test cache reuse completes sh spec/check.sh in under 2 seconds after go-test: scenario "Living spec runs all 21 scenarios offline and is wired into .kogen/project.yaml" (scenario)
- Feature parser rejects unexpected lines before Feature or a scenario's first step, missing Then, unbound steps, and broken assertions: scenario "Living spec runs all 21 scenarios offline and is wired into .kogen/project.yaml" (scenario)
- Living spec README and prose files document the layout, Quint omission rationale, legacy recovery rules, and spec discovery and generation: scenario "Living spec runs all 21 scenarios offline and is wired into .kogen/project.yaml" (scenario)
- Project configuration registers the spec check after go-test with the exact updated SHA-256: scenario "Living spec runs all 21 scenarios offline and is wired into .kogen/project.yaml" (scenario)
- Earlier Intent setup-make-check-entry records the updated project configuration SHA-256: scenario "Earlier Intent setup-make-check-entry records the updated project configuration hash" (scenario)
- Existing unit and contract suites remain green with unchanged production packages: configured go-test check (existing)

## Feasibility
- none
