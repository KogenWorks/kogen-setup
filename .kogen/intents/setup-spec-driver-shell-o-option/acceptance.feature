Feature: Recognize shell replay drivers after named options
  This feature covers -o <option> and +o with a separate option name.
  The table exercises these call forms with their listed results:
  `initRunsDriver("bash -o pipefail spec/replay.sh", []string{"spec/replay.sh"})`
  `initRunsDriver("sh -o errexit spec/replay.sh", []string{"spec/replay.sh"})`
  `initRunsDriver("bash -o spec/replay.sh", []string{"spec/replay.sh"})`

  Scenario: Distinguish shell option names from replay scripts
    Given setup-spec-driver-shell-o-option: the only tracked driver is "spec/replay.sh"
    Then setup-spec-driver-shell-o-option: the replay recognizer returns the listed result for every command:
      | command                          | recognized |
      | bash -o pipefail spec/replay.sh   | true       |
      | sh -o errexit spec/replay.sh      | true       |
      | dash -o errexit spec/replay.sh    | true       |
      | zsh -o errexit spec/replay.sh     | true       |
      | ksh -o errexit spec/replay.sh     | true       |
      | bash +o pipefail spec/replay.sh   | true       |
      | sh +o errexit spec/replay.sh      | true       |
      | dash +o errexit spec/replay.sh    | true       |
      | zsh +o errexit spec/replay.sh     | true       |
      | ksh +o errexit spec/replay.sh     | true       |
      | bash -o spec/replay.sh            | false      |
      | bash +o spec/replay.sh            | false      |
      | node -o errexit spec/replay.sh    | false      |
      | node +o errexit spec/replay.sh    | false      |
