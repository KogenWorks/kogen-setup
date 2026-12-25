# Screen sentences

Feature files use these sentences as they are; no step code and no change to the Xcode project is needed. `steps.js` here defines them, `features/steps/screen.js` loads them for the acceptance command, and `driver.js` is the only file that talks to the simulator.

- the app starts showing {string}
- {string} is shown
- {string} is not shown
- {string} is inside {string}
- {string} is below {string}
- {string} is on the first screenful
- {string} is {int} points wide
- {string} is {int} points tall
- {string} is at most {int} points tall
- {string} is {int} points from the {word} edge of the screen
- {string} starts at the same left edge as {string}
- the top of {string} is {int} points below the top of {string}
- the top of {string} is {int} to {int} points below the bottom of {string}
- the gap from {string} to {string} on its right is {int} to {int} points
- the middle of {string} is level with the middle of {string}
- the screen is captured as {string}

The quoted names are accessibility identifiers; in "the app starts showing" and "the screen is captured as" the name is a screen name. Only non-zero elements (ignoring the app root) are matched; an identifier that is empty or duplicated fails every sentence, and one that is absent or zero-sized fails every sentence except "is not shown", which passes when no non-zero element has that identifier. Sizes are in points. "On the first screenful" means the whole frame lies within the screen without scrolling. "Is inside" excludes an element from itself or its own descendant. The word before "edge" is left, right, top or bottom, measured to the element's same side against the full screen frame (not the safe area). "On its right" requires vertical overlap. "Level" means the vertical middles differ by at most 3 points. Exact numbers and "same left edge" allow 1 point; ranges, "at most", containment and "below" allow 0.5.

"The app starts showing" launches the built app with the arguments `-screen <name>`; the app has to read them. "The screen is captured as" requires a single filename (letters, digits, dot, dash or underscore, starting with a letter or digit), writes `<name>.png` into `KOGEN_CAPTURE_DIR`, and does nothing when that is unset.

A check waits up to 8 seconds after its first snapshot, or `KOGEN_SCREEN_WAIT_MS` milliseconds (a non-negative number). The first screen sentence builds the app from `project.yml` and a UI test runner. The device is `KOGEN_SIMULATOR_UDID`, otherwise the iPhone 17 simulator on the newest iOS runtime; it is left booted. Build output goes under `build`.

## Identifiers

An identifier on a plain container (`VStack`, `HStack`, `Section`) or on a `Label` inside a `List` or `Form` is passed to each child and causes duplicate matches; add `.accessibilityElement(children: .contain)` (or `.combine` for a `Label` row) before it to identify one element. A SwiftUI button can swallow an identifier on the text inside it. When a part is missing from the list in a failure message, the app adds a non-tappable accessibility element with the part's frame beside it: `Color.clear.accessibilityElement().accessibilityIdentifier("name").allowsHitTesting(false)`.

The app reads the launch argument with `UserDefaults.standard.string(forKey: "screen")`.

## Limits

- The tree has no font weight, type face, colour, outline, shadow or corner radius. A reviewer judges these on the captured picture.
- A frame says nothing about what covers it: an element under a bottom bar is still on the screenful.
- A lazy stack or list lists only the rows near the screen; a row further down counts as not shown. A plain stack or scrolled view still lists off-screen, hidden and zero-opacity elements.
- A measured number holds for one screen size.
