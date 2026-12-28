Feature: Application generation via kogen-setup generate

  Scenario: Named recipe runs create, build, test, and run in order and returns generated path JSON
    Given a menu server with a named recipe for stack "sample-stack"
    When kogen-setup generate runs for stack "sample-stack" app "my_app"
    Then the CLI exits with code 0
    And the generate JSON reports exit 0 and the generated app path
    And the recorded recipe order is "create,build,test,run"

  Scenario: Unnamed command list honors cd, starting-point selection, and shell-quoted extra flags
    Given a menu server with two starting points for stack "demo-stack"
    When kogen-setup generate runs for stack "demo-stack" app "my_app" with starting point 2 and extra flags "--name=a b,--quote='x'"
    Then the CLI exits with code 0
    And the generate JSON reports exit 0 and the generated app path
    And the generated app records starting point 2 and exact extra flags "--name=a b" and "--quote='x'"

  Scenario: Invalid stack, unsafe app name, non-empty target, and out-of-range starting point exit 2 before side effects
    Given a menu server with two starting points for stack "demo-stack"
    When kogen-setup generate runs with stack "../bad" and app "my_app"
    Then the CLI exits with code 2
    And the generate JSON reports exit 2 and null path
    And the menu server received 0 requests
    When kogen-setup generate runs with stack "demo-stack" and app "bad;name"
    Then the CLI exits with code 2
    And the generate JSON reports exit 2 and null path
    And the menu server received 0 requests
    When kogen-setup generate runs into a non-empty target for stack "demo-stack" and app "my_app"
    Then the CLI exits with code 2
    And the generate JSON reports exit 2 and null path
    And the menu server received 0 requests
    When kogen-setup generate runs for stack "demo-stack" app "my_app" with starting point 5 and extra flags ""
    Then the CLI exits with code 2
    And the generate JSON reports exit 2 and null path
    And the target directory was not created

  Scenario: Missing commands, unsupported placeholders, and invalid run_ready exit 1 before creating target
    Given a menu server serving broken recipes
    When kogen-setup generate runs for stack "missing-cmds" app "my_app"
    Then the CLI exits with code 1
    And the generate JSON reports exit 1 and error containing "missing commands"
    And the target directory was not created
    When kogen-setup generate runs for stack "bad-placeholder" app "my_app"
    Then the CLI exits with code 1
    And the generate JSON reports exit 1 and error containing "unsupported placeholder"
    And the target directory was not created
    When kogen-setup generate runs for stack "bad-ready" app "my_app"
    Then the CLI exits with code 1
    And the generate JSON reports exit 1 and error containing "run_ready"
    And the target directory was not created

  Scenario: run_ready waits for exact loopback HTTP 200 body, stops the service, refuses occupied ports, and fails on early exit
    Given a menu server for run_ready checks
    When kogen-setup generate runs a ready service for app "ready_app"
    Then the CLI exits with code 0
    And the generate JSON reports exit 0 and the generated app path
    And the ready service port is closed after generation
    When kogen-setup generate runs against an already occupied port for app "busy_app"
    Then the CLI exits with code 1
    And the generate JSON reports exit 1 and error containing "already accepts connections"
    And the bystander server is still serving
    When kogen-setup generate runs a service that exits early for app "early_app"
    Then the CLI exits with code 1
    And the generate JSON reports exit 1 and error containing "exited before readiness"
    When kogen-setup generate runs a service serving a wrong 200 body for app "wrong_body_app"
    Then the CLI exits with code 1
    And the generate JSON reports exit 1 and error containing "exited before readiness"

  Scenario: Generator help runs listed help commands without creating an app directory
    Given a menu server with generator help for stack "help-stack" and no help for stack "plain-stack"
    When kogen-setup generate runs --generator-help for stack "help-stack"
    Then the CLI exits with code 0
    And CLI stderr contains "HELP_BANNER_OK"
    When kogen-setup generate runs --generator-help for stack "plain-stack"
    Then the CLI exits with code 0
    And CLI stderr contains "no generator help commands listed"

  Scenario: Phoenix list-form generation adds Makefile, rewrites PGHOST and PGPORT, runs make check, and commits once
    Given a menu server with a Phoenix list-form recipe
    When kogen-setup generate runs for stack "elixir-phoenix-liveview" app "phx_app"
    Then the CLI exits with code 0
    And the generate JSON reports exit 0 and the generated app path
    And the generated Phoenix app has Makefile, PGHOST and PGPORT rewrites, ran format, compile, and test, and has 1 Git commit

  Scenario: Dotted app names, unnamed run_ready, module derivation, gitignore, checks, and initial commit work together
    Given a menu server with an unnamed go-service recipe with run_ready
    When kogen-setup generate runs for stack "go-service" app "supercoding.org"
    Then the CLI exits with code 0
    And the generate JSON reports exit 0 and the generated app path
    And the generated go-service app has module "supercoding.org", gitignore, passing checks, no stray binary, closed port, and 1 Git commit
