# Compare root-relative npm test inputs

Slug: compare-root-relative-npm-test-inputs
Model: not applicable — the overlap rule is a stateless comparison of the files two committed scripts list, with no state transitions.
Acceptance:
- .kogen/intents/compare-root-relative-npm-test-inputs/acceptance.feature
- features/steps/compare-root-relative-npm-test-inputs__overlap.js
- features/steps/compare-root-relative-npm-test-inputs__driver/overlap_acceptance_test.go.txt

Change `initSelectOverlap` in `setup/overlap.go` so that the literal tracked files a proven root npm script passes to `node --test` are compared with the same identity whether a file is spelled with or without a single leading `./`, on either side. With tracked `test/a.js` and `test/b.js`, `npm test` listing `./test/a.js` and `./test/b.js` covers `npm run part` listing `test/b.js`, and the covered check is dropped while the kept commands stay exactly as they were. A strict superset wins in either check order; equal sets retain the earlier check.

Everything uncertain stays selected: globs, traversal, untracked paths, a script with a `pre` or `post` lifecycle hook and compound scripts never cause a check to be dropped, and a direct `node --test` check is not equated with an npm script. Shell parsing is not broadened, preparation ordering is unchanged and `TestSourceQualifiedOverlap` keeps passing. Nothing is retired and no setting, option or fallback is added.

## Decisions
- Exactly one leading `./` is removed from each listed file before it is compared and before it is looked up among the tracked files; `././x.js`, `./../x.js` and `./a/../x.js` are not normalized further and, being untracked spellings, make that script uncertain. (evidence: setup/overlap.go; setup/overlap_test.go) (source: request)
- The check commands are untouched: the kept checks are the original checks with their original `Run` strings. (evidence: setup/overlap.go) (source: request)
- Strict supersets win in either order and equal sets retain the earlier check, as today, now under the normalized identity. (decision: D3, round 1) (evidence: setup/overlap.go; setup/overlap_test.go) (source: request)
- Globs, traversal, untracked paths, lifecycle hooks, compound scripts and direct node commands remain uncertain and are kept. (decision: D4, round 1) (evidence: setup/overlap.go) (source: request)
- The acceptance runs the real `initSelectOverlap` through a Go test helper that is injected into the `setup` package only in a scratch build, so no production or test file is copied or changed by the acceptance. (decision: D5, round 1) (evidence: setup/overlap_test.go) (assumption: building the setup test binary with `go test -overlay` is available in the acceptance environment, as `go` already is for existing Go tests) (source: request)
- Async steps use `{timeout: -1}` and no child process has a deadline; the Go helper is listed under Acceptance. (decision: D6, round 1) (source: request)
- No comments in new code, no fallbacks, no options and nothing beyond the outcomes above. The Request's listed Room decisions (no library extraction, no AGENTS.md or GEMINI.md, no hard limits) add nothing to this change. (decision: D7, round 1) (source: request)
- Exactly one leading ./ is removed from each listed file before comparison and tracked lookup; ././, ./../ and ./a/../ spellings stay untracked and keep the script uncertain. (decision: D1, round 1) (constraint: Check commands stay unchanged) (constraint: No comments, options or fallbacks) (evidence: setup/overlap.go; setup/overlap_test.go) (assumption: Assumes git ls-files tracked lists never carry a leading ./ spelling.) (source: request)
- Acceptance builds the setup test binary with go test -c -overlay, injecting a helper that calls the real initSelectOverlap, with async steps using timeout -1 and no child deadlines. (decision: D2, round 1) (evidence: setup/overlap.go; setup/overlap_test.go) (assumption: Scratch run in /tmp showed baseline red 24/24, correct green 24/24 and all 7 wrong overlays red; the acceptance environment's go availability is assumed.) (source: request)

## Source comparison
- Addressed — Request 1: `./` and plain spellings compare equal on either side, the command is unchanged, `npm test` with `./test/a.js ./test/b.js` covers `npm run part` with `test/b.js`, strict supersets win in either order and equal sets keep the earlier check (scenarios "A script covers a smaller set…" and "Equal sets retain the earlier check"; D1 to D3).
- Addressed — Request 2: globs, traversal, untracked paths, lifecycle hooks and compound scripts keep the check; a direct node command is not equated with an npm script (scenarios "Uncertain inputs and compound scripts are never dropped", "A lifecycle hook makes the script uncertain", the two direct node scenarios and "Partly overlapping sets keep both checks"; D4). Preparation ordering and `TestSourceQualifiedOverlap` are covered by the existing tests.
- Addressed — Request 3: Go package regression tests use the real helper without network or provider; dependencies, generated acceptance, unrelated checks and shared settings stay untouched; the helper is declared and async steps use `{timeout: -1}` (D5, D6).
- Omitted or conflicting: none.

## Tests
- Dot-slash spellings compare equal on either side, in either check order, and the commands are unchanged: add cases to a new test in setup/overlap_test.go that calls initSelectOverlap directly (unit)
- Equal sets retain the earlier check and partial overlaps keep both: add cases to the same new test in setup/overlap_test.go (unit)
- Globs, traversal, `././`, untracked paths, lifecycle hooks, compound scripts and direct node commands keep their checks: add cases to the same new test in setup/overlap_test.go (unit)
- The same behavior through the helper end to end: the feature's scenarios (scenario)
- Existing overlap behavior and preparation ordering are retained: TestSourceQualifiedOverlap (existing)

## Feasibility
- none
