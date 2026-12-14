Feature: Preserve shell parentheses during credential detection

  Scenario: Environment references inside parentheses stay unchanged
    Then setup-credentials-split-subshell-parens: credential detection returns these results
      """
      [
        ["(export TOKEN=$API_TOKEN)", "(export TOKEN=$API_TOKEN)", false],
        ["echo $(API_KEY=$MY_KEY)", "echo $(API_KEY=$MY_KEY)", false]
      ]
      """

  Scenario: Redaction keeps the surrounding shell parentheses
    Then setup-credentials-split-subshell-parens: credential detection returns these results
      """
      [
        ["(TOKEN=secret123)", "(TOKEN=***)", true],
        ["echo $(API_KEY=secret123)", "echo $(API_KEY=***)", true],
        ["result=$(API_KEY=secret123)", "result=$(API_KEY=***)", true]
      ]
      """

  Scenario: Quoted parentheses stay inside the redacted value
    Then setup-credentials-split-subshell-parens: credential detection returns these results
      """
      [
        ["TOKEN=\"sec(ret)\"", "TOKEN=\"***\"", true],
        ["TOKEN='sec(ret)'", "TOKEN='***'", true]
      ]
      """
