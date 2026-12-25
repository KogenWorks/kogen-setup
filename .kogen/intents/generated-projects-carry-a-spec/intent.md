# Generate a starting spec with new projects

Slug: generated-projects-carry-a-spec
Model: not applicable — file generation and discovery hold no meaningful state
Acceptance:
- .kogen/intents/generated-projects-carry-a-spec/acceptance.feature
- features/steps/generated-projects-carry-a-spec__spec.js

Projects created by `generate` get a starting `spec` directory, and Init configures a tracked `spec/check.sh` as the `spec` check.

A written and proven implementation is one commit (e1d718dc83dce9b33d6f661ee2e3b1890ace202b, parent e0aacb58) on the branch lab/generated-spec-20261225 of origin. Fetch that branch and apply the commit's diff to the working tree, uncommitted. The text below states what must be true whether or not the branch is reachable.

## Generate

After the starting-point commands succeed, `generate` in `generate/generate.go` writes `spec` from `generate/templates/spec` for 11 supported stacks, in named-object and unnamed-list recipes. For `elixir-phoenix-liveview` unnamed lists this happens before the Phoenix check and initial commit, so the commit holds the files.

- `spec/README.md` says what belongs there: prose, `*.feature` scenarios and checks run by `sh spec/check.sh`; that the starter scenario in `spec/app.feature` and the starter test cover the skeleton and should be replaced on the first real change; and that `Quint` arrives with the first real state machine. No Quint file is created.
- `spec/app.feature` holds one true Gherkin scenario (`Feature:` and `Scenario:`) about the starter behaviour.
- One native test file, with every placeholder resolved:
  - `elixir-phoenix-liveview`: `spec/app_spec_test.exs`, run by `mix test spec/app_spec_test.exs`. With a page controller (or by default) it covers the HTML home route; with an error JSON controller and no page controller, the JSON 404 view; for a plain Mix module, the Mix greeting. The module name is derived from `mix.exs` or the CamelCase app name.
  - `go-service`, `go-cli`: `spec/spec_test.go` with build tag `spec`, run by `go test -count=1 -tags spec ./spec`. The `go-service` test fails if `127.0.0.1:8080` is already listening, detects an early exit of the starter, and expects GET / to answer 200 with body `ok`. The `go-cli` test expects the CLI, and the CLI with `--help`, to exit 0 with non-empty standard output; standard error does not count.
  - `rust-cli`, `rust-service`: `tests/spec.rs`, run by `cargo test --test spec`; the binary exits 0 and prints `Hello, world!`.
  - `python-fastapi`, `python-django`, `python-scripts-workers`: `spec/test_spec.py`, run by `uv run --locked python -m unittest spec/test_spec.py`. FastAPI: the root answers 200 with the greeting JSON. Django: the WSGI application's root answers 200 with a non-empty body. Scripts: the console script declared in `pyproject.toml` exits 0 and prints `Hello from`.
  - `typescript-react-vite-browser`, `typescript-next-node`, `astro-content`: `spec/app.spec.test.mjs`, run by `node --test spec/app.spec.test.mjs`. Vite: a loopback server answers 200 with `id="root"`. Next: an offline build and a loopback start of the built app with the project's installed Next, with `NEXT_TELEMETRY_DISABLED` set and `NEXT_FONT_GOOGLE_MOCKED_RESPONSES` mocking the starter fonts (Next looks each mock up by the exact font URL it requests); the page answers 200 containing `To get started`, and an early server exit fails promptly instead of hanging. Astro: a build with the project's installed Astro, with `ASTRO_TELEMETRY_DISABLED` set, into a temporary directory under `.astro` (removed on cleanup) emits `index.html` with `Astro` after `<body`.
- `spec/check.sh`, executable, fails unless `spec/README.md` is non-empty, a line in `spec/*.feature` starts with `Feature:` and a line there is a `Scenario:` line (leading space allowed); then it runs the stack's command above.

Stated limit: iOS (simulator), Expo (no starter unit test runner), Laravel, Rails, Android (no local toolchains to verify checks) and unknown stacks get no `spec` directory. A starting point whose last command starts a server never returns, as before. The `go-service` check needs `127.0.0.1:8080` free, where the starter listens; tests move that address to a free port.

## Init

In `setup/init_spec.go`, `initDiscoverSpec` discovers a tracked `spec/check.sh` even without Quint or features, and collects the prose in `spec`. When a replay command already runs `spec/check.sh`, Init does not add it again. Otherwise it uses a `package.json` script or `Makefile` target that runs it (preferring `spec`; one that is already a detected check is not added a second time). Failing that it emits `sh spec/check.sh` for POSIX sh or shebang-less scripts, `./spec/check.sh` for executable non-POSIX scripts, and omits non-executable non-POSIX scripts. A passing check enters `.kogen/project.yaml` as `spec`; a failing one is omitted. An established repository that does not configure it gets the existing detected-check note, with no write and no model request.

Other `generate` behaviour, and Init without `spec/check.sh`, stay unchanged.

Also update `README.md`, `generate/four_commands_test.go`, and, only in its `rust-cli` file list, `.kogen/intents/setup-honor-stack-menu-command-arrays/acceptance.feature` (add `my_app/spec`, `my_app/spec/README.md`, `my_app/spec/app.feature`, `my_app/spec/check.sh`, `my_app/tests`, `my_app/tests/spec.rs`). Earlier Intents are otherwise history; unit tests stay green.

## Decisions
- `generate` writes the spec for the 11 supported stacks only; iOS, Expo, Laravel, Rails, Android and unknown stacks get none (source: request)
- No Quint file is generated (source: request)
- Init names the check `spec` and uses a project wrapper before the script itself (evidence: setup/init_spec.go) (source: request)
- The spec is written in both recipe shapes, before the Phoenix check and first commit (evidence: generate/generate.go) (assumption: Matches the request's recipe shapes and Phoenix ordering.) (source: request)
- The existing rust-cli file list changes in the earlier acceptance feature and in the Go test that pins the same files (evidence: .kogen/intents/setup-honor-stack-menu-command-arrays/acceptance.feature; generate/four_commands_test.go) (source: request)
- Whether each generated `spec/app.feature` scenario is true of its starter needs human evaluation; no automatic step judges it (source: request)
- Whether the generated Elixir, Rust, Vite and FastAPI tests pass on their real starters, including the FastAPI root 200 greeting JSON, needs human evaluation; acceptance checks only their command and stated contents (source: request)

## Source comparison
- The Need and Acceptance lines of the request are carried in Generate, Init and the scenarios, except the items recorded above as needing human evaluation.
- Superseded: Init's statement that it finds no `spec` check without a Quint model.

## Proof size
The step file drives the built program with stand-in generators, toolchains and a loopback model stub. No existing step observes generated spec files or runs their checks. The stand-ins for Next and Astro answer the installed command however it is started, directly or through `package.json` scripts. The scenarios need `go`, `git`, `make`, `node` and a `python3` of 3.11 or later on PATH.

## Tests
- Generate writes the resolved spec files for each supported stack and layout, and none otherwise: add table tests in generate/spec_test.go (integration)
- The go-service, go-cli, Astro and Next checks judge their starter as stated: add tests in generate/spec_test.go (integration)
- The rust-cli generated file list includes the spec files: update generate/four_commands_test.go (existing)
- Init discovers spec/check.sh, chooses its command and reports a missing check: add tests in setup/init_spec_test.go (integration)
- README.md describes the generated spec and the Init spec check: documentation, checked by review (existing)

## Feasibility
- evidence: {"id":"observer","kind":"observer","inputs":["features/steps/generated-projects-carry-a-spec__spec.js"],"observers":["features/steps/generated-projects-carry-a-spec__spec.js"],"checks":[{"name":"good","command":"node features/steps/generated-projects-carry-a-spec__spec.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"node features/steps/generated-projects-carry-a-spec__spec.js bad","exit":1,"output":"rejected\n"}]}
- Next.js canary source reads NEXT_FONT_GOOGLE_MOCKED_RESPONSES as a module keyed by the exact font URL, and the create-next-app starter holds the text To get started. (read from raw.githubusercontent.com/vercel/next.js)
