# Skip git global options in remote host detection

Slug: setup-remote-host-git-global-options
Model: not applicable — remote host detection is a stateless classification of one command string, with no state transitions.
Acceptance:
- .kogen/intents/setup-remote-host-git-global-options/acceptance.feature
- features/steps/setup-remote-host-git-global-options__remote.js
- features/steps/setup-remote-host-git-global-options__driver/remote_host_acceptance_test.go.txt

In `kogen-setup`, `initPartsContactRemoteHost` (`setup/init_remote_host.go:36-49`) reads `words[1]` directly as the git subcommand, so git global options before `fetch`, `pull`, `clone` or `ls-remote` bypass remote-host detection: on commit `9a88bf22`, `initContactsRemoteHost("git -C sub fetch https://example.com/repo.git")` returns `false`.

Change `initPartsContactRemoteHost` in `setup/init_remote_host.go` so that leading git global options, such as `-C <dir>`, `-c <k=v>`, `--git-dir <path>`, `--git-dir=<path>`, `--work-tree <path>`, `--work-tree=<path>`, `--no-pager` and `--bare`, are skipped before the git subcommand and its arguments are read. `initContactsRemoteHost` then returns `true` for `git -C sub fetch https://example.com/repo.git`, `git -c core.sshCommand=ssh ls-remote https://example.com/repo.git` and `git --git-dir=.git pull origin` (when `origin` is a remote), and keeps returning `false` for local paths and non-network git commands such as `git -C sub status` and `git -C sub fetch ./local`.

Nothing is retired. No setting, option or fallback is added, and no comments are added to the code. Commands without global options behave exactly as before.

## Decisions
- Leading git words that begin with `-` are global options and are skipped; the exact words `-C`, `-c`, `--git-dir` and `--work-tree` also consume the next word as their value, so a value such as `fetch` in `git -C fetch status` is never read as the subcommand. The first remaining word is the subcommand and the words after it are its arguments, as before. (decision: D1, round 1) (constraint: no comments, options or fallbacks) (evidence: setup/init_remote_host.go; setup/init_remote_host_test.go) (source: request)
- `git --git-dir=.git pull origin` is remote only when `origin` is among the known remote names that `initContactsRemoteHostWithRemotes` receives, as for `git pull origin` today; `initContactsRemoteHost` passes no remote names. (decision: D2, round 1) (evidence: setup/init_remote_host.go; setup/init.go) (source: request)
- The acceptance runs the real `initContactsRemoteHostWithRemotes` through a Go test helper that is injected into the `setup` package only in a scratch `go test -c -overlay` build, so no production or test file is copied or changed by the acceptance; async steps use `{timeout: -1}` with no child deadline. (decision: D3, round 1) (evidence: setup/init_remote_host_test.go) (assumption: building the setup test binary with `go test -overlay` is available in the acceptance environment, as the Go toolchain already is for the existing Go tests; a scratch run showed baseline 9 of 14 scenarios red, correct 14 of 14 green and all 7 wrong overlays red) (source: request)
- The Request's listed Room decisions (setup covers every stack in stack.menu, model calls through kogen-executor, reusable modules before a library, no AGENTS.md or GEMINI.md, no hard limits) add nothing to this change. (decision: D4, round 1) (source: request)

## Source comparison
- Addressed — Request problem: `kogen-setup`, `setup/init_remote_host.go:36-49`, and `initContactsRemoteHost("git -C sub fetch https://example.com/repo.git")` returning `false` are the reproducing case; the scenario "A directory option before fetch of a remote URL" runs it and wants `true`.
- Addressed — Request 1: leading global options (`-C`, `-c`, `--git-dir` with a separate value and with `=`, `--work-tree` in both forms, `--no-pager`, `--bare`) are skipped before the subcommand (scenarios for each form and the several-options scenario; D1).
- Addressed — Request 2: the three remote examples return true and the local and non-network examples return false (scenarios "A directory option before fetch of a remote URL", "A config option before ls-remote of a remote URL", "An equals git-dir option before pull of a named remote", "A non-network git command with a directory option stays local", "Fetch of a local path with a directory option stays local", "Pull of a name that is not a remote stays local"; D2).
- Addressed — Request 3: Go unit tests in `setup` cover leading global options for remote and local targets (Tests below).
- Addressed — Request 4: every check in `.kogen/project.yaml` must pass, including the existing `TestInitContactsRemoteHost` and `TestInitValidatePullRemoteNames`.
- Omitted or conflicting: none.

## Tests
- Leading global options are skipped before fetch, pull, clone and ls-remote of remote targets, with and without sudo, env, command and time prefixes: add cases to `TestInitContactsRemoteHost` in setup/init_remote_host_test.go (unit)
- Local targets and non-network git commands with leading global options stay false, and an option value that spells a subcommand is not the subcommand: add cases to the same table in setup/init_remote_host_test.go (unit)
- A global option before `pull` of a real remote name is reported by Validate as contacting a remote host and before a non-remote path is not: add cases to `TestInitValidatePullRemoteNames` in setup/init_remote_host_test.go (unit)
- The same behavior through the real function: the feature's scenarios (scenario)
- Commands without global options are unchanged: the existing cases of `TestInitContactsRemoteHost` (existing)

## Feasibility
- none
