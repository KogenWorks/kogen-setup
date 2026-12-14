# Normalize the generate menu prefix slash

Slug: setup-generate-menu-url-trailing-slash
Model: not applicable — one pure string join for a URL; no state worth modelling
Acceptance:
- .kogen/intents/setup-generate-menu-url-trailing-slash/acceptance.feature
- features/steps/setup-generate-menu-url-trailing-slash__menu.js

`generate.Generate` (`generate/generate.go:57`) concatenates `menu + stack + ".json"` without normalizing a missing trailing slash on `menu`. On commit `e9da27d1`, running `go run ./cmd/kogen-setup generate -menu http://127.0.0.1:1/generators go-cli demo "$TMP/empty"` failed with `fetch http://127.0.0.1:1/generatorsgo-cli.json`.

`generate.Generate` fetches `<menu>/<stack>.json` whether `menu` ends with `/` or omits the trailing `/`. Passing `-menu http://127.0.0.1:<port>/generators` and `-menu http://127.0.0.1:<port>/generators/` to `kogen-setup generate` both request `/generators/<stack>.json`. Nothing is retired.

## Decisions
- `Generate` joins the menu prefix and the stack name with exactly one `/`: a single trailing `/` on `menu` is not doubled, and a `menu` without one gets it. The change is made inside `generate.Generate`, not at its caller. (evidence: generate/generate.go; cmd/kogen-setup/main.go) (source: request)
- No option, setting, fallback, comment or other behavior is added; the existing default `-menu` value and the existing menu-prefix tests that end in `/` stay unchanged. (evidence: cmd/kogen-setup/main.go; generate/generate_test.go) (source: request)
- Go unit tests in the `generate` package cover `Generate` with a menu prefix that ends with `/` and one that does not, each asserting the request path the menu server sees; they use the existing `menu` and `commandMenu` helpers in `generate/generate_test.go` where they fit. (evidence: generate/generate_test.go) (source: request)
- The acceptance runs the built standalone `kogen-setup generate -menu` against a local menu server for both prefix forms, with the stack go-cli from the request; the server answers only `/generators/go-cli.json` and records every request path, and the recipe is four trivial shell commands. (evidence: cmd/kogen-setup/main.go; features/steps/generate-finish-after-service-readiness__generate.js) (assumption: Linux with `go` and `sh` on the acceptance PATH and loopback ports allocatable by listening on port 0) (source: request)
- The `format`, `compile`, `vet` and `go-test` checks of `.kogen/project.yaml` stay in force and must pass. (evidence: .kogen/project.yaml) (source: request)
- Generate joins the menu prefix and the stack name with exactly one slash inside generate.Generate (decision: D1, round 1) (evidence: generate/generate.go; cmd/kogen-setup/main.go) (assumption: A scratch run of the acceptance in a copy with the correct patch passed both examples; with the unchanged tree the no-slash example failed with fetch .../generatorsgo-cli.json: 404.) (source: request)
- No option, setting, fallback or comment is added; default -menu and existing tests stay (decision: D2, round 1) (evidence: cmd/kogen-setup/main.go; generate/generate_test.go) (source: request)
- Go unit tests in the generate package cover both prefix forms (decision: D3, round 1) (evidence: generate/generate_test.go) (source: request)
- Acceptance runs the built kogen-setup generate -menu against a local menu server (decision: D4, round 1) (evidence: cmd/kogen-setup/main.go; features/steps/generate-finish-after-service-readiness__generate.js) (assumption: Linux with go and sh on PATH and loopback ports allocatable.) (source: request)
- The four configured checks stay in force and must pass (decision: D5, round 1) (evidence: .kogen/project.yaml) (source: request)

## Source comparison
- Request wanted 1 (`Generate` fetches `<menu>/<stack>.json` with or without a trailing `/`): addressed by the first Decision and both scenario examples.
- Request wanted 2 (`-menu` with and without a trailing `/` both request `/generators/<stack>.json`): addressed by the scenario outline against the built program.
- Request wanted 3 (Go unit tests for both prefix forms): addressed by the third Decision and the first Tests line.
- Request wanted 4 (all four configured checks pass): addressed by the fifth Decision and the `existing` Tests line.
- Not wanted (comments, fallbacks, options, anything beyond): no conflict; nothing beyond the join is added.
- Quoted decisions (modules before library, no AGENTS.md or GEMINI.md, no hard limits, stack.menu setup): no conflict; none is touched.

## Tests
- `Generate` fetches `<menu>/<stack>.json` for a menu prefix with and without a trailing `/`: a table-driven test in `generate/generate_test.go` with one case per form, each asserting the request path the server receives (unit)
- The built `kogen-setup generate -menu` requests `/generators/go-cli.json` exactly once and succeeds for `/generators` and `/generators/`: scenario outline "The menu file is requested at the prefix, one slash and the stack name" (scenario)
- The configured checks and the existing generate and cmd tests keep passing: `format`, `compile`, `vet` and `go-test` (existing)

## Feasibility
- evidence: {"id":"menu-slash-observer","kind":"observer","inputs":["features/steps/setup-generate-menu-url-trailing-slash__menu.js"],"observers":["features/steps/setup-generate-menu-url-trailing-slash__menu.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/setup-generate-menu-url-trailing-slash__menu.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/setup-generate-menu-url-trailing-slash__menu.js bad","exit":1,"output":"rejected\n"}]}
