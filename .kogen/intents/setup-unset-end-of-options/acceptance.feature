Feature: Recognize end-of-options in unset commands

  Scenario: Plain unset clears the named variable after the marker
    When setup-unset-end-of-options: the scanner reads this command without environment entries:
      """
      FOO=1; unset -- FOO; echo $FOO
      """
    Then setup-unset-end-of-options: the scanner reports exactly these unset names:
      """
      ["FOO"]
      """

  Scenario: Variable mode clears the named variable after the marker
    When setup-unset-end-of-options: the scanner reads this command without environment entries:
      """
      BAR=1; unset -v -- BAR; echo $BAR
      """
    Then setup-unset-end-of-options: the scanner reports exactly these unset names:
      """
      ["BAR"]
      """

  Scenario: Variable mode clears multiple named variables after the marker
    When setup-unset-end-of-options: the scanner reads this command without environment entries:
      """
      FOO=1; BAR=2; unset -v -- FOO BAR; echo $BAR $FOO
      """
    Then setup-unset-end-of-options: the scanner reports exactly these unset names:
      """
      ["BAR","FOO"]
      """

  Scenario: Function mode preserves the variable after the marker
    When setup-unset-end-of-options: the scanner reads this command without environment entries:
      """
      FOO=1; unset -f -- FOO; echo $FOO
      """
    Then setup-unset-end-of-options: the scanner reports exactly these unset names:
      """
      []
      """
