Feature: Treat backslash literally in single-quoted keys

  Scenario: Spaces after a single-quoted string ending in a backslash collapse
    When setup-init-command-key-single-quote-backslash-v2: setup normalizes the command key for:
      """
      grep 'foo\'  bar
      """
    Then setup-init-command-key-single-quote-backslash-v2: the command key is:
      """
      grep 'foo\' bar
      """

  Scenario: Commands differing only in spaces after a single-quoted trailing backslash deduplicate
    When setup-init-command-key-single-quote-backslash-v2: setup merges detected setup command:
      """
      grep 'foo\'  bar
      """
    And setup-init-command-key-single-quote-backslash-v2: with proposed setup command:
      """
      grep 'foo\' bar
      """
    Then setup-init-command-key-single-quote-backslash-v2: the merged setup commands are:
      """
      ["grep 'foo\\'  bar"]
      """

  Scenario: A second single-quoted string after a trailing backslash preserves internal spaces
    When setup-init-command-key-single-quote-backslash-v2: setup normalizes the command key for:
      """
      echo 'a\' 'b  c'
      """
    Then setup-init-command-key-single-quote-backslash-v2: the command key is:
      """
      echo 'a\' 'b  c'
      """

  Scenario: Double-quoted backslash escaping stays intact
    When setup-init-command-key-single-quote-backslash-v2: setup normalizes the command key for:
      """
      echo "a\"  b"
      """
    Then setup-init-command-key-single-quote-backslash-v2: the command key is:
      """
      echo "a\"  b"
      """
