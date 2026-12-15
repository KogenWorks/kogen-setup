Feature: Redact credentials in bundled curl short headers

  Scenario: Preserve escaped spaces and the Bearer scheme
    Then setup-redact-combined-short-curl-header-flags: the scanner returns the expected text and detection flag for each command
      """
      curl -sHAuthorization:\ Bearer\ topsecret123 https://example.com
      curl -sHAuthorization:\ Bearer\ *** https://example.com
      true
      """

  Scenario: Preserve quoted Basic and Token schemes
    Then setup-redact-combined-short-curl-header-flags: the scanner returns the expected text and detection flag for each command
      """
      curl -sH'Authorization: Basic dXNlcjpwYXNz' https://example.com
      curl -sH'Authorization: Basic ***' https://example.com
      true

      curl -fH'Authorization: Token tok123' https://example.com
      curl -fH'Authorization: Token ***' https://example.com
      true

      curl -sfH"Authorization: Token tok123" https://example.com
      curl -sfH"Authorization: Token ***" https://example.com
      true
      """

  Scenario: Do not interpret an earlier option's attached value as a header
    Then setup-redact-combined-short-curl-header-flags: the scanner returns the expected text and detection flag for each command
      """
      curl -sXHAuthorization:\ Bearer\ topsecret123 https://example.com
      curl -sXHAuthorization:\ Bearer\ topsecret123 https://example.com
      false

      curl -sXH'Authorization: Basic dXNlcjpwYXNz' https://example.com
      curl -sXH'Authorization: Basic dXNlcjpwYXNz' https://example.com
      false
      """
