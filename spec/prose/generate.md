# Application generation

`kogen-setup generate` scaffolds a new application from a stack menu JSON document before `setup.Init` is run.

## Invocation and output contract

- Usage: `kogen-setup generate [--menu <prefix>] [--starting-point <n>] [--generator-help] <stack> [<app> <dir> [-- <generator-flag>...]]`.
- Stdout is always one compact JSON object with `exit`, `path` (generated app path on success, otherwise `null`), and `error` (`null` on success). Command output and progress go to stderr.
- Exit codes: 0 on success, 2 on usage or input refusal, 1 on fetch/validation/execution failure, or the signal exit code on interruption.

## Validation before side effects

- Before fetching the menu or creating the target directory, `generate` refuses invalid stack names (`^[a-z][a-z0-9-]*$`), unsafe app names (`^[A-Za-z0-9][A-Za-z0-9_-]*$`), non-empty target directories, and non-positive `--starting-point` values with exit 2.
- After fetching `<menu>/<stack>.json`, out-of-range `--starting-point` exits 2; missing commands, blank required named commands (`create`, `build`, `test`, `run`), unsupported `{{...}}` placeholders other than `{{app}}`, and malformed `run_ready` declarations exit 1 before creating the target directory or running any command.

## Recipes, flags, help, and readiness

- **Named recipes** run `create` in `<target>` (requiring `<target>/<app>` to exist afterward), then `build`, `test`, and `run` in `<target>/<app>`.
- **Unnamed command lists** run commands sequentially from `<target>`, handling `cd <dir>` directives in-process and requiring `<target>/<app>` to exist at the end.
- **Extra flags** after `--` are shell-quoted individually and appended to `create` (named) or the first non-`cd ` command containing `{{app}}` (unnamed, else first command).
- **`--generator-help`** runs `command_details` entries containing a standalone `help`, `--help`, or `-h` token and prints output to stderr without creating a target directory; if none exist, it prints a notice and exits 0.
- **`run_ready`** (named recipes only) requires an HTTP literal-loopback URL with explicit port 1..65535 and a string body. It refuses an address already accepting connections, launches `run`, polls directly without following redirects until HTTP 200 matches `body` byte-for-byte, stops and reaps the service process group before exiting 0, and fails if `run` exits before readiness.

## Starting spec

- Once the starting point's commands succeed, `generate` writes a starting `spec/` with a README, one Gherkin scenario, an executable `check.sh` and one native test (`tests/spec.rs` for Rust) for `elixir-phoenix-liveview`, `go-service`, `go-cli`, `rust-cli`, `rust-service`, `python-fastapi`, `python-django`, `python-scripts-workers`, `typescript-react-vite-browser`, `typescript-next-node` and `astro-content`, and none for other stacks.

## Phoenix list-form flow

- For `elixir-phoenix-liveview` list-form menus, generation writes the embedded `Makefile` with a `check` target, rewrites `hostname: "localhost",` in `config/dev.exs` and `config/test.exs` to read `PGHOST` and `PGPORT` (defaulting to `"localhost"` and `5432`), runs `make check`, and initializes Git with one commit only after `make check` succeeds.

Scenarios: `features/generate.feature`.
