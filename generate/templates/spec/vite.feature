Feature: Home page shell
  Scenario: Vite dev server serves the application root
    When a client requests GET /
    Then the response status is 200
    And the HTML body contains id="root"
