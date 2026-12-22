Feature: Interrupted init leaves no .kogen files behind
  This feature verifies that an interrupted setup.Init leaves no run record or
  folders it created under .kogen, preserves any pre-existing .kogen files, and
  still keeps the failed run record when init ends with a refused check.

  Scenario: Init interrupted with SIGTERM during the model request leaves no .kogen directory
    When interrupted-init-writes-nothing: init runs in a repository without .kogen and is interrupted with "SIGTERM" during the model request
    Then interrupted-init-writes-nothing: init ends interrupted with exit 143, .kogen does not exist, HEAD is unchanged, and git status --porcelain is empty

  Scenario: Init interrupted with SIGINT or SIGHUP during the model request leaves no .kogen directory
    When interrupted-init-writes-nothing: init runs in a repository without .kogen and is interrupted with "SIGINT" and "SIGHUP" during the model request
    Then interrupted-init-writes-nothing: both runs end interrupted with exits 130 and 129, .kogen does not exist, HEAD is unchanged, and git status --porcelain is empty

  Scenario: Interrupted init preserves pre-existing .kogen files and leaves no record of its own
    When interrupted-init-writes-nothing: init is interrupted in repositories with pre-existing .kogen/models.yaml, a prior record file, or .kogen/project.yaml
    Then interrupted-init-writes-nothing: pre-existing .kogen files stay unchanged and no record file or folder created by this init remains

  Scenario: Init stopped by a refused check still keeps its failed run record
    When interrupted-init-writes-nothing: init runs with a refused check on both attempts
    Then interrupted-init-writes-nothing: init ends with exit 4 and leaves one run record with outcome "failed"
