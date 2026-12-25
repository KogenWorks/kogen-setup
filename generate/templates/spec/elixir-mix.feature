Feature: Application greeting
  Scenario: Application module returns its greeting
    When the greeting function is called
    Then it returns :world
