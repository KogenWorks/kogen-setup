Feature: Packaged CLI entry point
  Scenario: Console script prints the starter greeting
    When the installed console script runs
    Then it exits with status 0
    And standard output contains "Hello from"
