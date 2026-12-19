Feature: Validate generated app names by shell safety
  This feature verifies that kogen-setup generate accepts any shell-safe app name,
  refuses unsafe names before running anything, and shows generator refusals.

  Background:
    Given generate-app-name-by-safety-only: kogen-setup is built with a stand-in generator on PATH
    And generate-app-name-by-safety-only: a local menu server serves "swift-swiftui-ios" with stand-in generator commands

  Scenario: A capitalised name reaches the generator
    When generate-app-name-by-safety-only: generate runs for stack "swift-swiftui-ios" and app "ProbeApp"
    Then generate-app-name-by-safety-only: generation succeeds and the recorded commands are:
      | create ProbeApp |
      | build ProbeApp  |
      | test ProbeApp   |
      | run ProbeApp    |

  Scenario: Names that work today still work
    When generate-app-name-by-safety-only: generate runs for stack "swift-swiftui-ios" and app "probe_app"
    Then generate-app-name-by-safety-only: generation succeeds and the recorded commands are:
      | create probe_app |
      | build probe_app  |
      | test probe_app   |
      | run probe_app    |

  Scenario: An unsafe name is refused before anything runs
    When generate-app-name-by-safety-only: generate runs for stack "swift-swiftui-ios" with each unsafe app name:
      | Bad Name |
      | Bad'Name |
      | Bad"Name |
      | Bad/Name |
      | Bad$Name |
      | Bad;Name |
    Then generate-app-name-by-safety-only: every unsafe name is refused with a message saying which characters are allowed, no command ran, and no target directory was created

  Scenario: The generator's refusal is shown
    When generate-app-name-by-safety-only: generate runs for stack "swift-swiftui-ios" and app "RejectMe" with the generator rejecting "RejectMe" with "swift-gen: invalid app name RejectMe"
    Then generate-app-name-by-safety-only: generation fails non-zero and prints the generator error "swift-gen: invalid app name RejectMe"
