Feature: Recognize Mix run replay targets
  This feature checks that Init discovery over a committed tree returns the project's make replay command for a Makefile recipe that runs mix run on the tracked replay driver, and still rejects mentions, other files and untracked drivers.

  Background:
    Given discover-mix-run-replay-driver: the discovery driver is compiled

  Scenario: Mix run replay targets. A Makefile recipe that runs mix run on the tracked driver beside the model is returned as its make command, whatever the target is named
    When discover-mix-run-replay-driver: discovery runs over these committed trees:
      | target      | recipe                   | tracked         | untracked | replay           |
      | replay      | mix run spec/replay.exs  | spec/replay.exs | -         | make replay      |
      | verify-spec | mix run spec/replay.exs  | spec/replay.exs | -         | make verify-spec |
      | replay      | elixir spec/replay.exs   | spec/replay.exs | -         | make replay      |
    Then discover-mix-run-replay-driver: the discovered replay commands are the expected ones for every tree
    And discover-mix-run-replay-driver: the replay checks are the expected ones for every tree

  Scenario: Not a replay run. A printed command, a different file or a driver that is not tracked creates no replay check
    When discover-mix-run-replay-driver: discovery runs over these committed trees:
      | target | recipe                       | tracked                         | untracked       | replay |
      | replay | echo mix run spec/replay.exs | spec/replay.exs                 | -               | -      |
      | replay | mix run scripts/other.exs    | spec/replay.exs scripts/other.exs | -             | -      |
      | replay | mix run spec/replay.exs      | -                               | spec/replay.exs | -      |
    Then discover-mix-run-replay-driver: the discovered replay commands are the expected ones for every tree
    And discover-mix-run-replay-driver: the replay checks are the expected ones for every tree
