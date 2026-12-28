# Init workflow and recovery

`setup.Init` prepares a Git repository for Kogen and commits `.kogen/project.yaml`, `.kogen/models.yaml`, `.gitignore` (with `.kogen/local/`), and an acceptance bridge README when needed.

## Preconditions and refusals

Before asking any model or modifying tracked files, Init refuses and writes nothing when:

- the working directory is not inside a Git work tree (`environment/not_a_git_repo`, exit 3);
- Git `user.name` or `user.email` is missing (`environment/git_identity_missing`, exit 3);
- the repository has no commits yet and contains uncommitted files outside `.gitignore` (`environment/no_commits`, exit 3);
- any setup path (`.kogen/project.yaml`, `.kogen/models.yaml`, `.gitignore`, `features/steps/README.md`) has uncommitted changes without a matching failed-Init recovery record (`environment/dirty_tree`, exit 5);
- any setup write target or parent directory inside the checkout is a symbolic link (`environment/symlink_target`, exit 5);
- no usable provider login exists when a model request is required (`provider/login`, exit 4);
- the resolved Node is missing, does not run, or reports a version below 22 (or none), Kogen's Cucumber package is missing, or the bridge path conflicts (`environment/acceptance_unavailable`, exit 3).

In a committed repository a runner check that fails is found during verification, after the model request and the local run record. Init then refuses with `environment/acceptance_unavailable` (exit 3) and commits no configuration.

## Empty and already-initialized repositories

- On an empty Git repository (no commits and no uncommitted files besides `.gitignore`), Init resolves Kogen's acceptance tools without requiring exported environment variables, verifies the Cucumber bridge, writes `.kogen/project.yaml` with the verified bridge acceptance runner, `.kogen/models.yaml`, `features/steps/README.md`, and `.gitignore` with `.kogen/local/`, and makes the repository's first commit (`Initial commit`), exiting 0 without a model request. When the runner is unavailable, Init refuses with `environment/acceptance_unavailable` (exit 3) and writes nothing.
- When `.kogen/project.yaml` is already committed at HEAD, Init makes no model request and writes nothing, printing `Kogen is already initialized in <root>` and exiting 0.

## Failed-commit recovery ownership

- Immediately before committing, Init records the exact setup paths and bytes it wrote in `.kogen/local/init-recovery.json`.
- If `git commit` fails (for example due to a failing hook), Init returns `environment/commit_failed` (exit 3) and leaves the files uncommitted.
- On retry, Init commits the leftover files without running discovery again when the uncommitted setup paths and their exact contents match the recorded recovery snapshot. When `.kogen/local/init-recovery.json` is absent, legacy recovery still permits uncommitted `.kogen/project.yaml`, `.kogen/models.yaml`, and `.gitignore` alone, while refusing any other uncommitted setup path such as `features/steps/README.md`. Tampered or unrecorded setup files are refused with `environment/init_recovery_mismatch` (exit 5) without committing.

## Standalone CLI

- `kogen-setup <checkout>` emits exactly one JSON object on stdout (`exit`, `configuration`, `error`) and sends human-readable progress and errors to stderr, exiting with Init's exit code.
- Invalid CLI arity exits 2 and emits one JSON object on stdout with `exit: 2`, `configuration: null`, and a non-null `error`.

Scenarios: `features/init-workflow.feature`.
