# kogen-setup

Kogen's setup: `kogen init` configures an existing project for Kogen. It detects the project's commands and its maintained spec assets in the committed tree: prose, Gherkin features with their bindings, Quint models, `spec/check.sh` as the named `spec` check, and any native replay command the project declares under any name it chose (a package.json script or a Makefile target running a replay driver beside the model). It asks the shaping model once, keeps the commands that pass on a copy of the committed tree — the Quint typecheck of each model, the command that runs `spec/check.sh` (a package.json script or Makefile target, else the script itself) and any replay command like every other check — keeps an established bindings directory as the acceptance steps directory, adds the Cucumber bridge when the project has no acceptance runner, and commits `.kogen/project.yaml` and the team lineup in `.kogen/models.yaml` together. It prints what it found and what it could not qualify: a missing replay command and an unavailable Quint tool are reported separately, and failed checks are left out. An already initialized repository is reported on without a model request or a write. Init does not scaffold applications or a spec directory. The standalone `generate` subcommand can scaffold an application (including a starting `spec/` directory for supported stacks) before Init.

It is a component of [Kogen](https://github.com/KogenWorks/kogen), which pins an exact version of it and assembles the `kogen` program.

## Public checkout

Install Go 1.27.2 (as required by `go.mod`), then clone and enter the repository:

```sh
git clone https://github.com/KogenWorks/kogen-setup
cd kogen-setup
```

For inquiries, contact contact@kogen.dev.

## Standalone developer entry point

Build this repository's setup command and run it on a checkout without an assembled
`kogen` binary or adopting this component repository:

```sh
go build -o kogen-setup ./cmd/kogen-setup
./kogen-setup [--model <model>] /path/to/checkout
```

The command uses the caller's environment and home, including `KOGEN_NODE`,
`KOGEN_QUINT`, and `KOGEN_CUCUMBER`, and resolves installed Kogen tools when
those variables are unset. Pass `--model <model>` to override the route's
default model (`claude-sonnet-5-6` for `claude-code` and `anthropic`,
`gemini-4-neon-xhigh` for `antigravity`, and `project.DefaultModels()` for
`chatgpt`). Its stdout is one JSON object: `exit` is
Init's integer exit code; `configuration` is null if no valid configuration exists,
or an object with `path` (`.kogen/project.yaml`) and `content` (the exact UTF-8
YAML read after Init); and `error` is null on success or the error string on
failure. The process returns Init's exit code. Init's human-readable output and
any error go to stderr, an error with its indented detail lines. Existing valid configuration is reported on repeat runs.

### Use Antigravity for discovery

With a signed-in `agy` on PATH, run `KOGEN_INIT_ROUTE=antigravity kogen init`
or `KOGEN_INIT_ROUTE=antigravity ./kogen-setup /path/to/checkout`.
This opt-in uses Gemini 4 Neon (`gemini-4-neon-xhigh`) for discovery and writes Antigravity for Shape,
Build and Review when creating a new lineup. Existing lineups are preserved.
Setup leaves the default route selection unchanged. If the requested executor
is unavailable or fails, Setup stops without switching providers.

### Generate an application

For example, with Elixir/Mix, the Phoenix generator, PostgreSQL, make and Git
available, and Git author identity configured, run:

```sh
./kogen-setup generate elixir-phoenix-liveview my_app /path/to/empty-target
./kogen-setup /path/to/empty-target/my_app
```

The stack name must match `^[a-z][a-z0-9-]*$`; the app name must be
shell-safe: ASCII letters, digits, underscores, hyphens and internal single dots, starting with a letter or digit. The target is created if missing and refused if non-empty.
Generation fetches `https://stack.menu/generators/<stack>.json` and reads the
selected entry of `starting_points`, replacing every `{{app}}` with the app
name. Use `generate [--menu <prefix>] [--starting-point <n>] --generator-help <stack>`
to run any generator help commands listed under `command_details` for that
stack and starting point (commands containing a whitespace-delimited `help`,
`--help`, or `-h` token), printing their output to stderr without creating an
app directory; if none are listed, it prints a message stating so and exits 0.
Use `generate [--menu <prefix>] [--starting-point <n>] <stack> <app> <dir> [-- <generator-flag>...]`
to select another menu prefix (the URL is the prefix followed by the stack and
`.json`), choose a 1-based starting point (default `1`), or pass extra generator
flags after `--`. Each extra generator flag is shell-quoted as a single literal
argument and appended after `{{app}}` substitution to the first (`create`)
command for named recipes, or to the first non-`cd ` command
that contained `{{app}}` (falling back to the first command) for unnamed lists. An out-of-range or non-numeric `--starting-point` exits 2
before the target is created or any command runs. Commands run through the
shell, with output on stderr.

A commands object (named recipe) must provide nonblank `create`, `build`, `test` and `run`
strings. They run in that order: `create` in the target directory, and the rest
in `<target>/<app>`; the app directory must exist after `create`. An unnamed list of any length, including four, runs in order: commands start in the target directory, and a command
beginning with `cd ` changes the directory for subsequent commands without
running a process. After all commands finish the app directory must exist.

A starting point in either recipe form may declare `run_ready` alongside `commands`,
for example `{"url":"http://127.0.0.1:8080/","body":"ok"}`.
The `"url"` must be HTTP with a literal loopback IP and an explicit port from
1 to 65535; `"body"` must be a string. Invalid declarations fail before the
target is created or any command runs. On named recipes `run_ready` governs `run`;
on unnamed lists it governs the last non-`cd` command. When `run_ready` is absent on
a stack dev-server command, built-in loopback readiness stops the server once it answers HTTP 200 (go-service: with body `ok`), or accepts a command that exits 0 by itself.

Before launching the server command, generation refuses an address already accepting connections.
It waits without a startup cutoff for a live run process and a direct HTTP 200
matching `"body"` (built-in dev-server readiness takes any HTTP 200; go-service needs body `ok`). Redirects are not followed and no proxy is
used. When ready, the run process group and its descendants seen while their parent runs are stopped and reaped
before success. An early run exit is a failure, and interruption retains its signal
exit code while cleaning up the owned processes.

Commands are fetched and validated before the target is created or any command
runs. A failed fetch, missing or empty `commands`, a missing or blank named
command, or a placeholder other than `{{app}}`
stops generation with exit 1 and a JSON error naming the reason. Invalid stack names, invalid app names and
non-empty targets are refused before the fetch. Published generator files without
commands cannot be generated until they declare them.

For the Phoenix list form, the embedded template adds a `Makefile` whose `check` target
runs formatting and test-environment compilation with warnings as errors concurrently
by default. Tests run after successful compilation; Credo runs in strict mode after
formatting only when `mix.exs` lists `:credo`. If `MIX_ENV` or `MIX_BUILD_PATH` is
explicitly set, the checks run serially to avoid sharing build artifacts. Independent
checks finish even when another check fails, and any failure makes the aggregate fail.
When `config/dev.exs` or `config/test.exs` exists and contains
`hostname: "localhost",`, it is rewritten to read `PGHOST` and `PGPORT`,
defaulting to `localhost` and `5432`; otherwise the file is left as generated.

Only after the stack's checks succeed (`make check` for Phoenix list-form, `gofmt`/`go vet`/`go test` and `sh spec/check.sh` for Go, `sh spec/check.sh` for every other curated stack) does generation clean build outputs, initialize Git if needed, and leave one initial commit in `<target>/<app>` with `.gitignore` and a derived module or package name. Failures stop immediately and leave files in
place. Stdout is exactly one JSON object with `exit`, `path` (the generated app
path on success, otherwise null) and `error` (null on success). Progress and
command output go to stderr. The process exit matches `exit`: 0 for success,
2 for usage or refusal, 1 for execution failure, or the signal exit code for an
interruption. A failed command is named in the error.

For all 16 curated stacks (`elixir-phoenix-liveview`, `go-service`, `go-cli`, `rust-cli`, `rust-service`, `python-fastapi`, `python-django`, `python-scripts-workers`, `typescript-react-vite-browser`, `typescript-next-node`, `astro-content`, `expo-react-native`, `swift-swiftui-ios`, `kotlin-compose-android`, `laravel-livewire-postgresql`, and `rails-hotwire-postgresql`), generation writes a starting `spec/` directory with `spec/README.md`, one true Gherkin scenario in `spec/app.feature`, a test or check run by the stack's existing test tooling, and an executable `spec/check.sh` that `kogen init` configures as the named `spec` check in `.kogen/project.yaml`.

Generation does not run Init or replace its individual checks: `make check` is
an additional aggregate check Init may register. Other standalone invocations
are unchanged; pass a checkout literally named `generate` as `./generate`.

For `swift-swiftui-ios`, generation also writes shared screen sentences for Cucumber
feature files, which measure where elements are on the running app's screen:
`features/screen/steps.js`, `features/screen/driver.js`,
`features/screen/driver/Host.swift`, `features/screen/driver/project.yml`,
`features/screen/driver/ScreenDriverUITests.swift`, `features/steps/screen.js`
and `features/screen/README.md`, which names the sentences
and their limits. Running them needs a Mac with Xcode, XcodeGen and an iOS simulator,
and an app whose `project.yml` defines a scheme named like the app.

Generation for `swift-swiftui-ios` also writes an executable `scripts/screen`
command (`scripts/screen <screen-id> <approved-picture> <output-dir>`). It
builds and launches the app through `features/screen/driver.js`, captures
`<output-dir>/<screen-id>.png`, refuses an all-black capture, and writes
`<output-dir>/<screen-id>-side.png` with the approved picture on the left and
the capture on the right. It fails when the app quits on start, and refuses to
start while another run uses the same simulator or repository.

## Adopting Kogen

Sign in with a supported route using `kogen provider login`, then run `kogen init`. If multiple routes are available, choose one for discovery and the initial roles. Review the selected setup, fixers, checks, acceptance runner and anything left out in `.kogen/project.yaml`; review the team lineup in `.kogen/models.yaml`, correct project-specific omissions and commit the configuration changes.

## Packages

- `generate`: application generation, embedded Phoenix templates and the initial check-gated Git commit for Phoenix list-form generators.
- `setup`: `Init`, the `kogen init` workflow, with the validation and merging of the model's proposal, and the setup conversation's model-facing policy: the init prompt (`setup/prompts/init.md`) and the `submit_configuration` tool definition.
- `contract`: the contract suite: what kogen uses, pinned in tests that run in `go test ./...`: the `Init` signature and `InitInput`, the exit codes, the files written, the one commit and the one model request. An intended interface change edits it together with paired consumer items. See [contract/](contract/).

## Testing

Run `make check` before finishing a change.

```sh
go build ./... && go vet ./... && go test -race -count=1 ./...
```

`setup/testdata/init/mix-golden.json` holds recorded Elixir verification cases, and `setup/testdata/prompts_golden.json` and `defs_golden.json` the prompt and tool bytes the models have always received. After a deliberate change to their results, regenerate them (synthetic fixtures only, never live user data or providers), then review the diff and run the checks above without the flag:

```sh
go test ./... -update
```


## License

Apache License 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
