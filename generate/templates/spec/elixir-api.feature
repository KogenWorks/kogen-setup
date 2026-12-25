Feature: JSON API error responses
  Scenario: Missing resource renders JSON not found error
    When the JSON error view renders 404.json
    Then it returns the Not Found detail payload
