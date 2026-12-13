Feature: Generate requires the app directory the create command promises
  This feature runs the built kogen-setup program with its generate subcommand against a local menu server selected with the --menu flag.
  Each recipe is four local shell commands. Commands that append a line to the recorded log show which commands ran, in order.
  A list recipe runs all four commands in the target directory, and a named recipe runs build, test and run in the app directory.

  Background:
    Given setup-generator-require-created-directory: kogen-setup is built

  Scenario: Four commands that succeed without creating anything are rejected
    Given setup-generator-require-created-directory: a menu server serves a list recipe with commands:
      """
      true
      true
      true
      true
      """
    When setup-generator-require-created-directory: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then setup-generator-require-created-directory: the result is one JSON object with exit 1, a null path and an error naming the app directory
    And setup-generator-require-created-directory: the app directory does not exist

  Scenario: A list recipe whose create command makes no directory stops before build
    Given setup-generator-require-created-directory: a menu server serves a list recipe with commands:
      """
      echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>
      """
    When setup-generator-require-created-directory: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then setup-generator-require-created-directory: the commands that ran are exactly:
      """
      create
      """
    And setup-generator-require-created-directory: the result is one JSON object with exit 1, a null path and an error naming the app directory

  Scenario: A named recipe whose create command makes no directory stops before build
    Given setup-generator-require-created-directory: a menu server serves a named recipe with commands:
      """
      echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>
      """
    When setup-generator-require-created-directory: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then setup-generator-require-created-directory: the commands that ran are exactly:
      """
      create
      """
    And setup-generator-require-created-directory: the result is one JSON object with exit 1, a null path and an error naming the app directory

  Scenario: A list recipe whose create command makes an ordinary file is rejected
    Given setup-generator-require-created-directory: a menu server serves a list recipe with commands:
      """
      touch {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>
      """
    When setup-generator-require-created-directory: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then setup-generator-require-created-directory: the commands that ran are exactly:
      """
      create
      """
    And setup-generator-require-created-directory: the result is one JSON object with exit 1, a null path and an error naming the app directory

  Scenario: A named recipe whose create command makes an ordinary file is rejected
    Given setup-generator-require-created-directory: a menu server serves a named recipe with commands:
      """
      touch {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>
      """
    When setup-generator-require-created-directory: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then setup-generator-require-created-directory: the commands that ran are exactly:
      """
      create
      """
    And setup-generator-require-created-directory: the result is one JSON object with exit 1, a null path and an error naming the app directory

  Scenario: A list recipe whose last command removes the app directory is rejected
    Given setup-generator-require-created-directory: a menu server serves a list recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log> && rm -rf <target>/{{app}}
      """
    When setup-generator-require-created-directory: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then setup-generator-require-created-directory: the commands that ran are exactly:
      """
      create
      build
      test
      run
      """
    And setup-generator-require-created-directory: the result is one JSON object with exit 1, a null path and an error naming the app directory
    And setup-generator-require-created-directory: the app directory does not exist

  Scenario: A named recipe whose last command removes the app directory is rejected
    Given setup-generator-require-created-directory: a menu server serves a named recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log> && rm -rf <target>/{{app}}
      """
    When setup-generator-require-created-directory: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then setup-generator-require-created-directory: the commands that ran are exactly:
      """
      create
      build
      test
      run
      """
    And setup-generator-require-created-directory: the result is one JSON object with exit 1, a null path and an error naming the app directory
    And setup-generator-require-created-directory: the app directory does not exist

  Scenario: A list recipe that creates the app directory succeeds
    Given setup-generator-require-created-directory: a menu server serves a list recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>
      """
    When setup-generator-require-created-directory: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then setup-generator-require-created-directory: the result is one JSON object reporting exit 0 and the generated app path
    And setup-generator-require-created-directory: the commands that ran are exactly:
      """
      create
      build
      test
      run
      """
    And setup-generator-require-created-directory: the app directory exists

  Scenario: A named recipe that creates the app directory succeeds
    Given setup-generator-require-created-directory: a menu server serves a named recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>
      """
    When setup-generator-require-created-directory: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then setup-generator-require-created-directory: the result is one JSON object reporting exit 0 and the generated app path
    And setup-generator-require-created-directory: the commands that ran are exactly:
      """
      create
      build
      test
      run
      """
    And setup-generator-require-created-directory: the app directory exists

  Scenario: A failing create command keeps its own error in a list recipe
    Given setup-generator-require-created-directory: a menu server serves a list recipe with commands:
      """
      exit 7
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>
      """
    When setup-generator-require-created-directory: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then setup-generator-require-created-directory: the result is one JSON object with exit 1, a null path and an error naming "exit 7"
    And setup-generator-require-created-directory: no command ran

  Scenario: A failing create command keeps its own error in a named recipe
    Given setup-generator-require-created-directory: a menu server serves a named recipe with commands:
      """
      exit 7
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>
      """
    When setup-generator-require-created-directory: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then setup-generator-require-created-directory: the result is one JSON object with exit 1, a null path and an error naming "exit 7"
    And setup-generator-require-created-directory: the result is one JSON object with exit 1, a null path and an error naming "create"

  Scenario: The acceptance driver has no hard deadline
    Then setup-generator-require-created-directory: this driver sets no deadline on a scenario or a child process
