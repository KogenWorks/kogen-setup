Feature: Fix generated iOS screen driver, UITests, README, and generator test gaps

  This feature verifies that `kogen-setup generate` for `swift-swiftui-ios`
  produces a `features/screen/driver.js` that rejects malformed `/result`
  replies and blocks sibling spawns after preparation failure, a
  `features/screen/README.md` with the corrected identifier rule, a
  `features/screen/driver/ScreenDriverUITests.swift` that requires a host in
  `SCREEN_CONTROL_URL` and terminates inside `defer`, and a
  `TestCaptureScriptsGenerated` test that catches reverting any of those rules.

  Scenario: Driver rejects malformed /result replies and handles valid ones
    Given generated-ios-screen-driver-gaps: a swift-swiftui-ios app generated with a local stand-in menu
    When generated-ios-screen-driver-gaps: generated driver.js runs under KOGEN_NODE with shimmed tools and a fake runner posting malformed and valid /result replies
    Then generated-ios-screen-driver-gaps: array, empty-object, and non-array elements replies reject launch and snapshot with an invalid-reply error while elements replies resolve and error replies reject with that error

  Scenario: Preparation failure stops sibling branch from spawning xcodebuild
    Given generated-ios-screen-driver-gaps: a swift-swiftui-ios app generated with a local stand-in menu
    When generated-ios-screen-driver-gaps: simctl bootstatus fails while app xcodegen has exited 0 with stdout closing only after launch rejects
    Then generated-ios-screen-driver-gaps: the runner build process is killed and xcodebuild is never spawned after xcodegen closes

  Scenario: Generated README, UITests, and TestCaptureScriptsGenerated enforce all screen driver fixes
    Given generated-ios-screen-driver-gaps: swift-swiftui-ios apps generated with named and unnamed commands against a local stand-in menu
    When generated-ios-screen-driver-gaps: the generated README and ScreenDriverUITests are inspected and TestCaptureScriptsGenerated is run on the repo and on temporary copies reverting each fix
    Then generated-ios-screen-driver-gaps: both apps have the corrected README and host-checked defer-terminating UITests, and TestCaptureScriptsGenerated passes on the repo and fails on every reverted copy
