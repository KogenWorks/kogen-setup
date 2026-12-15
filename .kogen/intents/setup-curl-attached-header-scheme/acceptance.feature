Feature: Preserve curl authorization schemes during credential redaction

  Scenario: Redact only the credential in curl authorization headers
    Then setup-curl-attached-header-scheme: the scanner returns the expected command and detection flag for each curl example
      """json
      [
        ["curl -H\"Authorization: Basic dXNlcjpwYXNz\" https://example.com", "curl -H\"Authorization: Basic ***\" https://example.com", true],
        ["curl -H'Authorization: Token s3cr3t' https://example.com", "curl -H'Authorization: Token ***' https://example.com", true],
        ["curl -H'Proxy-Authorization: Basic dXNlcjpwYXNz' https://example.com", "curl -H'Proxy-Authorization: Basic ***' https://example.com", true],
        ["curl --header=Authorization:\\ Bearer\\ s3cr3t https://example.com", "curl --header=Authorization:\\ Bearer\\ *** https://example.com", true],
        ["curl -H=Authorization:\\ Basic\\ dXNlcjpwYXNz https://example.com", "curl -H=Authorization:\\ Basic\\ *** https://example.com", true],
        ["curl -H \"Authorization: Basic dXNlcjpwYXNz\"", "curl -H \"Authorization: Basic ***\"", true],
        ["curl --proxy-header=Authorization:\\ Bearer\\ s3cr3t", "curl --proxy-header=Authorization:\\ Bearer\\ ***", true],
        ["curl --header=\"Accept: application/json\" https://example.com", "curl --header=\"Accept: application/json\" https://example.com", false]
      ]
      """
