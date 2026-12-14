Feature: Generate fetches the menu file whether or not the menu prefix ends with a slash
  This feature runs the built kogen-setup program with its generate subcommand against a local menu server selected with the -menu flag.
  The menu server answers only the path /generators/go-cli.json with a recipe of four commands and records every request path it receives.

  Background:
    Given setup-generate-menu-url-trailing-slash: kogen-setup is built

  Scenario Outline: The menu file is requested at the prefix, one slash and the stack name
    When setup-generate-menu-url-trailing-slash: generate runs with the menu prefix "<prefix>" for stack "go-cli" and app "demo"
    Then setup-generate-menu-url-trailing-slash: the result is one JSON object reporting exit 0 and the generated app path
    And setup-generate-menu-url-trailing-slash: the menu server received exactly one request, for the path "/generators/go-cli.json"

    Examples:
      | prefix       |
      | /generators  |
      | /generators/ |
