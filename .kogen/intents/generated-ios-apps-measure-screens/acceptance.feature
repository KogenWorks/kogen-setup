Feature: Screen measurement sentences for generated iOS apps

  This feature verifies that `kogen-setup generate swift-swiftui-ios` writes the
  seven screen measurement files, that every sentence passes and fails as
  specified against fixed frames, that `driver.js` cleans up spawned processes
  and ignores stale or bad `/result` replies under shims, and that a real
  SwiftUI app runs on the iPhone 17 simulator with clean teardown.

  Scenario: All screen sentences pass against fixed frames and capture writes a PNG
    Given generated-ios-apps-measure-screens: a swift-swiftui-ios app generated with a local stand-in menu
    When generated-ios-apps-measure-screens: driver.js is replaced with fixed frames and Cucumber runs every screen sentence with capture enabled
    Then generated-ios-apps-measure-screens: every sentence passes, capture leaves a PNG file, and the generated and repository READMEs document the screen files

  Scenario: Failing measurements, bad inputs, and driver lifecycle errors behave safely
    Given generated-ios-apps-measure-screens: a swift-swiftui-ios app generated with a local stand-in menu
    When generated-ios-apps-measure-screens: negative screen checks run with a short KOGEN_SCREEN_WAIT_MS and shimmed driver.js lifecycle checks run
    Then generated-ios-apps-measure-screens: all invalid and off-by-8-points checks fail, a slow first snapshot still waits, and driver.js leaves no child alive or mis-resolved on failures, SIGTERM, stop, or stale /result replies

  Scenario: Real SwiftUI app on iPhone 17 passes beta check, fails gamma check, and cleans up
    Given generated-ios-apps-measure-screens: a swift-swiftui-ios app generated with a local stand-in menu
    When generated-ios-apps-measure-screens: project.yml and an alpha-beta-gamma SwiftUI view are added and Cucumber runs once with a short KOGEN_SCREEN_WAIT_MS
    Then generated-ios-apps-measure-screens: beta below alpha passes and captures a PNG, gamma below beta fails on that sentence, and no app-folder process or simulator runner remains alive
