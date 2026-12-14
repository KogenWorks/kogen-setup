Feature: Redact credentials in equals-form header flags

  Scenario: Redact header literals without changing shell syntax
    Then setup-cred-unquoted-header-flag: the scanner returns these command results
      """
      [
        ["curl --header=Authorization:secret", true, "curl --header=Authorization:***"],
        ["curl --header=X-Api-Key:secret123", true, "curl --header=X-Api-Key:***"],
        ["curl -H=\"Authorization: Bearer secret\"", true, "curl -H=\"Authorization: Bearer ***\""],
        ["curl -H=X-Api-Key:secret123", true, "curl -H=X-Api-Key:***"],
        ["curl -H=\"Authorization: Basic s3cret\" https://example.com", true, "curl -H=\"Authorization: Basic ***\" https://example.com"],
        ["curl -H='Authorization: Token s3cret' https://example.com", true, "curl -H='Authorization: Token ***' https://example.com"],
        ["tool --password=Authorization:secret", true, "tool --password=***"],
        ["curl --header=Authorization:$TOKEN", false, "curl --header=Authorization:$TOKEN"],
        ["curl -H=\"X-Api-Key: ${API_KEY}\"", false, "curl -H=\"X-Api-Key: ${API_KEY}\""]
      ]
      """
