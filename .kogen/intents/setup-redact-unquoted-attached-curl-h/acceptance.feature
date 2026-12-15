Feature: Redact unquoted headers attached to curl -H

  Scenario: Redact only literal credentials in unquoted attached headers
    Then setup-redact-unquoted-attached-curl-h: scanning the command text returns each expected command and detection flag
      """
      [
        ["curl -HAuthorization:secret123 https://example.com", "curl -HAuthorization:*** https://example.com", true],
        ["curl -HAuthorization:\\ Bearer\\ secret123 https://example.com", "curl -HAuthorization:\\ Bearer\\ *** https://example.com", true],
        ["curl -HAuthorization:\\ Basic\\ secret123 https://example.com", "curl -HAuthorization:\\ Basic\\ *** https://example.com", true],
        ["curl -HAuthorization:\\ Token\\ secret123 https://example.com", "curl -HAuthorization:\\ Token\\ *** https://example.com", true],
        ["curl -HProxy-Authorization:\\ Basic\\ secret123 https://example.com", "curl -HProxy-Authorization:\\ Basic\\ *** https://example.com", true],
        ["curl -HX-Api-Key:secret123 https://example.com", "curl -HX-Api-Key:*** https://example.com", true],
        ["curl -HAccept:application/json https://example.com", "curl -HAccept:application/json https://example.com", false],
        ["curl -HAuthorization:$TOKEN https://example.com", "curl -HAuthorization:$TOKEN https://example.com", false]
      ]
      """
