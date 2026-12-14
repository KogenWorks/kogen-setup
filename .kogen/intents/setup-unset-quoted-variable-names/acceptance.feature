Feature: Recognize quoted variable names in unset

  Scenario: Plain unset clears a double-quoted name
    When setup-unset-quoted-variable-names: the scanner reads this command without environment entries:
      """
      FOO=1; unset "FOO"; echo $FOO
      """
    Then setup-unset-quoted-variable-names: the scanner reports exactly these unset names:
      """
      ["FOO"]
      """

  Scenario: Plain unset clears a single-quoted name
    When setup-unset-quoted-variable-names: the scanner reads this command without environment entries:
      """
      FOO=1; unset 'FOO'; echo $FOO
      """
    Then setup-unset-quoted-variable-names: the scanner reports exactly these unset names:
      """
      ["FOO"]
      """

  Scenario: Variable mode clears a double-quoted name
    When setup-unset-quoted-variable-names: the scanner reads this command without environment entries:
      """
      FOO=1; unset -v "FOO"; echo $FOO
      """
    Then setup-unset-quoted-variable-names: the scanner reports exactly these unset names:
      """
      ["FOO"]
      """

  Scenario: Variable mode clears a single-quoted name
    When setup-unset-quoted-variable-names: the scanner reads this command without environment entries:
      """
      FOO=1; unset -v 'FOO'; echo $FOO
      """
    Then setup-unset-quoted-variable-names: the scanner reports exactly these unset names:
      """
      ["FOO"]
      """

  Scenario: End of options allows a single-quoted name
    When setup-unset-quoted-variable-names: the scanner reads this command without environment entries:
      """
      FOO=1; unset -- 'FOO'; echo $FOO
      """
    Then setup-unset-quoted-variable-names: the scanner reports exactly these unset names:
      """
      ["FOO"]
      """

  Scenario: End of options allows a double-quoted name
    When setup-unset-quoted-variable-names: the scanner reads this command without environment entries:
      """
      FOO=1; unset -- "FOO"; echo $FOO
      """
    Then setup-unset-quoted-variable-names: the scanner reports exactly these unset names:
      """
      ["FOO"]
      """

  Scenario: Variable mode after the marker clears multiple quoted names
    When setup-unset-quoted-variable-names: the scanner reads this command without environment entries:
      """
      FOO=1; BAR=2; unset -v -- "FOO" 'BAR'; echo $BAR $FOO
      """
    Then setup-unset-quoted-variable-names: the scanner reports exactly these unset names:
      """
      ["BAR","FOO"]
      """

  Scenario: Function mode preserves the double-quoted variable
    When setup-unset-quoted-variable-names: the scanner reads this command without environment entries:
      """
      FOO=1; unset -f "FOO"; echo $FOO
      """
    Then setup-unset-quoted-variable-names: the scanner reports exactly these unset names:
      """
      []
      """

  Scenario: Function mode preserves the single-quoted variable
    When setup-unset-quoted-variable-names: the scanner reads this command without environment entries:
      """
      FOO=1; unset -f 'FOO'; echo $FOO
      """
    Then setup-unset-quoted-variable-names: the scanner reports exactly these unset names:
      """
      []
      """

  Scenario: Another command's quoted argument does not clear a variable
    When setup-unset-quoted-variable-names: the scanner reads this command without environment entries:
      """
      FOO=1; BAR=2; echo unset "FOO"; unset "BAR"; echo $FOO $BAR
      """
    Then setup-unset-quoted-variable-names: the scanner reports exactly these unset names:
      """
      ["BAR"]
      """

  Scenario: A dynamic quoted operand does not clear a literal variable
    When setup-unset-quoted-variable-names: the scanner reads this command without environment entries:
      """
      BAR=FOO; FOO=1; REF=1; unset "$BAR"; unset "REF"; echo $FOO $BAR $REF
      """
    Then setup-unset-quoted-variable-names: the scanner reports exactly these unset names:
      """
      ["REF"]
      """

  Scenario: An invalid quoted operand does not clear a variable
    When setup-unset-quoted-variable-names: the scanner reads this command without environment entries:
      """
      BAD=1; REF=1; unset "1BAD"; unset "REF"; echo $BAD $REF
      """
    Then setup-unset-quoted-variable-names: the scanner reports exactly these unset names:
      """
      ["REF"]
      """
