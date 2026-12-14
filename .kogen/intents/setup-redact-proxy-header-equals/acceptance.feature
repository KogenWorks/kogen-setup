Feature: Redact credential literals in unquoted proxy header flags

  Scenario: Scan an unquoted equals-form proxy header
    Then setup-redact-proxy-header-equals: the scanner returns the expected text and detection flag for each command
      """
      [
        ["curl --proxy-header=Proxy-Authorization:secret https://example.com", "curl --proxy-header=Proxy-Authorization:*** https://example.com", true],
        ["curl --proxy-header=Authorization:Bearer\\ secret https://example.com", "curl --proxy-header=Authorization:Bearer\\ *** https://example.com", true],
        ["curl --proxy-header=Proxy-Authorization:Basic\\ secret https://example.com", "curl --proxy-header=Proxy-Authorization:Basic\\ *** https://example.com", true],
        ["curl --proxy-header=Proxy-Authorization:Token\\ secret https://example.com", "curl --proxy-header=Proxy-Authorization:Token\\ *** https://example.com", true],
        ["curl --proxy-header=Proxy-Authorization:$TOKEN https://example.com", "curl --proxy-header=Proxy-Authorization:$TOKEN https://example.com", false],
        ["curl --proxy-header=Authorization:Bearer\\ ${TOKEN} https://example.com", "curl --proxy-header=Authorization:Bearer\\ ${TOKEN} https://example.com", false]
      ]
      """
