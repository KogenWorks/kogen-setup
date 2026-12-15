# Preserve schemes in attached curl headers

Slug: setup-curl-attached-header-scheme
Model: not applicable — command redaction is a stateless string transformation.
Acceptance:
- .kogen/intents/setup-curl-attached-header-scheme/acceptance.feature
- features/steps/setup-curl-attached-header-scheme__scan.js
- features/steps/setup-curl-attached-header-scheme__driver/observe_test.go.txt

In `setup`, `initCredentialLiteral(command string) (string, bool)` takes command text, not a command to execute. In curl, preserve the `Basic`, `Token`, or `Bearer` scheme when a quoted `Authorization` or `Proxy-Authorization` header is attached directly to `-H`, or when an unquoted authorization header with backslash-escaped spaces follows `--header=` or `-H=`. Replace only the credential literal with `***` and return `true`; keep the original flag, header name, colon, scheme spelling, spaces, backslashes, quotes and remaining command text. This replaces whole-value masking in the affected cases; it does not change which existing header categories are treated as secrets. Keep existing redaction for a separate quoted `-H` argument and an unquoted `--proxy-header=` argument. Leave non-secret headers unchanged and return `false` if there is no credential literal. The scanner signature, callers and configuration stay unchanged.

## Decisions
- Preserve the scanner's case-insensitive authorization header and scheme matching and its literal detection semantics. (evidence: setup/init_credentials.go; setup/init_credentials_header_equals_test.go; setup/init_credentials_test.go) (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- Reusable modules inside a codebase come before extracting a library. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)

## Source comparison
- Addressed and superseded: the Problem's four whole-value redactions reported on `2071891` are replaced by the scheme-preserving outputs in rows 1–4 of `acceptance.feature` (Wanted 1, 2 and the long-option case of 3). Row 5 covers the exact short equals-form case of Wanted 3. The scenario compares the complete returned text and detection flag directly at the requested scanner boundary.
- Addressed: Wanted 4's separate quoted argument and escaped-space proxy argument are rows 6 and 7; row 8 uses the existing non-secret Accept example from `setup/init_credentials_header_equals_test.go`. None of these outputs is superseded. The existing authorization and header-equals tests remain in force.
- Addressed: the two owner decisions and the Not wanted constraints are in Decisions. Only scanner behavior and focused regression coverage are in scope for Build. No protected file needs a Build edit; the configured checks and acceptance runner remain unchanged. No other requested behavior is omitted or in conflict.

## Tests
- Attached quoted Authorization headers preserve the Basic and Token schemes: cover the two reproductions in the scanner's table-driven authorization tests and in acceptance (regression)
- Attached quoted Proxy-Authorization preserves its Basic scheme: cover the reproduction in the scanner's table-driven authorization tests and in acceptance (regression)
- Unquoted long and short equals header arguments preserve the scheme and escaped spaces: extend `TestInitCredentialLiteralHeaderEquals` with both reproductions and check them in acceptance (regression)
- Separate quoted authorization arguments retain scheme preservation: keep `TestInitCredentialLiteralAuthorization` and the standalone row in acceptance (existing)
- Unquoted proxy header arguments retain escaped-space scheme preservation: keep `TestInitCredentialLiteralHeaderEquals` and the proxy row in acceptance (existing)
- Non-secret headers return unchanged text with no detection: keep `TestInitCredentialLiteralHeaderEquals` and the Accept row in acceptance (existing)

## Feasibility
- Go 1.27.2, Node 24.21.0 and Cucumber 13.3.0 were available; the existing authorization and header-equals unit tests passed (probe: exit 0, 71.5 s including cold dependency setup). The controls generator emitted the implementation overlays (probe: exit 0, 0.2 s).
- The protected Go test overlay calls the real scanner on the scenario's synthetic string inputs and writes an ordered JSON array of return pairs; the step compares that array with literal expectations. No curl commands run. On the unchanged scanner, the three preservation rows passed (probe: exit 0, 47.9 s), and changing only the last row's expected detection flag reached and failed the same tuple assertion (probe: exit 1, 25.8 s).
- evidence: {"id":"curl-header-observer","kind":"observer","inputs":[".kogen/intents/setup-curl-attached-header-scheme/acceptance.feature","setup/init_credentials.go"],"observers":["features/steps/setup-curl-attached-header-scheme__scan.js","features/steps/setup-curl-attached-header-scheme__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"feature=.kogen/intents/setup-curl-attached-header-scheme/acceptance.feature; tmp=$(mktemp -d) || exit 2; trap 'rm -rf \"$tmp\"' EXIT; sed '7,11d' \"$feature\" > \"$tmp/control.feature\" || exit 2; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require features/steps/setup-curl-attached-header-scheme__scan.js --format summary \"$tmp/control.feature\" 2>&1); status=$?; if [ \"$status\" -ne 0 ]; then printf '%s\\n' \"$out\"; exit \"$status\"; fi; printf '%s\\n' \"$out\" | grep -E '^[0-9]+ (scenarios?|steps?) '","exit":0,"output":"1 scenario (1 passed)\n1 step (1 passed)\n"},{"name":"bad","command":"feature=.kogen/intents/setup-curl-attached-header-scheme/acceptance.feature; tmp=$(mktemp -d) || exit 2; trap 'rm -rf \"$tmp\"' EXIT; sed -e '7,11d' -e 's/, false]$/, true]/' \"$feature\" > \"$tmp/control.feature\" || exit 2; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require features/steps/setup-curl-attached-header-scheme__scan.js --format summary \"$tmp/control.feature\" 2>&1); status=$?; if [ \"$status\" -ne 1 ] || ! printf '%s\\n' \"$out\" | grep -Fq 'AssertionError [ERR_ASSERTION]: go test ./setup -run ^TestCurlAttachedHeaderSchemeAcceptance$: got '; then printf '%s\\n' \"$out\"; exit 2; fi; printf '%s\\n' \"$out\" | grep -E '^[0-9]+ (scenarios?|steps?) '; exit \"$status\"","exit":1,"output":"1 scenario (1 failed)\n1 step (1 failed)\n"}]}
