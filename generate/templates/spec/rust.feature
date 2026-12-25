Feature: Application entry point
  Scenario: Binary prints the starter greeting
    When the compiled binary runs
    Then it exits with status 0
    And standard output is "Hello, world!"
