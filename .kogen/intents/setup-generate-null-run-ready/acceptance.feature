Feature: Generate treats a null run_ready like an omitted one
  This feature runs the built kogen-setup program with its generate subcommand against a local menu server, selected with the --menu flag.
  The served starting point declares four commands; create makes the app directory and run writes a marker file named ran.marker in the generated app, so a skipped or failed run command is visible.

  Background:
    Given setup-generate-null-run-ready: kogen-setup is built

  Scenario Outline: An explicit null or an omitted run_ready runs the run command normally
    Given setup-generate-null-run-ready: a menu server serves a <form> recipe whose run_ready is:
      """
      <declaration>
      """
    When setup-generate-null-run-ready: generate runs with --menu for stack "demo" and app "myapp"
    Then setup-generate-null-run-ready: the result is one JSON object reporting exit 0 and the generated app path
    And setup-generate-null-run-ready: the run command ran in the generated app

    Examples:
      | form        | declaration |
      | named       | null        |
      | four-string | null        |
      | named       | omitted     |
      | four-string | omitted     |

  Scenario Outline: A malformed non-null run_ready still fails before anything is created
    Given setup-generate-null-run-ready: a menu server serves a <form> recipe whose run_ready is:
      """
      <declaration>
      """
    When setup-generate-null-run-ready: generate runs with --menu for stack "demo" and app "myapp"
    Then setup-generate-null-run-ready: the result is one JSON object with exit 1, a null path and the error "<error>"
    And setup-generate-null-run-ready: no target directory was created

    Examples:
      | form        | declaration                                | error                 |
      | named       | "ready"                                    | invalid run_ready     |
      | named       | 5                                          | invalid run_ready     |
      | named       | {}                                         | invalid run_ready     |
      | named       | {"url":"http://192.0.2.1:80/","body":"ok"} | invalid run_ready url |
      | four-string | "ready"                                    | invalid run_ready     |
      | four-string | 5                                          | invalid run_ready     |
      | four-string | {}                                         | invalid run_ready     |
      | four-string | {"url":"http://192.0.2.1:80/","body":"ok"} | invalid run_ready url |
