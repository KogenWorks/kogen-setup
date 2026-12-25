Feature: Service root endpoint
  Scenario: Root endpoint responds with ok
    When a client requests GET /
    Then the response status is 200
    And the response body is "ok"
