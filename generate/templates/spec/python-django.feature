Feature: Root web response
  Scenario: WSGI application serves the root route
    When a client requests GET /
    Then the response status is 200
    And the response body is non-empty
