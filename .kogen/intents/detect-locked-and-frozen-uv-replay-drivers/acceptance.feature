Feature: Detect locked and frozen uv replay drivers
  This feature checks that Init discovery over a committed tree returns the make command of a Makefile target whose recipe runs the tracked replay driver through uv run with the standalone locked or frozen flag, and still rejects every other command.

  Background:
    Given detect-locked-and-frozen-uv-replay-drivers: the discovery driver is compiled

  Scenario: Locked and frozen uv run. A tracked driver run through uv with --locked or --frozen, directly or through python, is returned as its make command
    When detect-locked-and-frozen-uv-replay-drivers: discovery runs over these committed trees:
      | target | recipe | tracked | untracked | replay |
      | replay | uv run --locked spec/replay.py | spec/replay.py | - | make replay |
      | replay | uv run --frozen python spec/replay.py | spec/replay.py | - | make replay |
      | replay | uv run --locked python3 ./spec/replay.py | spec/replay.py | - | make replay |
      | replay | uv run --frozen spec/replay.py | spec/replay.py | - | make replay |
      | replay | uv run --locked python -u spec/replay.py | spec/replay.py | - | make replay |
      | replay | CI=1 uv run --locked spec/replay.py | spec/replay.py | - | make replay |
      | replay | env CI=1 uv run --frozen python spec/replay.py | spec/replay.py | - | make replay |
    Then detect-locked-and-frozen-uv-replay-drivers: the discovered replay commands are the expected ones for every tree
    And detect-locked-and-frozen-uv-replay-drivers: the replay checks are the expected ones for every tree

  Scenario: Plain uv run. A tracked driver run through uv without a flag is still returned as its make command
    When detect-locked-and-frozen-uv-replay-drivers: discovery runs over these committed trees:
      | target | recipe | tracked | untracked | replay |
      | replay | uv run spec/replay.py | spec/replay.py | - | make replay |
      | replay | uv run python spec/replay.py | spec/replay.py | - | make replay |
    Then detect-locked-and-frozen-uv-replay-drivers: the discovered replay commands are the expected ones for every tree
    And detect-locked-and-frozen-uv-replay-drivers: the replay checks are the expected ones for every tree

  Scenario: Not a locked uv run. An absent command, another script, an unrelated command, a printed or other uv command, code, a module, an unknown option or an unusable driver creates no replay check
    When detect-locked-and-frozen-uv-replay-drivers: discovery runs over these committed trees:
      | target | recipe | tracked | untracked | replay |
      | replay | uv run --locked | spec/replay.py | - | - |
      | replay | uv run --frozen | spec/replay.py | - | - |
      | replay | uv run --locked other.py spec/replay.py | spec/replay.py other.py | - | - |
      | replay | uv run --frozen python other.py spec/replay.py | spec/replay.py other.py | - | - |
      | replay | uv run --locked pytest spec/replay.py | spec/replay.py | - | - |
      | replay | echo uv run --locked spec/replay.py | spec/replay.py | - | - |
      | replay | uv sync --locked spec/replay.py | spec/replay.py | - | - |
      | replay | uv run --locked python -c spec/replay.py | spec/replay.py | - | - |
      | replay | uv run --frozen python -m spec/replay.py | spec/replay.py | - | - |
      | replay | uv run --no-sync spec/replay.py | spec/replay.py | - | - |
      | replay | uv run --locked --no-sync spec/replay.py | spec/replay.py | - | - |
      | replay | uv run --locked spec/missing.py | spec/replay.py | - | - |
      | replay | uv run --frozen spec/replay.py | - | spec/replay.py | - |
    Then detect-locked-and-frozen-uv-replay-drivers: the discovered replay commands are the expected ones for every tree
    And detect-locked-and-frozen-uv-replay-drivers: the replay checks are the expected ones for every tree
