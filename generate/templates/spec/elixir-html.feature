Feature: Home page
  Scenario: Home page responds with success
    When a client requests GET /
    Then the response status is 200
    And the response body contains the home page content
