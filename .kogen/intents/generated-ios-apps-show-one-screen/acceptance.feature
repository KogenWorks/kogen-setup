@generated-ios-apps-show-one-screen
Feature: Generated iOS apps show one screen beside an approved picture

  This feature builds kogen-setup, generates apps from a stand-in menu and runs the generated
  scripts/screen with stand-in xcodegen, xcodebuild, xcrun and plutil on PATH, without Xcode.

  Scenario: Only swift-swiftui-ios gets the screen command
    Given generated-ios-apps-show-one-screen: kogen-setup built from this checkout with stand-in tools
    When generated-ios-apps-show-one-screen: apps are generated from a stand-in menu for these stacks:
      | stack                         |
      | swift-swiftui-ios             |
      | typescript-next-node          |
      | typescript-react-vite-browser |
      | elixir-phoenix-liveview       |
      | go-cli                        |
    Then generated-ios-apps-show-one-screen: only the "swift-swiftui-ios" app has an executable Node script "scripts/screen" with mode 0755 and the file "features/screen/image.swift"
    And generated-ios-apps-show-one-screen: the repository README documents "scripts/screen"

  Scenario: One screen is captured beside its approved picture
    Given generated-ios-apps-show-one-screen: a generated "swift-swiftui-ios" app with stand-in tools
    When generated-ios-apps-show-one-screen: the screen command runs for "taskDetail" with a readable picture and a new output folder
    Then generated-ios-apps-show-one-screen: it exits with status 0
    And generated-ios-apps-show-one-screen: it built, installed, launched the app with that id, took a screenshot and quit the runner
    And generated-ios-apps-show-one-screen: "image.swift" checked the picture through "xcrun swift" before any build or simulator call
    And generated-ios-apps-show-one-screen: the output folder, absent until the app had launched, holds "taskDetail.png" and "taskDetail-side.png"

  Scenario: A failed run leaves no side-by-side
    Given generated-ios-apps-show-one-screen: a generated "swift-swiftui-ios" app with stand-in tools
    When generated-ios-apps-show-one-screen: the screen command runs for "taskDetail" over an old side-by-side once per case:
      | case              | captures  | build  | snapshot    | wait    |
      | black then lit    | black,lit | passes | answers     | default |
      | stays black       | black     | passes | answers     | default |
      | black with 0 wait | black     | passes | answers     | 0       |
      | build fails       | lit       | fails  | answers     | default |
      | app not running   | lit       | passes | not running | default |
    Then generated-ios-apps-show-one-screen: only case "black then lit" exits 0 and leaves a new side-by-side
    And generated-ios-apps-show-one-screen: every case but "black then lit" exits non-zero and leaves no side-by-side
    And generated-ios-apps-show-one-screen: case "stays black" retried 250 ms apart for at least 5000 ms and its error names black
    And generated-ios-apps-show-one-screen: case "black with 0 wait" took one screenshot
    And generated-ios-apps-show-one-screen: case "build fails" prints "Sources/App.swift:7:5: error: cannot find 'missing' in scope"
    And generated-ios-apps-show-one-screen: every case that started the UI runner told it to quit

  Scenario: An app that quits on start fails the run
    Given generated-ios-apps-show-one-screen: a generated "swift-swiftui-ios" app with stand-in tools
    When generated-ios-apps-show-one-screen: the screen command runs for "taskDetail" with an app that exits at once and one that quits after 1 second
    Then generated-ios-apps-show-one-screen: each exits non-zero saying "The app quit when started with -screen" and the id
    And generated-ios-apps-show-one-screen: neither asked the runner to launch, both told it to quit and neither left a side-by-side
    And generated-ios-apps-show-one-screen: the launch the screen sentences use makes no plain simctl launch

  Scenario: A second run is refused while the first holds the simulator or repository
    Given generated-ios-apps-show-one-screen: a generated "swift-swiftui-ios" app with stand-in tools
    When generated-ios-apps-show-one-screen: one run is building and further runs start
    Then generated-ios-apps-show-one-screen: a run from another repository for the same simulator exits non-zero without building
    And generated-ios-apps-show-one-screen: a run in the same repository for another simulator exits non-zero without building
    And generated-ios-apps-show-one-screen: a run from another repository for another simulator is not refused
    And generated-ios-apps-show-one-screen: the first run still exits 0 with its side-by-side
    And generated-ios-apps-show-one-screen: with "KOGEN_SIMULATOR_UDID" unset, a second run of the same user is refused although its HOME differs
    And generated-ios-apps-show-one-screen: a killed run frees its local port, and another program on that port refuses a run

  Scenario: A refused input writes nothing
    Given generated-ios-apps-show-one-screen: a generated "swift-swiftui-ios" app with stand-in tools
    When generated-ios-apps-show-one-screen: the screen command is given each refused input:
      | input                                     |
      | two arguments                             |
      | four arguments                            |
      | id with a path                            |
      | id starting with a dot                    |
      | missing picture                           |
      | unreadable picture                        |
      | picture is the capture                    |
      | picture is the side-by-side               |
      | picture is an output in other letter case |
      | output path is a file                     |
      | wait is a word                            |
      | wait is negative                          |
    Then generated-ios-apps-show-one-screen: each exits non-zero with a plain message and no build or simulator call
    And generated-ios-apps-show-one-screen: none of them wrote, changed or removed a file
