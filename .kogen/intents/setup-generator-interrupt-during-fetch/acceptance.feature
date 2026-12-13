Feature: Generate keeps the interruption status while it fetches its recipe
  This feature runs the built kogen-setup generate subcommand against local HTTP servers.
  Each server records request events, and each scenario sends its signal only after the event it names, so no scenario sleeps or guesses a moment.
  Every step, hook and child process of this feature runs without a time limit.

  Background:
    Given setup-generator-interrupt-during-fetch: kogen-setup is built

  Scenario: SIGINT while the server withholds the response headers
    Given setup-generator-interrupt-during-fetch: a menu server accepts the request and withholds the response headers
    When setup-generator-interrupt-during-fetch: generate runs and SIGINT is sent once the server has accepted the request
    Then setup-generator-interrupt-during-fetch: the process status and the single JSON result report exit 130 with no output path
    And setup-generator-interrupt-during-fetch: no target directory was created

  Scenario: SIGTERM while the server withholds the response headers
    Given setup-generator-interrupt-during-fetch: a menu server accepts the request and withholds the response headers
    When setup-generator-interrupt-during-fetch: generate runs and SIGTERM is sent once the server has accepted the request
    Then setup-generator-interrupt-during-fetch: the process status and the single JSON result report exit 143 with no output path
    And setup-generator-interrupt-during-fetch: no target directory was created

  Scenario: SIGINT while the response body is being read
    Given setup-generator-interrupt-during-fetch: a menu server sends the response headers and the first part of the body and then withholds the rest
    When setup-generator-interrupt-during-fetch: generate runs and SIGINT is sent once the server has sent the first part of the body
    Then setup-generator-interrupt-during-fetch: the process status and the single JSON result report exit 130 with no output path
    And setup-generator-interrupt-during-fetch: no target directory was created

  Scenario: SIGTERM while the response body is being read
    Given setup-generator-interrupt-during-fetch: a menu server sends the response headers and the first part of the body and then withholds the rest
    When setup-generator-interrupt-during-fetch: generate runs and SIGTERM is sent once the server has sent the first part of the body
    Then setup-generator-interrupt-during-fetch: the process status and the single JSON result report exit 143 with no output path
    And setup-generator-interrupt-during-fetch: no target directory was created

  Scenario: SIGINT while the create command runs
    Given setup-generator-interrupt-during-fetch: a menu server serves a create command that signals when it starts and then keeps running
    When setup-generator-interrupt-during-fetch: generate runs and SIGINT is sent once the create command has started
    Then setup-generator-interrupt-during-fetch: the process status and the single JSON result report exit 130 with no output path

  Scenario: SIGTERM while the create command runs
    Given setup-generator-interrupt-during-fetch: a menu server serves a create command that signals when it starts and then keeps running
    When setup-generator-interrupt-during-fetch: generate runs and SIGTERM is sent once the create command has started
    Then setup-generator-interrupt-during-fetch: the process status and the single JSON result report exit 143 with no output path

  Scenario: An HTTP error status still returns 1
    Given setup-generator-interrupt-during-fetch: a menu server answers with status 500 and the body "failure"
    When setup-generator-interrupt-during-fetch: generate runs
    Then setup-generator-interrupt-during-fetch: the process status and the single JSON result report exit 1 with an error naming "500"
    And setup-generator-interrupt-during-fetch: no target directory was created

  Scenario: A body that is not JSON still returns 1
    Given setup-generator-interrupt-during-fetch: a menu server answers with status 200 and the body "this is not JSON"
    When setup-generator-interrupt-during-fetch: generate runs
    Then setup-generator-interrupt-during-fetch: the process status and the single JSON result report exit 1 with an error naming "decode"
    And setup-generator-interrupt-during-fetch: no target directory was created

  Scenario: A body cut short by the server still returns 1
    Given setup-generator-interrupt-during-fetch: a menu server sends part of the body and closes the connection
    When setup-generator-interrupt-during-fetch: generate runs
    Then setup-generator-interrupt-during-fetch: the process status and the single JSON result report exit 1 with an error naming "decode"
    And setup-generator-interrupt-during-fetch: no target directory was created

  Scenario: The offline regression checks still pass
    When setup-generator-interrupt-during-fetch: the existing generate, cmd and contract Go tests run
    Then setup-generator-interrupt-during-fetch: the Go tests pass

  Scenario: Every registration of this feature's step file disables the runner deadline
    Then setup-generator-interrupt-during-fetch: every step and hook registration in this step file sets its own timeout of -1
