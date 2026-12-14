Feature: Run independent checks in generated Phoenix projects concurrently
  This feature uses the standalone Setup command and plain make check. Mix doubles rendezvous at a barrier rather than relying on check durations. Labeled output may include additional prefixes. The interruption case observes closure of the held worker connections, not a particular cleanup signal or handler message.

  Background:
    Given setup-parallel-generated-checks: the standalone Setup command is built

  Scenario Outline: The generated default schedule preserves the checks on the supported Make and shell
    Given setup-parallel-generated-checks: the platform Make and shell are available
    And setup-parallel-generated-checks: Setup has generated a Phoenix app "<configuration>" Credo
    When setup-parallel-generated-checks: I run plain make check with failures ""
    Then setup-parallel-generated-checks: the independent checks overlap and the original commands respect their dependencies
    Then setup-parallel-generated-checks: make waits and reports each outcome and returns the aggregate result

    Examples:
      | configuration |
      | without       |
      | with          |

  Scenario Outline: Failed checks remain visible without stopping independent work
    Given setup-parallel-generated-checks: Setup has generated a Phoenix app "with" Credo
    When setup-parallel-generated-checks: I run plain make check with failures "<failures>"
    Then setup-parallel-generated-checks: the independent checks overlap and the original commands respect their dependencies
    Then setup-parallel-generated-checks: make waits and reports each outcome and returns the aggregate result

    Examples:
      | failures       |
      | format         |
      | format compile |

  Scenario: Interrupt and rerun checks in the same project
    Given setup-parallel-generated-checks: Setup has generated a Phoenix app "with" Credo
    When setup-parallel-generated-checks: I interrupt make check after both independent checks and a descendant are active
    Then setup-parallel-generated-checks: the interrupted run fails and leaves no check or descendant running
    When setup-parallel-generated-checks: I run plain make check with failures ""
    Then setup-parallel-generated-checks: the independent checks overlap and the original commands respect their dependencies
    Then setup-parallel-generated-checks: make waits and reports each outcome and returns the aggregate result
    When setup-parallel-generated-checks: I run plain make check with failures ""
    Then setup-parallel-generated-checks: the independent checks overlap and the original commands respect their dependencies
    Then setup-parallel-generated-checks: make waits and reports each outcome and returns the aggregate result

  Scenario: Init preserves an existing project's Makefile and ordered checks
    When setup-parallel-generated-checks: Setup initializes and reopens an existing project with custom checks
    Then setup-parallel-generated-checks: the project keeps its own checks and its declared order

  Scenario: Real Mix checks still work with the local Make and shell
    When setup-parallel-generated-checks: Setup generates from a local recipe with real Mix checks
    Then setup-parallel-generated-checks: the generated project passes real formatting compilation and ExUnit
