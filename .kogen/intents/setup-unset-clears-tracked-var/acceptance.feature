Feature: Track variables cleared by unset

  Scenario: A plain unset clears an assignment
    When setup-unset-clears-tracked-var: setup scans this command without environment entries
      """
      FOO=1; unset FOO; echo $FOO
      """
    Then setup-unset-clears-tracked-var: the unset variable array is:
      """
      ["FOO"]
      """

  Scenario: Variable mode clears an assignment
    When setup-unset-clears-tracked-var: setup scans this command without environment entries
      """
      FOO=1; unset -v FOO; echo $FOO
      """
    Then setup-unset-clears-tracked-var: the unset variable array is:
      """
      ["FOO"]
      """

  Scenario: One unset clears multiple assignments
    When setup-unset-clears-tracked-var: setup scans this command without environment entries
      """
      FOO=1; BAR=2; unset FOO BAR; echo $BAR $FOO
      """
    Then setup-unset-clears-tracked-var: the unset variable array is:
      """
      ["BAR","FOO"]
      """

  Scenario: Function mode preserves the variable
    When setup-unset-clears-tracked-var: setup scans this command without environment entries
      """
      FOO=1; unset -f FOO; echo $FOO
      """
    Then setup-unset-clears-tracked-var: the unset variable array is:
      """
      []
      """

  Scenario: An argument named unset preserves the variable
    When setup-unset-clears-tracked-var: setup scans this command without environment entries
      """
      FOO=1; echo unset FOO; echo $FOO
      """
    Then setup-unset-clears-tracked-var: the unset variable array is:
      """
      []
      """

  Scenario: A quoted unset word preserves the variable
    When setup-unset-clears-tracked-var: setup scans this command without environment entries
      """
      FOO=1; "unset" FOO; echo $FOO
      """
    Then setup-unset-clears-tracked-var: the unset variable array is:
      """
      []
      """
