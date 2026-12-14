Feature: Redact credentials in quoted header flag values

  Scenario: Classify quoted header flag values without changing their syntax
    Then setup-cred-header-flag-equals: the credential scanner returns these results
      """
      [
        ["curl --header=\"Authorization: Bearer s3cret\" https://example.com", true, "curl --header=\"Authorization: Bearer ***\" https://example.com"],
        ["curl --header='X-API-Key: s3cret' https://example.com", true, "curl --header='X-API-Key: ***' https://example.com"],
        ["curl --header=\"Authorization: Basic s3cret\" https://example.com", true, "curl --header=\"Authorization: Basic ***\" https://example.com"],
        ["curl --flag='Authorization: Token s3cret' https://example.com", true, "curl --flag='Authorization: Token ***' https://example.com"],
        ["curl --header=\"Authorization: Bearer $API_TOKEN\" https://example.com", false, "curl --header=\"Authorization: Bearer $API_TOKEN\" https://example.com"],
        ["curl --header='X-API-Key: ${API_KEY}' https://example.com", false, "curl --header='X-API-Key: ${API_KEY}' https://example.com"],
        ["curl --header=\"Accept: application/json\" https://example.com", false, "curl --header=\"Accept: application/json\" https://example.com"]
      ]
      """
