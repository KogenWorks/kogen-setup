Feature: Setup generate allows caller starting point selection and extra generator flags
  This feature verifies that kogen-setup generate selects a 1-based starting point
  with --starting-point and appends shell-quoted extra generator flags after -- to
  the selected starting point's create command without altering default behavior.

  Background:
    Given setup-generate-caller-choice: kogen-setup is built with fake generator tools on PATH

  Scenario: Selecting a starting point and passing extra generator flags
    Given setup-generate-caller-choice: a menu server serves "demo" with two starting points writing distinct markers
    When setup-generate-caller-choice: generate runs with --starting-point 2 for stack "demo" and app "my_app" and extra flags "--alpha" and "--beta"
    Then setup-generate-caller-choice: starting point 2's marker exists and starting point 1's marker is absent
    And setup-generate-caller-choice: the result is one JSON object reporting exit 0 and the generated app path
    And setup-generate-caller-choice: the create command received the literal arguments:
      | my_app     |
      | --base-two |
      | --alpha    |
      | --beta     |

  Scenario: Quoting of extra flags
    Given setup-generate-caller-choice: a menu server serves "demo" with two starting points writing distinct markers
    When setup-generate-caller-choice: generate runs for stack "demo" and app "my_app" with extra flags:
      | --name=a b |
      | --x='y'    |
    Then setup-generate-caller-choice: the create command received the literal arguments:
      | my_app     |
      | --base-one |
      | --name=a b |
      | --x='y'    |
    And setup-generate-caller-choice: the result is one JSON object reporting exit 0 and the generated app path

  Scenario: Default behavior without new options is unchanged
    Given setup-generate-caller-choice: a menu server serves "demo" with two starting points writing distinct markers
    When setup-generate-caller-choice: generate runs with default options for stack "demo" and app "my_app"
    Then setup-generate-caller-choice: the result is one JSON object reporting exit 0 and the generated app path
    And setup-generate-caller-choice: starting point 1's marker exists and starting point 2's marker is absent
    And setup-generate-caller-choice: the create command received the literal arguments:
      | my_app     |
      | --base-one |

  Scenario: Invalid starting point exits 2 without creating target or running commands
    Given setup-generate-caller-choice: a menu server serves "demo" with two starting points writing distinct markers
    When setup-generate-caller-choice: generate runs with invalid --starting-point values "0", "3" and "abc" for stack "demo" and app "my_app"
    Then setup-generate-caller-choice: every invalid starting-point run exited 2 with a JSON error, created no target and ran no command

  Scenario: Selected starting point without commands stops with missing commands
    Given setup-generate-caller-choice: a menu server serves "demo" with a second starting point lacking commands
    When setup-generate-caller-choice: generate runs with --starting-point 2 for stack "demo" and app "my_app"
    Then setup-generate-caller-choice: the result is one JSON object with exit 1 and an error naming "missing commands"
    And setup-generate-caller-choice: no target directory was created and no command ran

  Scenario: Create command failing due to an extra flag exits 1 with no commit
    Given setup-generate-caller-choice: a menu server serves "elixir-phoenix-liveview" with a Phoenix list starting point
    When setup-generate-caller-choice: generate runs for stack "elixir-phoenix-liveview" and app "my_app" with extra flags:
      | --bad-flag |
    Then setup-generate-caller-choice: the result is one JSON object with exit 1 and an error naming "mix phx.new"
    And setup-generate-caller-choice: the generated app has no Git commit

  Scenario: Phoenix list form
    Given setup-generate-caller-choice: a menu server serves "elixir-phoenix-liveview" with a Phoenix list starting point
    When setup-generate-caller-choice: generate runs for stack "elixir-phoenix-liveview" and app "my_app" with extra flags:
      | --no-html   |
      | --no-assets |
    Then setup-generate-caller-choice: the recorded Phoenix commands up to and including "make check" are:
      """
      mix phx.new my_app --database postgres --install --no-html --no-assets
      mix deps.get
      make check
      """
    And setup-generate-caller-choice: the result is one JSON object reporting exit 0 and the generated app path
    And setup-generate-caller-choice: config/dev.exs and config/test.exs read PGHOST and PGPORT with defaults "localhost" and "5432"
    And setup-generate-caller-choice: the generated app has exactly one Git commit

  Scenario: Usage text and README reflect starting point and generator flags
    When setup-generate-caller-choice: generate runs with no arguments
    Then setup-generate-caller-choice: README.md documents --starting-point and -- and no longer says generate reads only the first starting point
    And setup-generate-caller-choice: the usage error exits 2 and mentions --starting-point and --
