Feature: Recognize shell assignments by command position

  Scenario: An echo argument does not set FOO
    When setup-unset-vars-arg-assignments: setup scans this command with no environment entries
      """
      echo FOO=1; echo $FOO
      """
    Then setup-unset-vars-arg-assignments: the unset variable array is:
      """
      ["FOO"]
      """

  Scenario: A make argument does not set TARGET
    When setup-unset-vars-arg-assignments: setup scans this command with no environment entries
      """
      make TARGET=all && echo $TARGET
      """
    Then setup-unset-vars-arg-assignments: the unset variable array is:
      """
      ["TARGET"]
      """

  Scenario: A command can have a prefix assignment
    When setup-unset-vars-arg-assignments: setup scans this command with no environment entries
      """
      FOO=1 sh -c true
      """
    Then setup-unset-vars-arg-assignments: the unset variable array is:
      """
      []
      """

  Scenario: A standalone assignment sets FOO
    When setup-unset-vars-arg-assignments: setup scans this command with no environment entries
      """
      FOO=1; echo $FOO
      """
    Then setup-unset-vars-arg-assignments: the unset variable array is:
      """
      []
      """

  Scenario: A later prefix assignment can read FOO
    When setup-unset-vars-arg-assignments: setup scans this command with no environment entries
      """
      FOO=1 BAR=$FOO sh -c true
      """
    Then setup-unset-vars-arg-assignments: the unset variable array is:
      """
      []
      """

  Scenario: Export assignments set FOO
    When setup-unset-vars-arg-assignments: setup scans this command with no environment entries
      """
      export FOO=1; echo $FOO
      """
    Then setup-unset-vars-arg-assignments: the unset variable array is:
      """
      []
      """

  Scenario: Readonly assignments set FOO
    When setup-unset-vars-arg-assignments: setup scans this command with no environment entries
      """
      readonly FOO=1; echo $FOO
      """
    Then setup-unset-vars-arg-assignments: the unset variable array is:
      """
      []
      """

  Scenario: Local assignments set FOO
    When setup-unset-vars-arg-assignments: setup scans this command with no environment entries
      """
      local FOO=1; echo $FOO
      """
    Then setup-unset-vars-arg-assignments: the unset variable array is:
      """
      []
      """

  Scenario: Typeset assignments set FOO
    When setup-unset-vars-arg-assignments: setup scans this command with no environment entries
      """
      typeset FOO=1; echo $FOO
      """
    Then setup-unset-vars-arg-assignments: the unset variable array is:
      """
      []
      """

  Scenario: Declare assignments set FOO
    When setup-unset-vars-arg-assignments: setup scans this command with no environment entries
      """
      declare FOO=1; echo $FOO
      """
    Then setup-unset-vars-arg-assignments: the unset variable array is:
      """
      []
      """

  Scenario: A builtin name in an argument does not declare FOO
    When setup-unset-vars-arg-assignments: setup scans this command with no environment entries
      """
      echo export FOO=1; echo $FOO
      """
    Then setup-unset-vars-arg-assignments: the unset variable array is:
      """
      ["FOO"]
      """

  Scenario: A declaration does not turn later command arguments into assignments
    When setup-unset-vars-arg-assignments: setup scans this command with no environment entries
      """
      export FOO=1; make TARGET=all && echo $FOO $TARGET
      """
    Then setup-unset-vars-arg-assignments: the unset variable array is:
      """
      ["TARGET"]
      """
