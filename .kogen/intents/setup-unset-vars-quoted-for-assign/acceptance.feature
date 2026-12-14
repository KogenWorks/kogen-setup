Feature: Refuse unset variables after double-quoted shell text

  Scenario: Double-quoted for text does not set a variable
    When setup-unset-vars-quoted-for-assign: setup validates this check with a known empty environment
      """
      echo "waiting for SECRET" && echo $SECRET
      """
    Then setup-unset-vars-quoted-for-assign: the result is exactly
      """
      ["check t (echo \"waiting for SECRET\" && echo $SECRET) references variable SECRET, which is not set in the init environment; use a literal value or a project path instead"]
      """

  Scenario: Double-quoted assignment text does not set a variable
    When setup-unset-vars-quoted-for-assign: setup scans this command without environment entries
      """
      echo "prefix TOKEN=1" && echo $TOKEN
      """
    Then setup-unset-vars-quoted-for-assign: the result is exactly
      """
      ["TOKEN"]
      """

  Scenario: An unquoted assignment sets its variable
    When setup-unset-vars-quoted-for-assign: setup scans this command without environment entries
      """
      TOKEN=1; echo $TOKEN
      """
    Then setup-unset-vars-quoted-for-assign: the result is exactly
      """
      []
      """

  Scenario: An unquoted for loop sets its variable
    When setup-unset-vars-quoted-for-assign: setup scans this command without environment entries
      """
      for f in a b; do echo $f; done
      """
    Then setup-unset-vars-quoted-for-assign: the result is exactly
      """
      []
      """
