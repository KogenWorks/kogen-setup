Feature: Caller can read generator help and pass generator flags to the creating command
  This feature verifies that kogen-setup generate can run and print generator help
  commands listed in the menu without creating an app, passes extra flags after --
  to the command that creates the app rather than a preceding installer step, and
  adjusts Postgres Repo config only when the generated app contains it.

  Background:
    Given generate-caller-chosen-generator-flags: kogen-setup is built with stand-in generator commands on PATH
    And generate-caller-chosen-generator-flags: a local menu server serves "elixir-phoenix-liveview" with an installer step, creating command, and generator help commands, and "plain-stack" without help commands

  Scenario: The caller can read the generator's help before generating
    When generate-caller-chosen-generator-flags: the documented generator help invocation runs for stack "elixir-phoenix-liveview" and starting point 1
    Then generate-caller-chosen-generator-flags: the help output includes "mix phx.new help:", only "mix help phx.new" ran, no app directory was created, and exit is 0
    When generate-caller-chosen-generator-flags: the documented generator help invocation runs for stack "elixir-phoenix-liveview" and starting point 2
    Then generate-caller-chosen-generator-flags: the help output includes "fake-tool help:", only "fake-tool --help" ran, no app directory was created, and exit is 0
    When generate-caller-chosen-generator-flags: the documented generator help invocation runs for stack "plain-stack" and starting point 1
    Then generate-caller-chosen-generator-flags: the output states that no generator help commands are listed, no command ran, no app directory was created, and exit is 0

  Scenario: Extra flags reach the command that creates the app
    When generate-caller-chosen-generator-flags: generate runs for stack "elixir-phoenix-liveview" and app "my_app" with extra flags:
      | --database  |
      | sqlite3     |
      | --no-mailer |
    Then generate-caller-chosen-generator-flags: the extra flags appear on the creating command and not on the installer step

  Scenario: An app without Postgres settings generates
    When generate-caller-chosen-generator-flags: generate runs for stack "elixir-phoenix-liveview" and app "my_app" with extra flags:
      | --database |
      | sqlite3    |
    Then generate-caller-chosen-generator-flags: generation succeeds through checks and the first commit
    And generate-caller-chosen-generator-flags: config/dev.exs and config/test.exs are left as the generator wrote them

  Scenario: An app with Postgres settings is still adjusted
    When generate-caller-chosen-generator-flags: generate runs for stack "elixir-phoenix-liveview" and app "my_app" with no extra flags
    Then generate-caller-chosen-generator-flags: config/dev.exs and config/test.exs read PGHOST and PGPORT with defaults "localhost" and "5432"
    And generate-caller-chosen-generator-flags: generation succeeds through checks and the first commit

  Scenario: A call without extra flags is unchanged
    When generate-caller-chosen-generator-flags: generate runs for stack "elixir-phoenix-liveview" and app "my_app" with no extra flags
    Then generate-caller-chosen-generator-flags: the recorded commands up to and including "make check" are:
      """
      mix archive.install hex phx_new --force
      mix phx.new my_app --database postgres --install
      mix phx.gen.auth Accounts User users
      mix deps.get
      make check
      """
    And generate-caller-chosen-generator-flags: generation succeeds through checks and the first commit
