# Keep quoted text from setting shell variables

Slug: setup-unset-vars-quoted-for-assign
Model: not applicable — this changes one classification in a command scan, not a workflow or persistent state.
Acceptance:
- .kogen/intents/setup-unset-vars-quoted-for-assign/acceptance.feature
- features/steps/setup-unset-vars-quoted-for-assign__validate.js
- features/steps/setup-unset-vars-quoted-for-assign__driver/main.go
- features/steps/setup-unset-vars-quoted-for-assign__driver/overlay.json
- features/steps/setup-unset-vars-quoted-for-assign__driver/testdata/export.go.txt
- features/steps/setup-unset-vars-quoted-for-assign__driver/testdata/scanner.go

`initUnsetVariables` in `setup/init_unset_variable.go` must not treat double-quoted `for <name>` or `<name>=...` text as setting a variable. With no environment entry or genuine prior setting, report the later `$<name>` reference as unset. Preserve recognition of genuine unquoted assignments and unquoted `for` loop variables. This replaces only the false setting caused by double-quoted text; it does not change other shell scanning or validation rules.

## Decisions
- [all components] Every model call goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key (source: request)
- [kogen] No hard limits on time, size or tries anywhere in Kogen; only soft targets (source: request)
- [all repositories] Reusable modules come before extracting a library (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above (source: request)

## Source comparison
- Addressed: The request diagnoses the `atBoundary` check without `!double` at `setup/init_unset_variable.go:79-91`. Wanted 1–2 and the two `TestReproQuotedForAndAssign` reproductions map to the first two scenarios. The request's `[SECRET]` is observed as exactly one unset-variable problem naming `SECRET` from `setup.Validate` for check `t`, with a known empty `InitContext.Env` and other context fields zero. The request's `[TOKEN]` is observed as exactly one unset name, `TOKEN`, from `initUnsetVariables(command, nil)`. Both drivers return a JSON array, using `[]` for no results; neither executes the shell example. The request's repro command `go test ./setup -run TestReproQuotedForAndAssign -v` is historical evidence, not a dependency of acceptance.
- Addressed: Request wanted 3 maps to the two unquoted scenarios using the real scanner with nil environment entries. Wanted 4 maps to the four cases specified under Tests. Acceptance uses the repository-root configured Cucumber runner and Go 1.27.2 (evidence: .kogen/project.yaml; go.mod).
- Addressed: the request's four carry-forward decisions and Not wanted restrictions remain in Decisions; no model, configuration, policy or public API change is required. No requested outcome is omitted, conflicting or superseded.

## Tests
- Double-quoted for text does not hide a later unset reference: cover the quoted-for reproduction in the `setup` unit suite (regression)
- Double-quoted assignment text does not hide a later unset reference: cover the quoted-assignment reproduction in the `setup` unit suite (regression)
- Genuine unquoted assignments still set the variable: cover the unquoted-assignment scenario in the `setup` unit suite (unit)
- Genuine unquoted for loops still set the variable: cover the unquoted-loop scenario in the `setup` unit suite (unit)

## Feasibility
- Go 1.27.2 and the configured Node/Cucumber tools were present and the existing `TestValidateUnsetVariables` passed (probe: exit 0, 24.0 s).
- The public validator already screens both `TOKEN` inputs as credential literals before the scanner (evidence: setup/init.go; setup/init_credentials.go). The quoted-for and unquoted-loop inputs produced no validation problems on the unchanged tree (driver probe: exit 0, 37.7 s).
- The local `go help build` and Go tool source confirmed the overlay format and relative path handling (probe: exit 0, 0.1 s). The static overlay reached the private scanner on the exact quoted assignment input and returned `[]` on the unchanged tree (probe: exit 0, 13.6 s).
- Generated the bounded implementation and four independent wrong-implementation patches in scratch (two generation probes: exit 0).
