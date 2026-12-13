# Require the created directory in generate

Slug: setup-generator-require-created-directory
Model: not applicable — a fixed sequence of commands with two directory checks and no state worth modelling
Acceptance:
- .kogen/intents/setup-generator-require-created-directory/acceptance.feature
- features/steps/setup-generator-require-created-directory__generate.js

`generate.Generate` in `generate/generate.go` trusts exit codes alone: the four-command recipe `["true","true","true","true"]` returns success with the path `<target>/my_app` although nothing created that directory. After this change, for the four-string list form and the named-object form, the expected app directory `<target>/<app>` must exist as a directory right after the `create` command and before the `build` command runs, and must still exist as a directory when generation is about to return success. A missing path or an ordinary file at that location stops generation with exit 1, a null `path` and an error that names the absent output (the app directory path). Phoenix list generation, the existing error propagation of failing commands (a failing command still reports its own error and position) and Git ownership (Generate still makes no Git repository for the array and named forms and the Phoenix flow still owns its commit) are unchanged.

The new acceptance driver, `features/steps/setup-generator-require-created-directory__generate.js`, sets no deadline on any scenario step and none on any child process. The existing checks stay as configured. Nothing is retired.

## Decisions
- The expected output of the four-string list form and the named form is the directory `<target>/<app>`, the same path Generate returns on success; it must be a directory, so a missing path or an ordinary file there is a failure (decision: D1, round 1) (evidence: generate/generate.go; README.md) (source: request)
- The directory is required right after the create command, before the next command runs, so a later command never runs when create left nothing behind (decision: D2, round 1) (evidence: generate/generate.go; generate/named_test.go; generate/four_commands_test.go) (source: request)
- The directory is required again after the last command and before success is returned, so a recipe whose last command removes it is rejected (decision: D3, round 1) (evidence: generate/generate.go) (source: request)
- A rejection returns exit 1, a null path (empty path in the Go result) and an error naming the app directory path; no error wording beyond naming the path is fixed (decision: D4, round 1) (evidence: generate/generate.go; README.md) (assumption: the request names no error text, so naming the directory path is the only asserted wording) (source: request)
- A command that itself fails keeps its existing error naming its position and command; the directory check runs only after a command succeeded, so it never replaces that error (decision: D5, round 1) (evidence: generate/generate.go; generate/named_test.go; generate/four_commands_test.go) (source: request)
- Phoenix list generation (any list that is not exactly four strings), its Makefile and configuration edits, its make check and its Git commit are unchanged, and the four-string and named forms still make no Git repository (decision: D6, round 1) (evidence: generate/generate.go; generate/generate_test.go; README.md) (source: request)
- The new acceptance driver carries no deadline: every step opts out of the default step timeout, the go build and the generate child process run without a time limit and nothing kills them; no setting, flag, comment or fallback is added (decision: D7, round 1) (evidence: features/steps/setup-honor-stack-menu-command-arrays__generate.js; .kogen/project.yaml) (source: request)
- "[kogen-setup] Setup covers every stack in stack.menu; no starter product" (Room dec-setup-generates-any-stack-menu-stack-20261211 r1): setup generates any stack that stack.menu covers and learns what to run from stack.menu; this change keeps that and adds no starter product, stack list or stack-specific rule (decision: D8, round 2) (evidence: generate/generate.go; README.md) (assumption: the standing decision is carried as a constraint on this change; the request itself is silent on it) (source: request)
- "[all repositories] Reusable modules come before extracting a library" (Room dec-all-repos-modules-before-library-20261211 r1): the directory check stays one small function inside the existing generate package; no library is extracted and no dependency is added (decision: D9, round 2) (evidence: generate/generate.go) (assumption: the standing decision is carried as a constraint on this change; the request itself is silent on it) (source: request)
- "[all repositories] No AGENTS.md or GEMINI.md files" (Room dec-all-repos-no-agents-gemini-md-20261211 r1): this change adds no AGENTS.md or GEMINI.md file (decision: D10, round 2) (assumption: the standing decision is carried as a constraint on this change; the request itself is silent on it) (source: request)
- "[kogen] No hard limits on time, size or tries" (Room dec-kogen-no-hard-limits-20261211 r1) applies as the request states it: "Keep the new acceptance driver free of hard deadlines on scenarios and child processes"; the driver sets no step timeout other than the disabled one and no child-process timer or kill, and the implementation adds no timeout, size cap or retry (decision: D11, round 2) (evidence: features/steps/setup-honor-stack-menu-command-arrays__generate.js; generate/generate.go) (source: request)

## Source comparison
- Addressed: a four-string recipe of `true` commands is rejected with a null path and an error naming the app directory (scenario "Four commands that succeed without creating anything are rejected").
- Addressed: a list or named recipe whose create command makes no directory, or an ordinary file, stops before build; no later command runs (the four scenarios on missing directory and ordinary file).
- Addressed: a list or named recipe whose last command removes the directory is rejected, and a control that creates the directory succeeds with the correct path (the two removal scenarios and the two success scenarios).
- Addressed: a failing create command keeps its own error for both forms (the two failing-create scenarios); the acceptance driver contains no deadline (scenario "The acceptance driver has no hard deadline").
- Kept: Phoenix generation, named validation, the --menu flag, the JSON result and exit codes, and the configured format, compile, vet and go-test checks, which run unchanged.
- Not addressed on purpose: README.md, `.kogen/project.yaml` and the stack.menu files are not changed.

## Tests
- A missing path or ordinary file after create is rejected before build, for the list and the named form: the four scenarios on a missing directory and an ordinary file, plus focused cases in generate/four_commands_test.go and generate/named_test.go (scenario)
- A recipe whose last command removes the app directory is rejected, and a recipe producing the directory succeeds: the two removal and two success scenarios, plus focused cases in the same Go test files (scenario)
- A failing command keeps its own error, Phoenix generation and Git ownership are unchanged: the two failing-create scenarios, plus TestFourCommands, TestNamedCommands, TestNamedValidationAndFailure and TestGenerate (existing)
- The acceptance driver sets no deadline: scenario "The acceptance driver has no hard deadline" (scenario)
- The repository stays formatted, compiling, vetted and passing its Go tests: the configured format, compile, vet and go-test checks run unchanged (existing)

## Feasibility
- evidence: {"id":"generate-observer","kind":"observer","inputs":["features/steps/setup-generator-require-created-directory__generate.js"],"observers":["features/steps/setup-generator-require-created-directory__generate.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/setup-generator-require-created-directory__generate.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/setup-generator-require-created-directory__generate.js bad","exit":1,"output":"rejected\n"}]}
