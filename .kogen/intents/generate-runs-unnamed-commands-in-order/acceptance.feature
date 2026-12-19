Feature: Generate runs unnamed command lists in order regardless of length
  This feature runs the built kogen-setup binary with its generate subcommand against local HTTP menu servers and stand-in generator shims on PATH, verifying that unnamed four-command lists follow the sequence rule while named recipes retain create, build, test, run and run_ready semantics.

  Background:
    Given generate-runs-unnamed-commands-in-order: kogen-setup is built with stand-in generator commands on PATH

  Scenario: Four unnamed commands whose first does not create the app generate the app
    Given generate-runs-unnamed-commands-in-order: a local menu server serves "sample-stack" with four unnamed commands whose first does not create the app
    When generate-runs-unnamed-commands-in-order: generate runs for stack "sample-stack" and app "halcyon" with extra flags "--database" "sqlite3" "--no-mailer"
    Then generate-runs-unnamed-commands-in-order: generate exits 0 and returns the app path
    And generate-runs-unnamed-commands-in-order: the recorded commands ran in order with the last inside the app folder and caller flags only on the creating command

  Scenario: Four unnamed commands that each enter the app folder themselves still generate
    Given generate-runs-unnamed-commands-in-order: a local menu server serves "swift-swiftui-ios" with four unnamed commands that each enter the app folder themselves
    When generate-runs-unnamed-commands-in-order: generate runs for stack "swift-swiftui-ios" and app "my_app"
    Then generate-runs-unnamed-commands-in-order: generate exits 0 and returns the app path
    And generate-runs-unnamed-commands-in-order: all four commands ran from the target folder in order

  Scenario: Named commands keep their meaning
    Given generate-runs-unnamed-commands-in-order: a local menu server serves named recipes for "named-ready" with run_ready and "named-missing" without creating the app
    When generate-runs-unnamed-commands-in-order: generate runs for both named recipes with app "my_app"
    Then generate-runs-unnamed-commands-in-order: the ready named recipe exited 0 with build, test and run inside the app folder
    And generate-runs-unnamed-commands-in-order: the readiness server was stopped after answering ready
    And generate-runs-unnamed-commands-in-order: the missing-directory run failed before build ran
