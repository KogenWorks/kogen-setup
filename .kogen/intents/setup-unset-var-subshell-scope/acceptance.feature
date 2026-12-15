Feature: Isolate unset-variable tracking in subshells

  Scenario: A subshell assignment does not set the outer name
    This exercises initUnsetVariables("(FOO=1); echo $FOO", nil).
    When setup-unset-var-subshell-scope: the scanner reads this input:
      """
      {"command":"(FOO=1); echo $FOO","env":null}
      """
    Then setup-unset-var-subshell-scope: the scanner reports exactly these unset names:
      """
      ["FOO"]
      """

  Scenario: An inner reference does not hide an unset outer reference
    This exercises initUnsetVariables("(FOO=1; echo $FOO); echo $FOO", nil).
    When setup-unset-var-subshell-scope: the scanner reads this input:
      """
      {"command":"(FOO=1; echo $FOO); echo $FOO","env":null}
      """
    Then setup-unset-var-subshell-scope: the scanner reports exactly these unset names:
      """
      ["FOO"]
      """

  Scenario: A command substitution assignment does not set the outer name
    This exercises initUnsetVariables("$(FOO=1); echo $FOO", nil).
    When setup-unset-var-subshell-scope: the scanner reads this input:
      """
      {"command":"$(FOO=1); echo $FOO","env":null}
      """
    Then setup-unset-var-subshell-scope: the scanner reports exactly these unset names:
      """
      ["FOO"]
      """

  Scenario: A subshell unset leaves the outer environment name set
    This exercises initUnsetVariables("(unset FOO); echo $FOO", []string{"FOO=1"}).
    When setup-unset-var-subshell-scope: the scanner reads this input:
      """
      {"command":"(unset FOO); echo $FOO","env":["FOO=1"]}
      """
    Then setup-unset-var-subshell-scope: the scanner reports exactly these unset names:
      """
      []
      """

  Scenario: Within a subshell an assignment sets the name
    When setup-unset-var-subshell-scope: the scanner reads this input:
      """
      {"command":"(FOO=1; echo $FOO)","env":null}
      """
    Then setup-unset-var-subshell-scope: the scanner reports exactly these unset names:
      """
      []
      """

  Scenario: Within a subshell unset clears an inherited name
    When setup-unset-var-subshell-scope: the scanner reads this input:
      """
      {"command":"(unset FOO; echo $FOO)","env":["FOO=1"]}
      """
    Then setup-unset-var-subshell-scope: the scanner reports exactly these unset names:
      """
      ["FOO"]
      """
