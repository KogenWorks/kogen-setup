# Validate generated app names by shell safety

Slug: generate-app-name-by-safety-only
Model: not applicable — stateless single-argument validation of the app name before running generator commands
Acceptance:
- .kogen/intents/generate-app-name-by-safety-only/acceptance.feature
- features/steps/generate-app-name-by-safety-only__generate.js

`generate/generate.go` currently enforces a single stack's lowercase-only app name rule (`^[a-z][a-z0-9_]*$`) before running any command, so invoking `kogen generate swift-swiftui-ios ProbeApp <dir>` exits 2 with `app name must match ^[a-z][a-z0-9_]*$` instead of reaching the stack's generator (which uses the name for the Swift type `<app>App`, where the lowercase-only rule forces names like `probe_appApp`). Because the app name is substituted directly into shell command text (`{{app}}`) and used as a directory name, `generate` must validate app names by shell safety only and leave stack-specific naming conventions to the stack's own generator.

Replace the retired lowercase-only `appName` check in `generate/generate.go` with a shell-safety check (allowing ASCII uppercase and lowercase letters, digits, underscores and hyphens, starting with an alphanumeric character, and rejecting shell-unsafe characters such as spaces, quotes, slashes, dollar signs and semicolons). Refuse unsafe app names with exit 2 before fetching the menu, running any command or creating any directory, with an error message stating which characters are allowed. Pass safe app names unchanged into starting-point commands; when a generator command rejects a safe name and exits non-zero, `generate` exits non-zero and prints that command's error output on stderr. Add no per-stack naming rules and keep no compatibility fallback to the retired lowercase-only rule. Update the `generate` section of `README.md` to document the shell-safe app name rule and add focused tests in `generate/generate_test.go`.

## Decisions
- Generate refuses an app name only when it cannot be passed safely into starting-point shell commands, allowing ASCII letters (upper and lower case), digits, underscores and hyphens while rejecting shell-unsafe characters such as spaces, quotes, slashes, dollar signs and semicolons. (decision: D1, round 1) (constraint: no per-stack naming rules are added) (constraint: existing lowercase and underscore names remain accepted) (constraint: unsafe names are refused before fetching the menu, running any command or creating any directory, with a message stating which characters are allowed) (evidence: generate/generate.go; generate/generate_test.go; README.md) (assumption: The exact character-class wording of the refusal message is left to the builder as long as it states which characters are allowed and does not claim the retired lowercase-only pattern.) (source: request)
- Safe app names are substituted into starting-point commands unchanged, and when a generator command rejects a safe name and exits non-zero, generate exits non-zero and prints that command's error output. (decision: D2, round 1) (constraint: safe app names are substituted into {{app}} without case or character folding) (constraint: generator command error output is printed on stderr and generate exits non-zero when a generator command fails) (evidence: generate/generate.go; cmd/kogen-setup/main.go) (source: request)
- Retired lowercase-only app name rule: replace ^[a-z][a-z0-9_]*$ in generate/generate.go and update its documentation in README.md and tests in generate/generate_test.go without keeping any compatibility fallback. (decision: D3, round 1) (constraint: remove the retired lowercase-only restriction completely) (constraint: update README.md to document the shell-safe app name rule) (evidence: generate/generate.go; generate/generate_test.go; README.md) (source: request)

## Source comparison
- Addressed: replacing the lowercase-only `appName` rule (`^[a-z][a-z0-9_]*$`) in `generate/generate.go` so `kogen generate swift-swiftui-ios ProbeApp <dir>` is not refused before reaching the generator, with no per-stack naming rules added (D1, D3; scenarios "A capitalised name reaches the generator", "Names that work today still work", "An unsafe name is refused before anything runs").
- Addressed: passing safe names (`ProbeApp`, `probe_app`) unchanged into starting-point commands and showing a generator command's error output and non-zero exit when it rejects a safe name (D2; scenario "The generator's refusal is shown").
- Addressed: refusing names containing a space, a quote, a slash, a dollar sign or a semicolon before any command runs or any directory is created, with a message saying which characters are allowed (D1; scenario "An unsafe name is refused before anything runs").
- Addressed: updating `README.md` and `generate/generate_test.go` for the retired lowercase-only rule (D3).
- Preserved: local menu server and stand-in generator commands in acceptance with no network access and exact required scenario names.

## Tests
- Capitalised safe app names reach the generator commands unchanged: scenario "A capitalised name reaches the generator" and a focused test in `generate/generate_test.go` (scenario)
- Previously accepted lowercase and underscore app names continue to run the same commands: scenario "Names that work today still work" and existing tests in `generate/generate_test.go` (existing)
- Unsafe app names containing a space, quote, slash, dollar sign or semicolon are refused before fetching the menu, running commands or creating the target directory, with a message stating which characters are allowed: scenario "An unsafe name is refused before anything runs" and updated `TestRefusals` in `generate/generate_test.go` (scenario)
- Generator command refusal of a safe app name exits non-zero and prints that command's error text: scenario "The generator's refusal is shown" and a focused test in `generate/generate_test.go` (scenario)

## Proof size
The package covers the four required end-to-end scenarios against the built `kogen-setup` binary using a local HTTP menu server, a stand-in `fake-gen` shim (no network), and self-contained known-good/known-bad observer controls in `features/steps/generate-app-name-by-safety-only__generate.js`.

## Feasibility
- evidence: {"id":"generate-app-name-by-safety-only-observer","kind":"observer","inputs":["features/steps/generate-app-name-by-safety-only__generate.js"],"observers":["features/steps/generate-app-name-by-safety-only__generate.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/generate-app-name-by-safety-only__generate.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/generate-app-name-by-safety-only__generate.js bad","exit":1,"output":"rejected\n"}]}
