# Generated ios app refuses unknown screen id

Slug: generated-ios-app-refuses-unknown-screen-id
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### generated-ios-app-refuses-unknown-screen-id

### Problem

For the `swift-swiftui-ios` stack, kogen-setup writes scripts/screen and features/screen/ expecting the generated iOS app to inspect the -screen launch argument via `UserDefaults.standard.string(forKey: "screen")` and quit when given an unknown screen id. Today `generate/project.go` (`fixupGeneratedProject`) makes no adjustment to the generated Swift app entry file. The starting app renders `Text("Hello, world!")` unconditionally and ignores -screen, so running scripts/screen with an unknown screen id launches the app, shows the home screen, captures it, and exits 0 instead of failing fast.

### Need

Update `generate/project.go` (`fixupGeneratedProject`) for `swift-swiftui-ios` so the generated app entry file at Sources/<Target>App.swift (where Target comes from `stackTargetName` for the iOS stack and app name) handles the -screen launch argument:

- If Sources/<Target>App.swift does not exist (`os.ErrNotExist`), return nil without error so stubbed generator tests that create no Swift source file stay unchanged, matching the sibling fixup helpers in `generate/project.go`.
- When Sources/<Target>App.swift exists, write a SwiftUI `@main` `App` named <Target>App that reads the optional screen id from `UserDefaults.standard.string(forKey: "screen")`:
  - When the value is nil, empty, or `"home"`, display the default home screen (`Text("Hello, world!")`).
  - When the value is any other screen id, print an error message naming the unknown screen id and terminate immediately with non-zero exit status (`exit(1)`).
- Keep the generated Swift file valid SwiftUI that compiles cleanly under the generated project.yml settings (MainActor default isolation, MemberImportVisibility upcoming feature, iOS 26.0) and passes the generated Swift tests.
- Keep the logic minimal and easy to extend when later Intents add real screens (for example a switch over the screen id).
- Add unit test `TestGeneratedIOSAppRefusesUnknownScreenID` in `generate/` verifying that generating a `swift-swiftui-ios` project rewrites Sources/<Target>App.swift to read `UserDefaults.standard.string(forKey: "screen")`, allow unset and `"home"`, and exit non-zero on unknown ids (covering both plain and hyphenated app names whose Swift identifier differs from the directory name), and that `fixupGeneratedProject` returns nil when Sources/<Target>App.swift is absent.

Unchanged: scripts/screen, features/screen/, scripts/capture-screen, project.yml, Tests/<Target>Tests.swift, TestCaptureScriptsGenerated, and all other stacks. Earlier Intents are history; existing unit tests stay green.

### Acceptance

Runs from the repository root, fails on main today, and passes after the change:

1. `TestGeneratedIOSAppRefusesUnknownScreenID` exists and passes:
   `test "$(go test ./generate -run '^TestGeneratedIOSAppRefusesUnknownScreenID$' -count=1 -v | grep -c '^--- PASS: TestGeneratedIOSAppRefusesUnknownScreenID ')" -eq 1`
