Feature: Home page
  Scenario: Next.js serves the starter home page
    When a client requests GET /
    Then the response status is 200
    And the HTML body contains the starter heading
