Feature: Generate finishes once the declared service answers
  This feature runs the built kogen-setup program with its generate subcommand against a local menu server selected with the --menu flag.
  Each recipe is four local shell commands. Commands that append a line to the recorded log show which commands ran, in order.
  The run command starts a disposable loopback server, a small program that writes its process id, listens on a chosen free port and ends on its own after a finite lifetime of 15 seconds as a control.
  A recipe that declares run_ready finishes when that server answers the declared body and the server and its shell are then gone.

  Background:
    Given generate-finish-after-service-readiness: kogen-setup is built

  Scenario Outline: A service that answers the declared body finishes generation and is stopped
    Given generate-finish-after-service-readiness: a free loopback port is chosen
    And generate-finish-after-service-readiness: the recipe declares run_ready:
      """
      {"url":"http://127.0.0.1:<port>/","body":"ok"}
      """
    And generate-finish-after-service-readiness: a menu server serves a <shape> recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>; <node> <server> <port> <pids> ok 0; true
      """
    When generate-finish-after-service-readiness: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then generate-finish-after-service-readiness: the result is one JSON object reporting exit 0 and the generated app path
    And generate-finish-after-service-readiness: the commands that ran are exactly:
      """
      create
      build
      test
      run
      """
    And generate-finish-after-service-readiness: the service process has ended
    And generate-finish-after-service-readiness: the service was stopped before its own lifetime ended
    And generate-finish-after-service-readiness: the loopback port is free

    Examples:
      | shape |
      | list  |
      | named |

  Scenario: A service that starts listening only after a long delay still finishes generation
    Given generate-finish-after-service-readiness: a free loopback port is chosen
    And generate-finish-after-service-readiness: the recipe declares run_ready:
      """
      {"url":"http://127.0.0.1:<port>/","body":"ok"}
      """
    And generate-finish-after-service-readiness: a menu server serves a list recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>; <node> <server> <port> <pids> ok 5000; true
      """
    When generate-finish-after-service-readiness: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then generate-finish-after-service-readiness: the result is one JSON object reporting exit 0 and the generated app path
    And generate-finish-after-service-readiness: the service process has ended
    And generate-finish-after-service-readiness: the service was stopped before its own lifetime ended
    And generate-finish-after-service-readiness: the loopback port is free

  Scenario: A recipe without run_ready runs its one-shot run command to completion
    Given generate-finish-after-service-readiness: a menu server serves a list recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>
      """
    When generate-finish-after-service-readiness: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then generate-finish-after-service-readiness: the result is one JSON object reporting exit 0 and the generated app path
    And generate-finish-after-service-readiness: the commands that ran are exactly:
      """
      create
      build
      test
      run
      """

  Scenario: A 200 response with a different body is not readiness
    Given generate-finish-after-service-readiness: a free loopback port is chosen
    And generate-finish-after-service-readiness: the recipe declares run_ready:
      """
      {"url":"http://127.0.0.1:<port>/","body":"ok"}
      """
    And generate-finish-after-service-readiness: a menu server serves a list recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>; <node> <server> <port> <pids> wrong 0; true
      """
    When generate-finish-after-service-readiness: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then generate-finish-after-service-readiness: the result is one JSON object with exit 1, a null path and an error naming "run"
    And generate-finish-after-service-readiness: the service process has ended
    And generate-finish-after-service-readiness: the loopback port is free

  Scenario: A redirect to a listener that would answer the declared body is not followed
    Given generate-finish-after-service-readiness: a free loopback port is chosen
    And generate-finish-after-service-readiness: a bystander listener answers ok on another port
    And generate-finish-after-service-readiness: the recipe declares run_ready:
      """
      {"url":"http://127.0.0.1:<port>/","body":"ok"}
      """
    And generate-finish-after-service-readiness: a menu server serves a list recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>; <node> <server> <port> <pids> redirect=http://127.0.0.1:<bystander-port>/ 0; true
      """
    When generate-finish-after-service-readiness: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then generate-finish-after-service-readiness: the bystander listener received no request
    And generate-finish-after-service-readiness: the result is one JSON object with exit 1, a null path and an error naming "run"
    And generate-finish-after-service-readiness: the loopback port is free

  Scenario: A run command that exits with status 0 before readiness is a failure
    Given generate-finish-after-service-readiness: a free loopback port is chosen
    And generate-finish-after-service-readiness: the recipe declares run_ready:
      """
      {"url":"http://127.0.0.1:<port>/","body":"ok"}
      """
    And generate-finish-after-service-readiness: a menu server serves a list recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>
      """
    When generate-finish-after-service-readiness: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then generate-finish-after-service-readiness: the result is one JSON object with exit 1, a null path and an error naming "run"
    And generate-finish-after-service-readiness: the loopback port is free

  Scenario: A run command that fails before readiness keeps its own error
    Given generate-finish-after-service-readiness: a free loopback port is chosen
    And generate-finish-after-service-readiness: the recipe declares run_ready:
      """
      {"url":"http://127.0.0.1:<port>/","body":"ok"}
      """
    And generate-finish-after-service-readiness: a menu server serves a named recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>; exit 3
      """
    When generate-finish-after-service-readiness: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then generate-finish-after-service-readiness: the result is one JSON object with exit 1, a null path and an error naming "exited 3"

  Scenario: A failing test command stops a run_ready recipe before run
    Given generate-finish-after-service-readiness: a free loopback port is chosen
    And generate-finish-after-service-readiness: the recipe declares run_ready:
      """
      {"url":"http://127.0.0.1:<port>/","body":"ok"}
      """
    And generate-finish-after-service-readiness: a menu server serves a list recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>; exit 4
      echo run >> <log>; <node> <server> <port> <pids> ok 0; true
      """
    When generate-finish-after-service-readiness: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then generate-finish-after-service-readiness: the result is one JSON object with exit 1, a null path and an error naming "exited 4"
    And generate-finish-after-service-readiness: the commands that ran are exactly:
      """
      create
      build
      test
      """

  Scenario: An endpoint that is already occupied is refused before run launches and the listener is left intact
    Given generate-finish-after-service-readiness: a free loopback port is chosen
    And generate-finish-after-service-readiness: an unrelated listener answers ok on that port
    And generate-finish-after-service-readiness: the recipe declares run_ready:
      """
      {"url":"http://127.0.0.1:<port>/","body":"ok"}
      """
    And generate-finish-after-service-readiness: a menu server serves a list recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>; <node> <server> <port> <pids> ok 0; true
      """
    When generate-finish-after-service-readiness: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then generate-finish-after-service-readiness: the run command did not run
    And generate-finish-after-service-readiness: the result is one JSON object with exit 1, a null path and an error naming "127.0.0.1:<port>"
    And generate-finish-after-service-readiness: the unrelated listener still answers ok

  Scenario Outline: A malformed run_ready declaration is rejected before the target is created or a command runs
    Given generate-finish-after-service-readiness: the recipe declares run_ready:
      """
      <declaration>
      """
    And generate-finish-after-service-readiness: a menu server serves a list recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>
      """
    When generate-finish-after-service-readiness: generate runs with --menu for stack "sample-stack" and app "my_app"
    Then generate-finish-after-service-readiness: the result is one JSON object with exit 1, a null path and an error naming "run_ready"
    And generate-finish-after-service-readiness: no command ran
    And generate-finish-after-service-readiness: the target directory does not exist

    Examples:
      | declaration                                                |
      | {"url":"http://127.0.0.1/","body":"ok"}                    |
      | {"url":"http://127.0.0.1:0/","body":"ok"}                  |
      | {"url":"http://127.0.0.1:65536/","body":"ok"}              |
      | {"url":"http://127.0.0.1:abc/","body":"ok"}                |
      | {"url":"https://127.0.0.1:8443/","body":"ok"}              |
      | {"url":"http://localhost:8080/","body":"ok"}               |
      | {"url":"http://192.0.2.1:8080/","body":"ok"}               |
      | {"url":"http://127.0.0.1:8080/"}                           |
      | {"url":"http://127.0.0.1:8080/","body":7}                  |
      | {"body":"ok"}                                              |
      | {"url":8080,"body":"ok"}                                   |
      | "http://127.0.0.1:8080/"                                   |
      | null                                                       |

  Scenario Outline: An interruption while the run command is starting keeps its signal exit code and stops the service
    Given generate-finish-after-service-readiness: a free loopback port is chosen
    And generate-finish-after-service-readiness: the recipe declares run_ready:
      """
      {"url":"http://127.0.0.1:<port>/","body":"ok"}
      """
    And generate-finish-after-service-readiness: a menu server serves a list recipe with commands:
      """
      mkdir {{app}} && echo create >> <log>
      echo build >> <log>
      echo test >> <log>
      echo run >> <log>; <node> <server> <port> <pids> never 0 <fifo>; true
      """
    When generate-finish-after-service-readiness: generate runs with --menu for stack "sample-stack" and app "my_app" and <signal> is sent once the service process has started
    Then generate-finish-after-service-readiness: the process status and the single JSON result report exit <code> with no output path
    And generate-finish-after-service-readiness: the service process has ended
    And generate-finish-after-service-readiness: the service was stopped before its own lifetime ended

    Examples:
      | signal  | code |
      | SIGINT  | 130  |
      | SIGTERM | 143  |

  Scenario: The Setup README documents the run_ready contract
    Then generate-finish-after-service-readiness: the Setup README documents the run_ready contract

  Scenario: The step file sets no deadline on a registration or a child process
    Then generate-finish-after-service-readiness: every step and hook registration in this step file sets its own timeout of -1
