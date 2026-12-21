Feature: Generated UI apps include a screen capture script
  This feature verifies that kogen-setup generate writes an executable
  scripts/capture-screen and a short two-sentence README for the four UI stacks
  without changing recorded commands, validates inputs, invokes xcrun or
  Playwright as specified, and leaves no scripts directory for other stacks.

  Background:
    Given generated-ui-apps-capture-a-screen: kogen-setup is built with stand-in generator tools on PATH

  Scenario: iOS app receives an executable capture script without changing recorded commands
    Given generated-ui-apps-capture-a-screen: a local menu server serves "swift-swiftui-ios" with stand-in generator commands
    When generated-ui-apps-capture-a-screen: generate runs for stack "swift-swiftui-ios" and app "probe"
    Then generated-ui-apps-capture-a-screen: generation succeeds with the expected recorded commands:
      | create probe |
      | build probe  |
      | test probe   |
      | run probe    |
    And generated-ui-apps-capture-a-screen: the generated app contains an executable "scripts/capture-screen" and a two-sentence iOS scripts README

  Scenario: iOS capture script launches with -screen and screenshots to KOGEN_CAPTURE_DIR
    Given generated-ui-apps-capture-a-screen: a local menu server serves "swift-swiftui-ios" with stand-in generator commands
    And generated-ui-apps-capture-a-screen: generate has run for stack "swift-swiftui-ios" and app "probe"
    When generated-ui-apps-capture-a-screen: "scripts/capture-screen" runs for screen "home" with a stand-in xcrun and a fresh KOGEN_CAPTURE_DIR
    Then generated-ui-apps-capture-a-screen: the script exits 0, writes "home.png" in KOGEN_CAPTURE_DIR, and xcrun saw launch argument "-screen" "home" before "simctl io booted screenshot"

  Scenario: Capture script rejects unset KOGEN_CAPTURE_DIR and malformed screen names
    Given generated-ui-apps-capture-a-screen: a local menu server serves "swift-swiftui-ios" with stand-in generator commands
    And generated-ui-apps-capture-a-screen: generate has run for stack "swift-swiftui-ios" and app "probe"
    When generated-ui-apps-capture-a-screen: "scripts/capture-screen" runs with KOGEN_CAPTURE_DIR unset for screen "home" and with KOGEN_CAPTURE_DIR set for malformed screen "Home Page"
    Then generated-ui-apps-capture-a-screen: the unset-directory run exits non-zero with one plain stderr sentence naming "KOGEN_CAPTURE_DIR" and writes no file
    And generated-ui-apps-capture-a-screen: the malformed-name run exits non-zero with one plain stderr sentence and writes no file

  Scenario: Browser stacks receive executable capture scripts with default origins, KOGEN_APP_URL override and optional route
    Given generated-ui-apps-capture-a-screen: a local menu server serves browser stacks "typescript-next-node", "typescript-react-vite-browser" and "elixir-phoenix-liveview"
    When generated-ui-apps-capture-a-screen: generate runs for those browser stacks and their capture scripts run with a stand-in npx
    Then generated-ui-apps-capture-a-screen: "typescript-next-node" writes "home.png" using viewport 393 by 852 at "http://127.0.0.1:3000/home" and with KOGEN_APP_URL "http://127.0.0.1:8080" and route "/a/b" uses "http://127.0.0.1:8080/a/b"
    And generated-ui-apps-capture-a-screen: "typescript-react-vite-browser" writes "home.png" using viewport 393 by 852 at "http://127.0.0.1:5173/home"
    And generated-ui-apps-capture-a-screen: "elixir-phoenix-liveview" writes "home.png" using viewport 393 by 852 at "http://127.0.0.1:4000/home"
    And generated-ui-apps-capture-a-screen: each generated browser app has a two-sentence web scripts README

  Scenario: Stacks outside the four UI stacks receive no scripts directory
    Given generated-ui-apps-capture-a-screen: a local menu server serves "go-service" with stand-in generator commands
    When generated-ui-apps-capture-a-screen: generate runs for stack "go-service" and app "probe"
    Then generated-ui-apps-capture-a-screen: generation succeeds and leaves no "scripts" directory in the generated app
