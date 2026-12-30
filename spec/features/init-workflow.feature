Feature: Init workflow, preconditions, recovery ownership, and standalone CLI

  Scenario: Empty Git repository initializes templates in one Initial commit without a model request
    Given an empty Git repository with identity
    When setup Init runs
    Then Init exits with code 0
    And the provider received 0 requests
    And the repository has 1 commit
    And the latest commit subject is "Initial commit"
    And the latest commit changed exactly ".gitignore,.kogen/models.yaml,.kogen/project.yaml,features/steps/README.md"
    And the written project config sets acceptance steps_dir to "features/steps"
    And file ".gitignore" contains ".kogen/local/"
    And file ".gitignore" contains ".kogen/runs/"

  Scenario: Standalone CLI reports written configuration as JSON and is idempotent on repeat runs
    Given an empty Git repository with identity
    When the standalone kogen-setup CLI runs on the repository
    Then the CLI exits with code 0
    And the CLI JSON reports exit 0 and configuration path ".kogen/project.yaml"
    And the repository has 1 commit
    When the standalone kogen-setup CLI runs on the repository
    Then the CLI exits with code 0
    And the CLI JSON reports exit 0 and configuration path ".kogen/project.yaml"
    And the repository has 1 commit

  Scenario: Standalone CLI reports usage error as JSON with exit 2
    When the standalone kogen-setup CLI runs with no arguments
    Then the CLI exits with code 2
    And the CLI JSON reports exit 2, null configuration, and error containing "usage:"

  Scenario: Standalone CLI accepts --model and writes current default models
    Given an empty Git repository with identity
    When the standalone kogen-setup CLI runs with "--model" "claude-sonnet-5-6" on the repository
    Then the CLI exits with code 0
    And file ".kogen/models.yaml" contains "model: claude-sonnet-5-6"
    When the standalone kogen-setup CLI runs with "--model" "claude-sonnet-5-6" on the repository
    Then the CLI exits with code 3
    And CLI stderr contains "already_initialized"

  Scenario: Init refuses non-Git directories, missing identity, and uncommitted files on an unborn branch
    Given a plain non-Git directory
    When setup Init runs
    Then Init fails with code 3 and error "environment/not_a_git_repo"
    Given an empty Git repository without identity
    When setup Init runs
    Then Init fails with code 3 and error "environment/git_identity_missing"
    Given an empty Git repository with identity
    And the repository has uncommitted file "main.go" with content "package main\n"
    When setup Init runs
    Then Init fails with code 3 and error "environment/no_commits"
    And the repository has no commits

  Scenario: Init refuses dirty setup paths, symlink write targets, and missing provider login
    Given a committed Git repository without Kogen config
    And the repository has uncommitted file ".gitignore" with content "tmp/\n"
    When setup Init runs
    Then Init fails with code 5 and error "environment/dirty_tree"
    Given a committed Git repository without Kogen config
    And the repository has a symlink at ".gitignore" pointing outside
    When setup Init runs
    Then Init fails with code 5 and error "environment/symlink_target"
    Given a committed Git repository without Kogen config and without provider login
    When setup Init runs
    Then Init fails with code 4 and error "provider/login"
    Given an empty Git repository with identity
    And acceptance tools are unavailable
    When setup Init runs
    Then Init fails with code 3 and error "environment/acceptance_unavailable"
    And the repository has no commits
    And file ".kogen" does not exist
    Given a committed Git repository without Kogen config
    And acceptance tools are unavailable
    When setup Init runs
    Then Init fails with code 3 and error "environment/acceptance_unavailable"
    And the provider received 0 requests
    And the repository HEAD is unchanged
    And file ".kogen" does not exist

  Scenario: Already initialized repository reports status without model calls or writes
    Given an already initialized Git repository
    When setup Init runs
    Then Init exits with code 0
    And Init stdout contains "Kogen is already initialized in "
    And the provider received 0 requests
    And the repository HEAD is unchanged

  Scenario: Failed commit recovery commits unchanged Init output and refuses edited or hand-written files
    Given a committed Git repository with a failing pre-commit hook
    And the provider replies with an empty valid configuration
    When setup Init runs
    Then Init fails with code 3 and error "environment/commit_failed"
    And the repository HEAD is unchanged
    When the pre-commit hook is removed
    And setup Init runs
    Then Init exits with code 0
    And the provider received 1 requests
    And the latest commit subject is "Add Kogen configuration"
    Given a committed Git repository with a failing pre-commit hook
    And the provider replies with an empty valid configuration
    When setup Init runs
    Then Init fails with code 3 and error "environment/commit_failed"
    When the pre-commit hook is removed
    And I append "# tampered\n" to ".kogen/project.yaml"
    And setup Init runs
    Then Init fails with code 5 and error "environment/init_recovery_mismatch"
    And the repository HEAD is unchanged
    Given a committed Git repository without Kogen config
    And the repository has hand-written uncommitted Kogen setup files
    When setup Init runs
    Then Init fails with code 5 and error "environment/init_recovery_mismatch"
    And the repository HEAD is unchanged
