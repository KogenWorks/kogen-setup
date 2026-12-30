# Discovery, validation, and verification

On an uninitialized repository with commits, Init detects project commands and maintained spec assets from HEAD, asks the shaping model once, verifies every candidate on an isolated copy of committed HEAD, and commits only what passed.

## Deterministic detection and maintained spec assets

- Init inspects committed root manifests (`mix.exs`, `package.json`, `go.mod`, `cli/go.mod`) and tracked spec files (`.feature`, `.qnt`, companion `.md`, bindings directories `steps/` or `step_definitions/`, and replay drivers executed by a `package.json` script or `Makefile` target).
- When maintained feature bindings exist beside tracked `.feature` files, Init configures Kogen's acceptance runner to use that bindings directory without creating `features/steps/README.md`.
- A tracked `spec/check.sh` counts as a spec asset on its own: Init proposes it as the `spec` check through a `package.json` script or `Makefile` target that runs it, otherwise by running the script itself, leaving out a non-executable script that is not POSIX sh. It is not added again when a detected command already runs it.
- When tracked `.qnt` models exist, Init adds Quint typecheck candidates when `KOGEN_QUINT` is available and qualifies declared replay commands like ordinary checks, reporting missing replay commands or unavailable Quint tools separately.

## Route selection

- Init builds routes only from saved `chatgpt` and `anthropic` logins plus `claude-code` and `antigravity`.
- Saved credentials for removed providers (such as `supergrok` or `openai-compatible`) are not offered as init routes and receive the ordinary `not signed in` refusal (`provider/login`, exit 4) with no special-case message.
- Without an interactive terminal, a single saved provider login is selected automatically.
- `KOGEN_INIT_ROUTE` selects a named route when available and refuses an unavailable route with `provider/selection_required` (exit 4) before writing.
- With multiple saved logins and `KOGEN_INIT_ROUTE` unset, unattended Init refuses with `provider/selection_required` (exit 4) instead of prompting.

## Model proposal and validation

- Init asks the shaping model with `submit_configuration` (and `read_file` for tracked HEAD files).
- Proposals are validated before running any command and rejected with actionable problems for:
  - embedded credential literals (redacted to `***` in the error message);
  - dependency-only lockfiles or manifests (`package-lock.json`, `go.mod`, `go.sum`, `mix.lock`) in `protect`;
  - checks that install dependencies, run long-running watch/dev servers, mutate Git state, mask failures (`|| true`), run nothing, or reference unset environment variables.
- One invalid or missing `submit_configuration` response is returned to the model for correction; a second invalid response fails with `provider/init_invalid` (exit 4) and writes nothing.

## Verification on a committed copy

- Candidates run in a disposable copy of committed HEAD (so unrelated uncommitted working-tree edits are excluded from verification and remain uncommitted after Init).
- Setup commands must succeed twice cleanly without mutating tracked files; checks must pass twice, must not mutate tracked files, and must not report zero tests executed; fixers must be repeatable, must not alter protected files, and must not break any kept check.
- Failed candidates are omitted from `.kogen/project.yaml` and listed under `Left out:`.

Scenarios: `features/discovery-and-verification.feature`.
