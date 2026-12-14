Feature: Detect credential literals after Authorization schemes

  Scenario: Authorization environment references are not literals
    Then setup-init-credentials-auth-scheme-env: credential detection returns these results
      """json
      [
        ["curl -H \"Authorization: Basic $BASIC_TOKEN\" https://example.com", false, "curl -H \"Authorization: Basic $BASIC_TOKEN\" https://example.com"],
        ["curl -H \"Authorization: Token $API_TOKEN\" https://example.com", false, "curl -H \"Authorization: Token $API_TOKEN\" https://example.com"],
        ["curl -H \"Authorization: Bearer   $API_TOKEN\" https://example.com", false, "curl -H \"Authorization: Bearer   $API_TOKEN\" https://example.com"],
        ["curl -H \"Authorization: bAsIc\t${BASIC_TOKEN}\" https://example.com", false, "curl -H \"Authorization: bAsIc\t${BASIC_TOKEN}\" https://example.com"],
        ["curl -H \"Authorization: tOkEn \t ${API_TOKEN}\" https://example.com", false, "curl -H \"Authorization: tOkEn \t ${API_TOKEN}\" https://example.com"],
        ["curl -H \"Authorization: bEaReR\t${API_TOKEN}\" https://example.com", false, "curl -H \"Authorization: bEaReR\t${API_TOKEN}\" https://example.com"]
      ]
      """

  Scenario: Authorization literal redaction preserves the scheme
    Then setup-init-credentials-auth-scheme-env: credential detection returns these results
      """json
      [
        ["curl -H \"Authorization: Basic abc123\" https://api.invalid/health", true, "curl -H \"Authorization: Basic ***\" https://api.invalid/health"],
        ["curl -H \"Authorization: Token abc123\" https://api.invalid/health", true, "curl -H \"Authorization: Token ***\" https://api.invalid/health"],
        ["curl -H \"Authorization: Bearer abc123\" https://api.invalid/health", true, "curl -H \"Authorization: Bearer ***\" https://api.invalid/health"],
        ["curl -H \"Authorization: bAsIc\t abc123\" https://api.invalid/health", true, "curl -H \"Authorization: bAsIc\t ***\" https://api.invalid/health"],
        ["curl -H \"Authorization: tOkEn\t abc123\" https://api.invalid/health", true, "curl -H \"Authorization: tOkEn\t ***\" https://api.invalid/health"],
        ["curl -H \"Authorization: bEaReR\t abc123\" https://api.invalid/health", true, "curl -H \"Authorization: bEaReR\t ***\" https://api.invalid/health"]
      ]
      """

  Scenario: Existing credential forms retain their results
    Then setup-init-credentials-auth-scheme-env: credential detection returns these results
      """json
      [
        ["git clone https://bot:hunter2@git.invalid/x.git deps/x", true, "git clone https://bot:***@git.invalid/x.git deps/x"],
        ["git clone https://bot:$API_TOKEN@git.invalid/x.git", false, "git clone https://bot:$API_TOKEN@git.invalid/x.git"],
        ["NAME_TOKEN=user:pass tool", true, "NAME_TOKEN=*** tool"],
        ["tool --token=${API_KEY}", false, "tool --token=${API_KEY}"],
        ["tool --token abc:def", true, "tool --token ***"],
        ["tool --password \"$NPM_TOKEN\"", false, "tool --password \"$NPM_TOKEN\""]
      ]
      """
