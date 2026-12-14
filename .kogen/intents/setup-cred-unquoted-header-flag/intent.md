# Redact credentials in equals-form header flags

Slug: setup-cred-unquoted-header-flag
Model: not applicable — classification and redaction are stateless transformations of a command string.
Acceptance:
- .kogen/intents/setup-cred-unquoted-header-flag/acceptance.feature
- features/steps/setup-cred-unquoted-header-flag__scan.js
- features/steps/setup-cred-unquoted-header-flag__driver/observe_test.go.txt

In `setup/init_credentials.go`, make `initCredentialLiteral(command string) (string, bool)` recognize credential headers supplied as unquoted `--header=...` values or as quoted or unquoted `-H=...` values. For a literal credential, return the command with only the credential replaced by `***`, and return `true`. Preserve the exact flag, `=`, header name, colon, quoting, spacing, any `Authorization` scheme (`Bearer`, `Basic`, or `Token`), and the rest of the command. A whole `$VAR` or `${VAR}` in the credential position is not a literal. If there are no other literal credentials, return the original command and `false`.

This replaces the missed classification of these header forms. Existing quoted long header flags still work. An unquoted value of an unrelated credential flag such as `--password` remains subject to whole-value redaction, not header redaction, even when it contains a colon. Keep the existing Init callers and diagnostics unchanged apart from the corrected scanner result. No comments, no fallbacks, no options, nothing beyond the outcomes above. (evidence: setup/init_credentials.go; setup/init_credentials_header_equals_test.go; setup/init_credentials_test.go; setup/init.go)

## Decisions
- Apply the new recognition to `--header=` and `-H=`; keep existing quoted long flag and separate-argument header handling, rather than treating all unquoted flags with colons as headers (evidence: setup/init_credentials.go; setup/init_credentials_header_equals_test.go; setup/init_credentials_test.go) (source: request)
- Keep the existing `***` redaction marker and the whole environment-reference exemption after any authorization scheme (evidence: setup/init_credentials.go; setup/init_credentials_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above (source: request)
- Reusable modules inside a codebase come before extracting a library (source: request)
- No AGENTS.md or GEMINI.md files (source: request)
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins; no other component calls a provider API or reads a provider API key (source: request)
- Setup generates any stack that stack.menu covers and learns what to run from stack.menu; there is no separate starter product (source: request)

## Source comparison
- Addressed: the Request problem report and Wanted 1–2 map to the scanner contract and the first six rows of `acceptance.feature`. The three reported misses on `1f56b08` are reproduced with the exact command strings, the additional unquoted short example is included, and the quoted short rows check `Bearer`, `Basic` and `Token` without losing the flag, header or shell syntax. The historical `go test -v -run TestReproCredsAndRemote ./setup` is a reproduction reference from the request, not a required test name for delivery.
- Addressed: Wanted 3 maps to the last two rows, preserving the exact `$TOKEN` and `${API_KEY}` examples, the unchanged command and `false`. The intervening password-flag row protects existing whole-value redaction in an unrelated unquoted equals flag, not a new credential rule.
- Addressed: Wanted 4 maps to `Tests` and the existing full `go test ./...` requirement; acceptance exercises the actual scanner independently of Build's regression tests. The Request's Decisions and Not wanted constraints are retained in `Decisions` and the scope above. No requested behavior or settled example is omitted, conflicting or superseded.

## Tests
- Unquoted long header flags redact literal Authorization and API key credentials while preserving the flag and header: add scanner unit cases in `setup` reproducing the reported misses and asserting both return values exactly (regression)
- Quoted and unquoted short header flags redact literal credentials, preserving the original syntax and all three Authorization schemes: add scanner unit cases in `setup` for the supplied short flag examples and each Authorization scheme (regression)
- A whole environment reference in either supplied equals form returns the original command and false: add scanner unit cases in `setup` for both supplied references (unit)
- Unrelated unquoted colon-containing credential values and existing quoted long headers retain their behavior: keep `TestValidateCredentials` and the existing `TestInitCredentialLiteralHeaderEquals` cases (existing)
- The full Go suite passes without changing any configured checks: `go test ./...` and the configured project checks (existing)

## Feasibility
- Go 1.27.2, Node 24.21.0 and Cucumber 13.3.0 were available; the existing `TestValidateCredentials` and `TestInitCredentialLiteralHeaderEquals` passed (probe: exit 0, 75.4 s). The tools and acceptance runner are declared in `go.mod` and `.kogen/project.yaml`. The acceptance helper uses the repository's existing test-only Go overlay approach (evidence: features/steps/setup-cred-header-flag-equals__scan.js); command strings are JSON data, not executed or expanded.
- The generated implementation controls use scratch patches only (generation probe: exit 0, 0.1 s). The final observer is gofmt-clean and accepted all known-good rows with header arguments supplied separately; it rejected a control whose last environment-reference expectation alone was wrong (observer probe: good exit 0, bad exit 1, 22.0 s together). The bad control reaches the final classification check independently of the unimplemented flag forms.
- evidence: {"id":"equals-header-observer","kind":"observer","inputs":[".kogen/intents/setup-cred-unquoted-header-flag/acceptance.feature","setup/init_credentials.go"],"observers":["features/steps/setup-cred-unquoted-header-flag__scan.js","features/steps/setup-cred-unquoted-header-flag__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"set -eu; d=$(mktemp -d); trap 'rm -rf \"$d\"' EXIT; f=.kogen/intents/setup-cred-unquoted-header-flag/acceptance.feature; step=features/steps/setup-cred-unquoted-header-flag__scan.js; sed -e 's/--header=/-H /g' -e 's/-H=/-H /g' \"$f\" > \"$d/good.feature\"; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require \"$step\" --format message:/dev/null \"$d/good.feature\" > /dev/null","exit":0,"output":""},{"name":"bad","command":"set -eu; d=$(mktemp -d); trap 'rm -rf \"$d\"' EXIT; f=.kogen/intents/setup-cred-unquoted-header-flag/acceptance.feature; step=features/steps/setup-cred-unquoted-header-flag__scan.js; sed -e 's/--header=/-H /g' -e 's/-H=/-H /g' -e '/API_KEY}/s/, false,/, true,/' \"$f\" > \"$d/bad.feature\"; status=0; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require \"$step\" --format summary \"$d/bad.feature\" 2>&1) || status=$?; if [ \"$status\" -ne 1 ] || ! printf '%s\\n' \"$out\" | grep -Fq 'TestUnquotedHeaderFlagAcceptance$: got ['; then printf '%s\\n' \"$out\"; exit 2; fi; exit \"$status\"","exit":1,"output":""}]}
