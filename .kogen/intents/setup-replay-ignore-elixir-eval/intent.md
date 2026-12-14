# Exclude Elixir eval from replay discovery

Slug: setup-replay-ignore-elixir-eval
Model: not applicable — recognition maps command text and a driver list to a Boolean, with no persistent state.
Acceptance:
- .kogen/intents/setup-replay-ignore-elixir-eval/acceptance.feature
- features/steps/setup-replay-ignore-elixir-eval__replay.js
- features/steps/setup-replay-ignore-elixir-eval__driver/observe_test.go.txt

Fix `initRunsDriver(text string, drivers []string) bool` in `setup/init_spec.go`. Today the shared Elixir flag scan for `elixir` and `mix run` can skip eval options and mistake an inline expression for a tracked script path. Replace that false replay recognition; preserve genuine tracked script recognition. This is static discovery for `package.json` scripts and Makefile recipes, not a change to command execution or qualification. (evidence: setup/init_spec.go)

## Decisions
- `initRunsDriver` returns `false` for an `elixir` or `mix run` invocation with `-e`, `--eval`, or `--eval=...` in its leading options, including after a preceding `--no-halt`. An inline expression is not a script operand. (source: request)
- `initRunsDriver` still returns `true` for tracked script operands passed directly to `elixir` or `mix run`, including `mix run` with `--no-halt` before the script. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. (source: request)
- Reusable modules inside a codebase come before extracting a library. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- Every commit is authored as Almir Sarajcic (no diacritics), signed with his GitHub-enrolled GPG key, and shows Verified on GitHub. A plain git commit does the signing (commit.gpgsign set in every checkout on every host); no special flags, no amend, re-sign or rewrite workarounds. No AI or Claude attribution, ever. A commit that shows Unverified or a test identity is removed from main at once. (source: request)
- Setup generates any stack that stack.menu covers, and learns what to run from stack.menu. There is no separate "starter" product. (source: request)

## Source comparison
- Addressed — Problem and Wanted 1: the first, second and fifth rows of “Distinguish Elixir eval options from tracked script execution” preserve all three exact command texts from the reported `TestReproElixirEvalDriver` reproduction on `4065152e`, with `spec/replay.exs` as the sole driver. The remaining negative rows exercise the combined `--no-halt` form and the eval spellings for both commands. Each equals-form row supplies a following script-path token, so simply skipping the equals option does not pass. These rows call the actual `initRunsDriver` and reject the old false positives.
- Addressed — Wanted 2: the last three rows preserve the exact valid commands and assert `true` against the same singleton driver list.
- Addressed — Wanted 3: Tests specifies focused package `setup` unit regression coverage for the eval forms and the valid script invocations. Acceptance independently observes the Boolean results without depending on tests the Build adds.
- Addressed — Not wanted and repository decisions: Decisions carries the requested constraints; the only product behavior replaced is the false positive in replay recognition. Release, generation, model routing and protected project configuration are unchanged. No requested behavior is omitted or in conflict.

## Tests
- Elixir eval options are not script execution through either invocation, including when preceded by another flag: unit regression coverage in `setup/` asserts the negative results from the scenario (regression)
- Tracked scripts remain recognized by both commands, including after the requested non-eval option: unit coverage in `setup/` asserts the positive results from the scenario (unit)

## Feasibility
- Go 1.27.2, Node v24.21.0 and the configured Cucumber launcher are present. The existing focused recognizer test passed (toolchain and baseline probe: exit 0, 7.7 s). The acceptance helper compiles with a Go test overlay, calls the recognizer on the literal command strings and writes a JSON array of Booleans to a temporary file. It does not require Elixir, Mix, Quint, or a model sign-in.
- The submitted observer and helper accepted the unchanged-tree fixture with matching results (exit 0, 69.7 s) and rejected the fixture with a mismatched second result (exit 1, 34.7 s). The bounded correct and wrong proof patches passed `git apply --check` against their respective bases (controls preparation probe: exit 0, 0.4 s).
- evidence: {"id":"elixir-eval-observer","kind":"observer","inputs":["features/steps/setup-replay-ignore-elixir-eval__driver/observe_test.go.txt"],"observers":["features/steps/setup-replay-ignore-elixir-eval__replay.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/setup-replay-ignore-elixir-eval__replay.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/setup-replay-ignore-elixir-eval__replay.js bad","exit":1,"output":"elixir spec/replay.exs: got true, want false\n"}]}
