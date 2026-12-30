Feature: Ignore transient runs and scaffold spec directories

  This feature ensures kogen-setup adds .kogen/runs/ to .gitignore without duplicating it on reruns, creates spec/prose/ and spec/features/ when absent without overwriting existing files, and does not create .kogen/intents/.

  Scenario: Empty repository gets .kogen/runs/ in .gitignore and scaffolded spec directories
    Given setup-gitignore-kogen-runs: an empty Git repository with identity
    When setup-gitignore-kogen-runs: I run kogen-setup on the repository
    Then setup-gitignore-kogen-runs: kogen-setup exits with code 0
    And setup-gitignore-kogen-runs: .gitignore contains ".kogen/runs/" exactly 1 time
    And setup-gitignore-kogen-runs: directories "spec/prose" and "spec/features" exist
    And setup-gitignore-kogen-runs: directory ".kogen/intents" does not exist

  Scenario: Rerunning kogen-setup does not duplicate .kogen/runs/ or overwrite existing spec files
    Given setup-gitignore-kogen-runs: an empty Git repository with identity and .gitignore containing ".kogen/runs/"
    When setup-gitignore-kogen-runs: I run kogen-setup on the repository
    And setup-gitignore-kogen-runs: file "spec/prose/notes.md" exists with content "keep me"
    And setup-gitignore-kogen-runs: I run kogen-setup on the repository
    Then setup-gitignore-kogen-runs: kogen-setup exits with code 0
    And setup-gitignore-kogen-runs: .gitignore contains ".kogen/runs/" exactly 1 time
    And setup-gitignore-kogen-runs: directories "spec/prose" and "spec/features" exist
    And setup-gitignore-kogen-runs: file "spec/prose/notes.md" has content "keep me"
    And setup-gitignore-kogen-runs: directory ".kogen/intents" does not exist

  Scenario: Existing .gitignore entries are preserved when adding .kogen/runs/
    Given setup-gitignore-kogen-runs: an empty Git repository with identity and .gitignore containing "node_modules"
    When setup-gitignore-kogen-runs: I run kogen-setup on the repository
    Then setup-gitignore-kogen-runs: kogen-setup exits with code 0
    And setup-gitignore-kogen-runs: .gitignore contains "node_modules" exactly 1 time
    And setup-gitignore-kogen-runs: .gitignore contains ".kogen/local/" exactly 1 time
    And setup-gitignore-kogen-runs: .gitignore contains ".kogen/runs/" exactly 1 time
