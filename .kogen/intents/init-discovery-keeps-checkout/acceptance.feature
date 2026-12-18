Feature: Init discovery leaves the checkout as it found it
  This feature verifies that external discovery in kogen init leaves the repository
  checkout unchanged, removes newly created untracked files outside .kogen/local,
  and stops with exit 1 when hooks, git config, HEAD, the index, or tracked files change.

  Scenario: Clean discovery preserves pre-existing uncommitted changes and untracked files
    When init-discovery-keeps-checkout: init runs with pre-existing changes and discovery action "none"
    Then init-discovery-keeps-checkout: init succeeds without checkout warnings
    And init-discovery-keeps-checkout: pre-existing changes and untracked files remain intact

  Scenario: Editing a tracked file and adding an untracked file removes the untracked file and stops init
    When init-discovery-keeps-checkout: init runs with discovery action "edit-tracked-and-untracked"
    Then init-discovery-keeps-checkout: init stops with exit 1, reason "baseline_changed", and mentions "README.md"
    And init-discovery-keeps-checkout: the untracked file scratch.txt is removed
    And init-discovery-keeps-checkout: the tracked file edit remains and nothing was written by init

  Scenario: Adding only an untracked file removes it and completes init
    When init-discovery-keeps-checkout: init runs with discovery action "untracked-only"
    Then init-discovery-keeps-checkout: init succeeds without checkout warnings
    And init-discovery-keeps-checkout: the untracked file scratch.txt is removed

  Scenario: Staging a tracked file change in the index stops init
    When init-discovery-keeps-checkout: init runs with pre-existing changes and discovery action "index-only"
    Then init-discovery-keeps-checkout: init stops with exit 1, reason "baseline_changed", and mentions "index"
    And init-discovery-keeps-checkout: nothing was written by init and HEAD is unchanged

  Scenario: Creating a commit during discovery stops init
    When init-discovery-keeps-checkout: init runs with discovery action "commit"
    Then init-discovery-keeps-checkout: init stops with exit 1, reason "head_moved", and mentions "HEAD"
    And init-discovery-keeps-checkout: no .kogen files were written by init

  Scenario: Editing a Git hook during discovery stops init
    When init-discovery-keeps-checkout: init runs with discovery action "edit-hook"
    Then init-discovery-keeps-checkout: init stops with exit 1, reason "execution_state_changed", and mentions ".git/hooks/pre-commit"
    And init-discovery-keeps-checkout: nothing was written by init and HEAD is unchanged

  Scenario: Setting core.hooksPath in Git config stops init without printing the value
    When init-discovery-keeps-checkout: init runs with discovery action "set-hooks-path"
    Then init-discovery-keeps-checkout: init stops with exit 1, reason "execution_state_changed", and mentions "core.hooksPath"
    And init-discovery-keeps-checkout: output does not contain "/secret/hooks/sentinel-value"
    And init-discovery-keeps-checkout: nothing was written by init and HEAD is unchanged

  Scenario: Adding a file under .kogen/local is ignored
    When init-discovery-keeps-checkout: init runs with discovery action "kogen-local"
    Then init-discovery-keeps-checkout: init succeeds without checkout warnings
    And init-discovery-keeps-checkout: the file under ".kogen/local" remains

  Scenario: An erroring discovery round that edited a tracked file still reports the checkout change
    When init-discovery-keeps-checkout: init runs with discovery action "edit-tracked-and-error"
    Then init-discovery-keeps-checkout: init stops with exit 1, reason "baseline_changed", and mentions "README.md"
    And init-discovery-keeps-checkout: the tracked file edit remains and nothing was written by init

  Scenario: Editing more than 20 tracked files lists at most 20 paths and a remaining count
    When init-discovery-keeps-checkout: init runs with 25 tracked files and discovery action "edit-25-tracked"
    Then init-discovery-keeps-checkout: init stops with exit 1, reason "baseline_changed", and mentions "f01.txt"
    And init-discovery-keeps-checkout: stderr lists at most 20 changed paths followed by a remaining count of 5
    And init-discovery-keeps-checkout: nothing was written by init and HEAD is unchanged
