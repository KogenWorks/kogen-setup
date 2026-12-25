Feature: Command line entry point
  Scenario: CLI runs and prints usage
    When the compiled CLI runs
    Then it exits with status 0
    And standard output is non-empty
