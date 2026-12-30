# Ignore transient runs and scaffold spec

Slug: setup-gitignore-kogen-runs
Model: not applicable — adding one .gitignore line and creating two directories when absent has no state machine

Acceptance:
- .kogen/intents/setup-gitignore-kogen-runs/acceptance.feature
- features/steps/setup-gitignore-kogen-runs__setup.js

Update `kogen-setup` so initializing a repository ensures `.gitignore` contains `.kogen/runs/` (used for transient `.kogen/runs/<slug>/` working files) without duplicating it on reruns, creates `spec/prose/` and `spec/features/` when absent without overwriting existing files, and does not create `.kogen/intents/`.

Existing `.kogen/intents/` directories are neither deleted nor migrated. Prompts and model-calling logic are unchanged. Empty `spec/prose/` and `spec/features/` directories are created on disk without placeholder files so the committed file set remains unchanged.

## Decisions
- Add `initRunsIgnore = ".kogen/runs/"` alongside `initIgnore = ".kogen/local/"` in `setup/init.go` and apply `initWithLine` to `.gitignore` for both entries in `initWriteFiles` so `.gitignore` always contains `.kogen/runs/` once without duplicating it when already present or on reruns (evidence: setup/init.go) (source: request)
- Create `spec/prose/` and `spec/features/` with `os.MkdirAll` in `initWriteFiles` without writing placeholder files, so existing files inside `spec/{prose,features}/` are never overwritten and the committed file list stays unchanged (evidence: setup/init.go; contract/files_test.go) (source: request)
- Keep the already-initialized early return in `setup/init.go` unchanged so rerunning `kogen-setup` on an initialized repository makes no writes, no commits, and no model calls (evidence: setup/init.go; contract/exit_test.go; spec/prose/init-workflow.md) (source: request)
- Do not create `.kogen/intents/`, and do not delete or migrate any existing `.kogen/intents/` directory (evidence: setup/init.go) (source: request)
- Do not change prompts or model-calling logic (source: request)
- Update existing tests in `setup/init_test.go` and `contract/files_test.go` and existing spec documentation in `spec/prose/init-workflow.md`, `spec/features/init-workflow.feature`, and `contract/README.md` to reflect `.kogen/runs/` in `.gitignore` and `spec/{prose,features}/` scaffolding (evidence: setup/init_test.go; contract/files_test.go; contract/README.md; spec/prose/init-workflow.md; spec/features/init-workflow.feature) (source: request)

## Source comparison
- `.gitignore` contains `.kogen/runs/` without duplication on reruns: addressed in `initWriteFiles` via `initWithLine` and covered by unit/contract tests and acceptance scenarios.
- `spec/prose/` and `spec/features/` created when absent without overwriting existing files: addressed in `initWriteFiles` via `os.MkdirAll` and covered by unit tests and acceptance scenarios.
- `.kogen/intents/` not created: addressed and asserted in acceptance scenarios and unit tests.
- Do not delete or migrate existing `.kogen/intents/` directories: preserved.
- Do not change prompts or model-calling logic: preserved.
- Preserved literals: `.kogen/runs/<slug>/`, `spec/{prose,features}/`, `kogen-setup`, `.kogen/runs/`, `.gitignore`, `spec/prose/`, `spec/features/`, `.kogen/intents/`.

## Tests
- `.gitignore` contains `.kogen/runs/` alongside `.kogen/local/` without duplicating on reruns: update `TestInitFirstCommitOfAnEmptyRepository` and `TestInitEmptyRepositoryKeepsAnExistingGitignore` in `setup/init_test.go`, and `TestInitFirstCommitOfAnEmptyRepository` and `TestInitWritesTheConfigurationAndTheBridgeInOneCommit` in `contract/files_test.go` (integration)
- `spec/prose/` and `spec/features/` are created when absent without overwriting existing files, and `.kogen/intents/` is not created: add a test in `setup/init_test.go` verifying directory creation, existing file preservation, rerun idempotency, and absence of `.kogen/intents/` (integration)
- `kogen-setup` CLI updates `.gitignore` with `.kogen/runs/` once, is idempotent on rerun, scaffolds `spec/prose/` and `spec/features/`, preserves existing entries and files, and does not create `.kogen/intents/`: scenarios in `.kogen/intents/setup-gitignore-kogen-runs/acceptance.feature` (scenario)
- Already-initialized repository reports initialization without writes or model requests: `TestInitSucceedsWithExitZero` in `contract/exit_test.go` (existing)

## Feasibility
- none
