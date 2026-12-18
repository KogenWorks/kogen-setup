# Treat backslash literally in single-quoted keys

Slug: setup-init-command-key-single-quote-backslash-v2
Model: not applicable — `initCommandKey` is a pure single-pass string normalization function with no persistent state or workflow.
Acceptance:
- .kogen/intents/setup-init-command-key-single-quote-backslash-v2/acceptance.feature
- features/steps/setup-init-command-key-single-quote-backslash-v2__command_key.js
- features/steps/setup-init-command-key-single-quote-backslash-v2__driver/observe_test.go.txt

In `setup/init.go`, update `initCommandKey` so that a backslash inside single quotes (`quote == '\''`) is treated literally: `escaped` is never toggled while `quote == '\''`, and the closing `'` always terminates the single-quoted span. Outside spaces following a single-quoted string ending in a backslash then collapse normally so equivalent commands deduplicate during `Merge` and `initUnion`, and a subsequent single-quoted string preserves its internal spaces. Keep existing double-quoted backslash escaping intact (evidence: setup/init.go; setup/init_test.go).

## Decisions
- `initCommandKey` in `setup/init.go` treats `\` literally when `quote == '\''` so `escaped` is never toggled inside single quotes and the closing `'` always ends the single-quoted span, while keeping double-quoted backslash escaping intact (evidence: setup/init.go; setup/init_test.go) (source: request)
- Setup generates any stack that stack.menu covers, and learns what to run from stack.menu; there is no separate "starter" product (source: request)
- Reusable modules inside a codebase come before extracting a library (source: request)
- No AGENTS.md or GEMINI.md files (source: request)
- No comments, no fallbacks, no options, nothing beyond the requested outcomes (source: request)

## Source comparison
- Addressed: Problem identifies `initCommandKey` in `setup/init.go` toggling `escaped` on `\` while inside single quotes (`quote == '\''`), breaking whitespace collapsing and deduplication, noting prior held attempts failed with `failed: A single-quoted string ending in a backslash deduplicates (line 5)` and `failed: Commands differing only in spaces after a single-quoted string ending in a backslash are duplicates (line 5)` because Build edited only a test file instead of `setup/init.go`. Wanted 1 is addressed by the prose and Decisions requiring `\` to be treated literally when `quote == '\''`.
- Addressed: Wanted 2 (`initCommandKey("grep 'foo\\'  bar")` equals `initCommandKey("grep 'foo\\' bar")`) and Wanted 3 (`initCommandKey("echo 'a\\' 'b  c'")` preserves the double space inside the second single-quoted string) are addressed by the scenarios in `.kogen/intents/setup-init-command-key-single-quote-backslash-v2/acceptance.feature` exercising `initCommandKey` and `Merge`.
- Addressed: Wanted 4 is addressed by `## Tests` requiring Go regression coverage in `setup/init_test.go` for both single-quoted trailing-backslash cases alongside existing double-quoted backslash escaping.
- Addressed: Wanted 5 is addressed by the configured checks (`format`, `compile`, `vet`, `go-test`) in `.kogen/project.yaml` (evidence: .kogen/project.yaml).
- Addressed: All three repository decisions and the Not wanted restrictions are preserved in `## Decisions`. No requested outcome is omitted, conflicting, or superseded, and no protected path needs an edit (evidence: setup/init.go; setup/init_test.go; .kogen/project.yaml).

## Tests
- Single-quoted string ending in a backslash closes its quote so following outside spaces collapse and deduplicate: add single-quoted trailing-backslash cases to `TestInitUnionCommandEquivalence` in `setup/init_test.go` (regression)
- A subsequent single-quoted string after a single-quoted trailing backslash preserves its internal spaces: add a multi-single-quoted trailing-backslash case in `setup/init_test.go` (regression)
- Double-quoted backslash escaping continues to keep escaped quotes inside the double-quoted span: keep double-quoted backslash-escape coverage in `TestInitUnionCommandEquivalence` in `setup/init_test.go` (evidence: setup/init_test.go) (existing)

## Feasibility
- none
