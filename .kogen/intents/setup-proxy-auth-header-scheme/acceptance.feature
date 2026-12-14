Feature: Classify credentials after Proxy-Authorization schemes

  Scenario: Proxy authorization environment references are not literals
    Then setup-proxy-auth-header-scheme: credential detection returns these results
      """
      [
        ["curl -H \"Proxy-Authorization: Basic $PROXY_CREDS\" https://example.com", false, "curl -H \"Proxy-Authorization: Basic $PROXY_CREDS\" https://example.com"],
        ["curl -H \"Proxy-Authorization: Bearer $PROXY_CREDS\" https://example.com", false, "curl -H \"Proxy-Authorization: Bearer $PROXY_CREDS\" https://example.com"],
        ["curl -H \"Proxy-Authorization: Token $PROXY_CREDS\" https://example.com", false, "curl -H \"Proxy-Authorization: Token $PROXY_CREDS\" https://example.com"],
        ["curl -H \"pRoXy-AuThOrIzAtIoN: bEaReR\t ${PROXY_CREDS}\" https://example.com", false, "curl -H \"pRoXy-AuThOrIzAtIoN: bEaReR\t ${PROXY_CREDS}\" https://example.com"]
      ]
      """

  Scenario: Proxy authorization literal redaction preserves the scheme
    Then setup-proxy-auth-header-scheme: credential detection returns these results
      """
      [
        ["curl -H \"Proxy-Authorization: Basic dXNlcjpwYXNz\" https://example.com", true, "curl -H \"Proxy-Authorization: Basic ***\" https://example.com"],
        ["curl -H \"Proxy-Authorization: Bearer dXNlcjpwYXNz\" https://example.com", true, "curl -H \"Proxy-Authorization: Bearer ***\" https://example.com"],
        ["curl -H \"pRoXy-AuThOrIzAtIoN: tOkEn\t dXNlcjpwYXNz\" https://example.com", true, "curl -H \"pRoXy-AuThOrIzAtIoN: tOkEn\t ***\" https://example.com"]
      ]
      """
