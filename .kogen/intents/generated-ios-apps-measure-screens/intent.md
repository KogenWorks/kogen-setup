# Add screen sentences to generated iOS apps

Slug: generated-ios-apps-measure-screens
Model: not applicable — generation writes static embedded templates and screen measurement steps evaluate stateless assertions over driver snapshots
Acceptance:
- .kogen/intents/generated-ios-apps-measure-screens/acceptance.feature
- features/steps/generated-ios-apps-measure-screens__steps.js

When `kogen-setup generate swift-swiftui-ios` runs with either named or unnamed `commands`, after those commands succeed `generate` also writes seven files from embedded templates into the generated app directory: `features/screen/steps.js`, `features/screen/driver.js`, `features/screen/README.md`, `features/screen/driver/Host.swift`, `features/screen/driver/project.yml`, `features/screen/driver/ScreenDriverUITests.swift`, and `features/steps/screen.js` (which only loads the sentences). A proven commit exists on origin branch `lab/screen-sentences-20261225` that Build may fetch and apply as a starting point; this Intent and its acceptance scenarios are the authority.

A generated iOS project then writes only feature files using these exact sixteen Cucumber sentences:

- `the app starts showing {string}`
- `{string} is shown`
- `{string} is not shown`
- `{string} is inside {string}`
- `{string} is below {string}`
- `{string} is on the first screenful`
- `{string} is {int} points wide`
- `{string} is {int} points tall`
- `{string} is at most {int} points tall`
- `{string} is {int} points from the {word} edge of the screen`
- `{string} starts at the same left edge as {string}`
- `the top of {string} is {int} points below the top of {string}`
- `the top of {string} is {int} to {int} points below the bottom of {string}`
- `the gap from {string} to {string} on its right is {int} to {int} points`
- `the middle of {string} is level with the middle of {string}`
- `the screen is captured as {string}`

Elements match by non-empty accessibility identifier among non-zero elements (ignoring the app root). An empty identifier fails every sentence; an absent, duplicated, or zero-sized identifier fails every sentence except `{string} is not shown` (which passes when no non-zero element matches). `{string} is on the first screenful` means the whole frame lies within the screen. Edge distance accepts `left`, `right`, `top`, or `bottom`, measured from the element's same side to the full screen frame. Level means vertical middles are at most 3 points apart. Exact numbers and `{string} starts at the same left edge as {string}` allow 1 point; ranges, `{string} is at most {int} points tall`, containment, and `{string} is below {string}` allow 0.5 points. `{string} is inside {string}` excludes self and descendants; `on its right` requires vertical overlap. Checks wait up to 8 seconds after the first snapshot, or `KOGEN_SCREEN_WAIT_MS` milliseconds (a non-negative finite number; invalid values fail). A failing check lists elements with identifiers and frames.

`features/screen/driver.js` is the only file talking to the simulator and exports `launch`, `snapshot`, `screenshot`, and `stop`. `snapshot` resolves to elements with `id`, `label`, `value`, `parent`, `x`, `y`, `width`, and `height`, with the first element being the app with the screen's frame. The first screen sentence runs `xcodegen`, builds the app scheme into `build`, builds a UI test runner (empty host app, iOS 17.0) into `build/screen-driver`, boots the simulator when needed, reinstalls the built app, and starts the runner. The built app and bundle identifier are read from the build output. The device is `KOGEN_SIMULATOR_UDID`, otherwise iPhone 17 on the newest iOS runtime; it stays booted. The app starts with `-screen <name>`, which it reads itself. Capture requires a single filename (ASCII letter/digit followed by ASCII letters, digits, `.`, `-`, `_`), writes `<name>.png` into `KOGEN_CAPTURE_DIR`, and does nothing when `KOGEN_CAPTURE_DIR` is unset. When Cucumber ends, the runner terminates the app and exits; build failure, `stop` during build, or `SIGINT`/`SIGTERM` kills spawned processes and descendants. Stale or bad `/result` replies do not mis-resolve or crash. Non-finite frames become zero, and runner setup or protocol errors fail `xcodebuild`.

`features/screen/README.md` lists the sixteen sentences and SwiftUI accessibility facts: an identifier on a plain container (or a `Label` in a `List` or `Form`) propagates to children unless `.accessibilityElement(children: .contain)` or `.combine` precedes it; a SwiftUI button can swallow its text's identifier, restored by a non-tappable accessibility element beside it; lazy stacks and lists list only nearby rows while plain stacks and scroll views still list off-screen, hidden, and zero-opacity elements; no font, colour, outline, shadow, or corner radius; frames ignore occlusion; numbers hold for one screen size.

Unchanged: commands run, recorded text, `scripts` files, other stacks, and refusals. The repository `README.md` names all seven files. A Go test covers that only `swift-swiftui-ios` gets them. Earlier Intents are history and Go tests stay green.

## Decisions
- Write the seven embedded screen measurement files only for swift-swiftui-ios after named or unnamed generator commands succeed, leaving commands run, recorded text, scripts files, other stacks, and refusals unchanged (decision: D1, round 1) (constraint: Only swift-swiftui-ios receives features/screen/steps.js, features/screen/driver.js, features/screen/README.md, features/screen/driver/Host.swift, features/screen/driver/project.yml, features/screen/driver/ScreenDriverUITests.swift, and features/steps/screen.js) (evidence: generate/generate.go; generate/generate_test.go; generate/templates/capture/ios-capture-screen; generate/templates/capture/ios-README.md) (source: request)
- Keep features/screen/driver.js as the only file talking to the simulator, exporting launch, snapshot, screenshot, and stop, with build failure, stop during build, or SIGINT/SIGTERM killing spawned processes and descendants, stale or bad /result replies never mis-resolving or crashing, and no app-folder process or simulator runner remaining alive afterwards (decision: D2, round 1) (constraint: Runner setup or protocol errors fail xcodebuild and non-finite frames become zero) (evidence: generate/generate.go; README.md) (source: request)
- Implement all sixteen exact screen measurement sentences in features/screen/steps.js loaded by features/steps/screen.js, where an empty identifier fails every sentence, an absent, duplicated, or zero-sized identifier fails every sentence except is not shown, checks wait up to 8 seconds or KOGEN_SCREEN_WAIT_MS after the first snapshot, and capture writes <name>.png into KOGEN_CAPTURE_DIR or does nothing when unset (decision: D3, round 1) (constraint: Exact numbers and same left edge allow 1 point; ranges, at most, containment, and below allow 0.5; level allows 3 points) (evidence: README.md) (source: request)
- Document all seven generated files in README.md and the sentences plus SwiftUI accessibility facts in features/screen/README.md, and cover stack exclusivity in a Go test in generate/generate_test.go (decision: D4, round 1) (constraint: Existing Go tests stay green and earlier Intents remain untouched) (evidence: README.md; generate/generate_test.go) (source: request)

## Source comparison
- `kogen-setup generate swift-swiftui-ios` writing the seven files (`features/screen/steps.js`, `features/screen/driver.js`, `features/screen/README.md`, `features/screen/driver/Host.swift`, `features/screen/driver/project.yml`, `features/screen/driver/ScreenDriverUITests.swift`, `features/steps/screen.js`) for named and unnamed commands only for `swift-swiftui-ios`: addressed in D1, Tests, and all acceptance scenarios.
- All sixteen exact Cucumber sentences, element matching (`id`, `label`, `value`, `parent`, `width`, `height`), tolerances, `KOGEN_SCREEN_WAIT_MS`, `KOGEN_CAPTURE_DIR`, `<name>.png`, and error diagnostics: addressed in D3 and acceptance scenarios 1 and 2.
- `driver.js` exports (`launch`, `snapshot`, `screenshot`, `stop`), `xcodegen`, `xcodebuild`, `build`, `build/screen-driver`, `KOGEN_SIMULATOR_UDID`, `-screen <name>`, `SIGINT`, `SIGTERM`, `/result` resilience, and runner cleanup: addressed in D2 and acceptance scenarios 2 and 3.
- `features/screen/README.md` (`Label`, `List`, `Form`, `.accessibilityElement(children: .contain)`, `.combine`, button swallowing, lazy vs plain stacks, non-visual limits, occlusion, single screen size) and repo `README.md` naming all seven files: addressed in D4 and acceptance scenario 1.
- Unchanged `scripts` files, other stacks, refusals, commands run, recorded text, and Go test coverage: addressed in D1, D4, and Tests.
- Acceptance runner invocation using `kogen-setup`, `KOGEN_NODE`, `KOGEN_CUCUMBER`, `--strict --require 'features/steps/*.js'`, `project.yml`, `alpha`, `beta`, `gamma`: addressed in acceptance scenarios 1, 2, and 3.

## Tests
- Only swift-swiftui-ios with named or unnamed commands gets the seven screen measurement files while other stacks and scripts files stay unchanged: add a table-driven test in generate/generate_test.go covering swift-swiftui-ios named and unnamed generation and non-iOS stacks (integration)
- All sixteen screen measurement sentences pass against fixed frames and capture writes a PNG file: Cucumber acceptance scenario replacing features/screen/driver.js with fixed frames (scenario)
- Failing measurements, invalid identifiers, self/child containment, non-overlapping right gaps, bad KOGEN_SCREEN_WAIT_MS, and escaping capture names fail while a slow first snapshot still waits: Cucumber acceptance scenario with fixed frames and short KOGEN_SCREEN_WAIT_MS (scenario)
- Build failure, SIGTERM, and stop during build leave no child alive and stale or bad /result replies do not mis-resolve or crash: Cucumber acceptance scenario with shimmed tools for driver.js (scenario)
- Real SwiftUI app with alpha, beta, and gamma built with XcodeGen and Xcode on iPhone 17 simulator passes the matching beta check with PNG capture, fails the mismatched gamma check on that sentence, and leaves no app-folder process or simulator runner alive: Cucumber acceptance scenario on macOS with Xcode, XcodeGen, and iPhone 17 simulator (scenario)
- Repo README.md names all seven generated files and features/screen/README.md lists the sentences and SwiftUI accessibility facts: checked in generate/generate_test.go and acceptance scenario 1 (integration)

## Feasibility
- none
