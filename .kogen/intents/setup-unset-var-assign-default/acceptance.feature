Feature: Remember variables set by assigning defaults

  Scenario: Colon-equals sets the name for a later bare reference
    When setup-unset-var-assign-default: setup scans "echo ${FOO:=bar} && echo $FOO" with no environment entries
    Then setup-unset-var-assign-default: the unset variable array is
      """
      []
      """

  Scenario: Equals sets the name for a later bare reference
    When setup-unset-var-assign-default: setup scans "echo ${FOO=bar} && echo $FOO" with no environment entries
    Then setup-unset-var-assign-default: the unset variable array is
      """
      []
      """

  Scenario: An assignment is visible to an adjacent braced reference
    When setup-unset-var-assign-default: setup scans "echo ${FOO:=bar}${FOO}" with no environment entries
    Then setup-unset-var-assign-default: the unset variable array is
      """
      []
      """

  Scenario: Scan a reference inside the default value
    When setup-unset-var-assign-default: setup scans "echo ${FOO:=$BAR} && echo $FOO" with no environment entries
    Then setup-unset-var-assign-default: the unset variable array is
      """
      ["BAR"]
      """

  Scenario: The target is still unset inside its own default value
    When setup-unset-var-assign-default: setup scans "echo ${FOO:=$FOO} && echo $FOO" with no environment entries
    Then setup-unset-var-assign-default: the unset variable array is
      """
      ["FOO"]
      """

  Scenario: Closing an inner expansion does not finish the outer assignment
    When setup-unset-var-assign-default: setup scans "echo ${FOO:=${BAR:-bar}$FOO} && echo $FOO" with no environment entries
    Then setup-unset-var-assign-default: the unset variable array is
      """
      ["FOO"]
      """

  Scenario: Colon-minus does not set the name
    When setup-unset-var-assign-default: setup scans "echo ${FOO:-bar} && echo $FOO" with no environment entries
    Then setup-unset-var-assign-default: the unset variable array is
      """
      ["FOO"]
      """

  Scenario: Minus does not set the name
    When setup-unset-var-assign-default: setup scans "echo ${FOO-bar} && echo $FOO" with no environment entries
    Then setup-unset-var-assign-default: the unset variable array is
      """
      ["FOO"]
      """

  Scenario: Colon-plus does not set the name
    When setup-unset-var-assign-default: setup scans "echo ${FOO:+bar} && echo $FOO" with no environment entries
    Then setup-unset-var-assign-default: the unset variable array is
      """
      ["FOO"]
      """

  Scenario: Plus does not set the name
    When setup-unset-var-assign-default: setup scans "echo ${FOO+bar} && echo $FOO" with no environment entries
    Then setup-unset-var-assign-default: the unset variable array is
      """
      ["FOO"]
      """
