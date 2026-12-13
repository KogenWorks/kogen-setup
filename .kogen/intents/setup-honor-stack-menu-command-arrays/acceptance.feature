Feature: Generate runs the four command strings that stack.menu publishes
  This feature runs the built kogen-setup program with its generate subcommand against a local menu server, selected with the --menu flag, with fake cargo, git and make placed first on the PATH so that no real toolchain runs.
  The served rust-cli file is a local copy of the published one: the first entry of starting_points declares four command strings, the second entry declares none.
  Each fake tool appends a line naming itself, its arguments and the directory it ran in; the fake cargo creates the files cargo new creates and refuses to build, test or run outside a directory holding Cargo.toml.

  Background:
    Given setup-honor-stack-menu-command-arrays: kogen-setup is built and fake cargo, git and make come first on the PATH

  Scenario: The unmodified rust-cli entry generates a Rust CLI
    Given setup-honor-stack-menu-command-arrays: a menu server serves the unmodified "rust-cli" entry
    When setup-honor-stack-menu-command-arrays: generate runs with --menu for stack "rust-cli" and app "my_app"
    Then setup-honor-stack-menu-command-arrays: the recorded commands are, with <target> standing for the target directory:
      """
      cargo new my_app --bin in <target>
      cargo build in <target>/my_app
      cargo test in <target>/my_app
      cargo run in <target>/my_app
      """
    And setup-honor-stack-menu-command-arrays: the result is one JSON object reporting exit 0 and the generated app path
    And setup-honor-stack-menu-command-arrays: the files under the target directory are exactly:
      """
      my_app
      my_app/Cargo.toml
      my_app/src
      my_app/src/main.rs
      """

  Scenario: A blank command in a four-command entry is rejected before anything is written
    Given setup-honor-stack-menu-command-arrays: a menu server serves the "rust-cli" entry with its second command replaced by "  "
    When setup-honor-stack-menu-command-arrays: generate runs with --menu for stack "rust-cli" and app "my_app"
    Then setup-honor-stack-menu-command-arrays: no command was recorded
    And setup-honor-stack-menu-command-arrays: no target directory was created
    And setup-honor-stack-menu-command-arrays: the result is one JSON object with a non-zero exit and an error naming "build"

  Scenario: An unsupported placeholder in a four-command entry is rejected before anything is written
    Given setup-honor-stack-menu-command-arrays: a menu server serves the "rust-cli" entry with its fourth command replaced by "echo {{other}}"
    When setup-honor-stack-menu-command-arrays: generate runs with --menu for stack "rust-cli" and app "my_app"
    Then setup-honor-stack-menu-command-arrays: no command was recorded
    And setup-honor-stack-menu-command-arrays: no target directory was created
    And setup-honor-stack-menu-command-arrays: the result is one JSON object with a non-zero exit and an error naming "{{other}}"

  Scenario: A failing command stops the later commands
    Given setup-honor-stack-menu-command-arrays: a menu server serves the "rust-cli" entry with its third command replaced by "exit 7"
    When setup-honor-stack-menu-command-arrays: generate runs with --menu for stack "rust-cli" and app "my_app"
    Then setup-honor-stack-menu-command-arrays: the recorded commands are, with <target> standing for the target directory:
      """
      cargo new my_app --bin in <target>
      cargo build in <target>/my_app
      """
    And setup-honor-stack-menu-command-arrays: the result is one JSON object with a non-zero exit and an error naming "exit 7"
    And setup-honor-stack-menu-command-arrays: the result is one JSON object with a non-zero exit and an error naming "test"
