# Generate a screen command for iOS apps

Slug: generated-ios-apps-show-one-screen
Model: not applicable — the only shared state is a local port hold that ends with its process, which acceptance exercises directly
Acceptance:
- .kogen/intents/generated-ios-apps-show-one-screen/acceptance.feature
- features/steps/generated-ios-apps-show-one-screen__steps.js
- features/steps/generated-ios-apps-show-one-screen__standins/tool.js

For `swift-swiftui-ios` only, `generate` also writes `scripts/screen`, a Node script without external packages with mode 0755, and `features/screen/image.swift`. The repository README documents the command. An app can then build, show one named screen and put the capture beside an approved picture without driving the simulator by hand.

Unchanged: starting-point commands and recorded text, `scripts/capture-screen` and its scripts README, the screen sentences, browser stacks, non-UI stacks and existing refusals. Earlier Intents are history and the Go tests stay green.

## The command

`scripts/screen <screen id> <approved picture> <output folder>`

1. Before any build or simulator tool it checks: the screen id starts with an ASCII letter or digit and uses only ASCII letters, digits, dots, underscores and hyphens; the picture is a file that `image.swift`, run with `xcrun swift`, can read, and a PNG must also end with its closing chunk; the picture is not one of the two output files; the output folder, if present, is a folder; `KOGEN_SCREEN_WAIT_MS`, when set, is a non-negative number. A refused input writes nothing and prints an error.
2. It takes the holds, then removes this screen's old capture and `-side.png`, so a run that fails from here on leaves no stale side-by-side.
3. Build, simulator choice, install, snapshot, screenshot and cleanup come from `features/screen/driver.js`. The driver first starts the app with a plain simulator launch, `simctl launch` with `-screen` and the id. An app that has quit 2 seconds later fails the run with `The app quit when started with -screen <id>.` and the UI runner is not asked to launch it. Only this command does the extra launch; the screen sentences do not.
4. The output folder is created only after the app has launched. The capture is the screen id plus `.png`.
5. A capture whose pixels are all black or transparent is retried every 250 ms for the wait window, 5000 ms by default, then the run fails with a message naming black.
6. The side-by-side is the screen id plus `-side.png`, at capture height: the approved picture scaled on the left, a 16-pixel grey gap, the capture on the right. The command does not judge whether they match.

A build failure prints the compiler error lines. Every failure exits non-zero and stops the driver.

The app decides what each id shows. The command cannot tell whether the app recognized it: an app that ignores `-screen`, as a freshly generated one does, gives the same picture for every id.

## Source of the change

The change exists as one commit on branch `lab/screen-command-20261225`. It touches `README.md`, `generate/generate.go`, `generate/generate_test.go`, `generate/templates/screen/driver.js`, and adds `generate/templates/capture/ios-screen` and `generate/templates/screen/image.swift`.

## Decisions
- Build fetches branch lab/screen-command-20261225 from origin, applies its commit 9c1901e74deeba41beae095c158a3e6a78fec187 to the working tree uncommitted, then makes the corrections the next decisions name. If the branch cannot be fetched, Build writes the same behaviour from this Intent (decision: D1, round 1) (evidence: generate/generate.go) (assumption: the branch still ends at that commit and Build can reach origin. In a scratch clone its diff applied to HEAD with a three-way apply and its Go tests passed) (source: request)
- The hold for an unset KOGEN_SIMULATOR_UDID is keyed on the user id from os.userInfo, not on HOME as the lab commit does (decision: D2, round 1) (constraint: two runs by one user with the variable unset or empty refuse each other whatever HOME each has) (evidence: generate/templates/screen/driver.js) (assumption: a Node probe showed os.homedir follows HOME while the user id does not) (source: request)
- The picture-is-an-output check compares file identity, device and inode, not path spelling as the lab commit does (decision: D3, round 1) (constraint: an approved picture that is an output file under another letter case is refused and never removed) (assumption: a probe on this macOS host showed fs.realpathSync keeps the given letter case, so the lab commit would delete such a picture) (source: request)
- image.swift answers scripts/screen as in the lab commit: exit 0 on success, exit 2 with The screen is black and the capture path on stderr for an all-black or transparent capture, exit 1 for any other failure (decision: D4, round 1) (constraint: scripts/screen retries only on exit 2) (assumption: this protocol exists only in the lab commit, and the stand-in swift of acceptance answers with it) (source: request)
- A run whose simulator hold and repository hold derive the same local port holds it once and is not refused, unlike the lab commit (decision: D5, round 1) (assumption: two hashed ports can coincide by chance and acceptance does not force that case) (source: request)
- A second run is refused with a plain message while another run is in the same repository, or has the same `KOGEN_SIMULATOR_UDID` value, or, for the same user, also leaves it unset (source: request)
- The hold is a local port, freed however the first run ends; another program on that port also causes the refusal (source: request)
- A run in another repository with another `KOGEN_SIMULATOR_UDID` value is not refused (source: request)
- `generate` writes the two new files next to the screen sentence files it already writes for `swift-swiftui-ios`, and `scripts/screen` in the same way as `scripts/capture-screen` (evidence: generate/generate.go) (source: request)
- The Go subtest that leaves `KOGEN_SIMULATOR_UDID` unset takes the real per-user hold, so it retries while another run on the host holds it (evidence: generate/templates/screen/driver.js) (source: request)

## Source comparison
- Problem, no executable `scripts/screen`: addressed by The command.
- Need, generated files, mode, README: addressed by the opening paragraph and scenario 1.
- Need, argument checks, hold, removal of old files, driver, plain launch, output folder, black retry, side-by-side, failures: addressed by The command and the Decisions; acceptance scenarios 2 to 6.
- Need, `image.swift` reading and drawing: not decidable without Xcode, so acceptance uses a stand-in `swift` and `TestIOSScreenCommand` uses the real one where `/usr/bin/xcrun` exists.
- Lab commit where it differs from the request: the `HOME` key (D2) and the path-spelling comparison (D3) are superseded.
- Unchanged list: addressed by the second paragraph; kept by the existing Go tests and scenario 4 for the screen sentences.
- Acceptance items 1 to 6: scenarios 1, 2, 3, 4, 5 and 6 in that order. Stand-in `xcodegen`, `xcodebuild`, `xcrun` and `plutil` are on `PATH`, `xcrun` answers the `swift` calls and `simctl launch`, and the stand-in UI runner returns each command's `id`.

## Tests
- Generate writes `scripts/screen` and `features/screen/image.swift` for `swift-swiftui-ios` only and the README names the command: `TestCaptureScriptsGenerated` in `generate/generate_test.go`, updated as in the lab commit (integration)
- The command's inputs, holds, launch check, retry, side-by-side, image reading and failures: `TestIOSScreenCommand` in `generate/generate_test.go`, taken from the lab commit (integration)
- An approved picture that is an output under another letter case is refused and kept, checked only where the file system treats both names as one file: a new subtest of `TestIOSScreenCommand` (regression)
- Runs of one user with `KOGEN_SIMULATOR_UDID` unset refuse each other across different `HOME` values: a new subtest of `TestIOSScreenCommand` (regression)
- The command-line behaviour end to end with stand-in tools: `acceptance.feature` (scenario)

## Proof size
No existing step or fixture stands in for `xcodegen`, `xcodebuild`, `xcrun`, `plutil` and the UI test runner, and the request asks acceptance to run the generated command against exactly such stand-ins. One small program plays all of them.

## Feasibility
- The lab commit's diff applies to HEAD and its two Go tests pass there with the real `xcrun swift`. (scratch clone: exit 0, 23 s)
- All acceptance scenarios pass with the lab commit plus D2, D3 and D5, and each control overlay is rejected at its named step. (scratch clone: about 31 s for the feature)
- evidence: {"id":"standin-swift","kind":"observer","inputs":[],"observers":["features/steps/generated-ios-apps-show-one-screen__standins/tool.js"],"checks":[{"name":"good","command":"d=$(mktemp -d) && t=\"$PWD/features/steps/generated-ios-apps-show-one-screen__standins/tool.js\" && cd \"$d\" && printf approved > picture && printf lit > capture && TOOL_LOG=calls \"${KOGEN_NODE:-node}\" \"$t\" xcrun swift image.swift picture capture side && cat side","exit":0,"output":"side-by-side of approved and lit"},{"name":"bad","command":"d=$(mktemp -d) && t=\"$PWD/features/steps/generated-ios-apps-show-one-screen__standins/tool.js\" && cd \"$d\" && printf approved > picture && printf black > capture && TOOL_LOG=calls \"${KOGEN_NODE:-node}\" \"$t\" xcrun swift image.swift picture capture side","exit":2,"output":"The screen is black: capture\n"}]}
