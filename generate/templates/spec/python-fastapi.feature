Feature: Root API endpoint
  Scenario: Root endpoint returns the greeting payload
    When a client requests GET /
    Then the response status is 200
    And the JSON body is {"message": "Hello World"}
