Feature: Distinguish a for argument from a loop keyword

  Scenario: A for argument to echo does not set SECRET
    When setup-unset-for-arg-position: setup scans this command with no environment entries
      """
      echo for SECRET; curl $SECRET
      """
    Then setup-unset-for-arg-position: the unset variable array is:
      """
      ["SECRET"]
      """

  Scenario: A for argument to printf does not set TOKEN
    When setup-unset-for-arg-position: setup scans this command with no environment entries
      """
      printf %s for TOKEN && echo $TOKEN
      """
    Then setup-unset-for-arg-position: the unset variable array is:
      """
      ["TOKEN"]
      """

  Scenario: A loop starts the input
    When setup-unset-for-arg-position: setup scans this command with no environment entries
      """
      for x in a b; do echo $x; done
      """
    Then setup-unset-for-arg-position: the unset variable array is:
      """
      []
      """

  Scenario: A loop starts after a semicolon
    When setup-unset-for-arg-position: setup scans this command with no environment entries
      """
      true; for x in a b; do echo $x; done
      """
    Then setup-unset-for-arg-position: the unset variable array is:
      """
      []
      """
