# Redact credentials in quoted header flags

Slug: setup-cred-header-flag-equals
Model: not applicable — classification and redaction are stateless transformations of a command string.
Acceptance:
- .kogen/intents/setup-cred-header-flag-equals/acceptance.feature
- features/steps/setup-cred-header-flag-equals__scan.js
- features/steps/setup-cred-header-flag-equals__driver/observe_test.go.txt

In `setup/init_credentials.go`, `initCredentialLiteral(command string) (string, bool)` must recognize credential headers in `--flag="Header: value"` and `--flag='Header: value'`, not only in a separate header argument. For a literal credential, return the command with only the secret replaced by `***` and `true`. Preserve the flag, `=`, header name, `:`, spacing before the credential, `Basic`, `Token`, or `Bearer` scheme when present, surrounding quotes, and the rest of the command. An environment-variable reference (`$NAME` or `${NAME}`) in the credential position is not a literal in either quote form; a non-secret header such as `--header="Accept: application/json"` is not a credential. For the supplied commands in those two categories, return the original command and `false`.

This replaces the missed classification of equals-form quoted headers, not the existing behavior for separately supplied headers or other credential forms. Keep Init's existing consumers and diagnostics unchanged apart from the corrected scanner result (evidence: setup/init.go; setup/init_credentials.go; setup/init_credentials_test.go). No new comments, fallbacks, options, or behavior beyond this fix. The `setup` regression cases for `--header=...` and the existing suite must pass under `go test ./...`; keep the configured checks unchanged (evidence: .kogen/project.yaml).

## Decisions
- Both quote forms are covered, and only the credential is replaced; preserve the flag name, header name, auth scheme and quotes (source: request)
- Environment variable values are not flagged as literal credentials, including the single-quoted reference in the request; non-secret header flags remain unflagged (source: request)
- Keep the existing credential-header and environment-reference conventions, including the `***` marker (evidence: setup/init_credentials.go; setup/init_credentials_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above (source: request)
- Reusable modules inside a codebase come before extracting a library; no library extraction is needed (source: request)
- No AGENTS.md or GEMINI.md files (source: request)
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins; no other component calls a provider API or reads a provider API key (source: request)
- Setup generates any stack that stack.menu covers and learns what to run from stack.menu; there is no separate starter product (source: request)
- The Shaper's local overlay names `TestHeaderFlagEqualsAcceptance` and `header_flag_equals_acceptance_test.go` are private to the shipped acceptance observer; they are not required product symbols or names for Build's unit tests (evidence: features/steps/setup-proxy-auth-header-scheme__scan.js) (assumption: The cited observer demonstrates the overlay pattern for a different feature but does not establish these specific names for this feature.) (source: request)

## Source comparison
- Addressed: the Request problem report writes the reproductions as ``initCredentialLiteral(\`…\`)`` calls. The scanner contract above and the four literal rows of `acceptance.feature` cover Wanted 1 and both reported misses on `078b493`: `--header`, a second long flag name, both quote styles, both named credential headers, and `Bearer`, `Basic`, and `Token`.
- Addressed: Wanted 2 and 3 map to the final three feature rows; both exact reference spellings and the `Accept` counterexample assert an unchanged command and `false`.
- Addressed: Wanted 4 maps to `Tests` and the existing full Go suite; the owned acceptance driver independently calls the real scanner rather than depending on Build's new unit coverage. The requested Decisions and Not wanted constraints remain in this contract. No requested behavior or settled non-secret example is omitted, conflicting, or superseded.

## Tests
- Equals-form literal header credentials are detected and only the credential is redacted in both quote forms, preserving all three auth schemes: add `setup` scanner unit coverage reproducing the reported misses and asserting exact redacted output and detection for the literal cases (regression)
- Equals-form environment references are unchanged and unflagged: add unit coverage for both supplied reference spellings and quote forms (unit)
- Equals-form non-secret headers are unchanged and unflagged: add unit coverage for the supplied non-secret header (unit)

## Feasibility
- Go 1.27.2 is available and the existing authorization test passes on this checkout (exit 0). Acceptance uses the configured Node/Cucumber tools and a test-only Go overlay with a single named observer test; command text is passed as JSON and is never executed.
- The final observer accepts the known-good separate-argument header examples on the unchanged scanner (exit 0) and rejects a control that changes only the last non-secret header's expected classification (exit 1). The late-row mismatch is reached independently of the missing equals-form feature. The overlay helper is gofmt-clean. The controls file was generated in scratch as a correct patch and seven wrong overlays; the first generation aborted on a no-op mutant and retained no artifact.
- evidence: {"id":"header-observer","kind":"observer","inputs":[".kogen/intents/setup-cred-header-flag-equals/acceptance.feature"],"observers":["features/steps/setup-cred-header-flag-equals__scan.js","features/steps/setup-cred-header-flag-equals__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"set -eu; d=$(mktemp -d); trap 'rm -rf \"$d\"' EXIT; sed -e 's/--header=/-H /g' -e 's/--flag=/-H /g' .kogen/intents/setup-cred-header-flag-equals/acceptance.feature > \"$d/control.feature\"; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require features/steps/setup-cred-header-flag-equals__scan.js --format message:/dev/null \"$d/control.feature\" > /dev/null","exit":0,"output":""},{"name":"bad","command":"set -eu; d=$(mktemp -d); trap 'rm -rf \"$d\"' EXIT; sed -e 's/--header=/-H /g' -e 's/--flag=/-H /g' -e '/Accept: application\\/json/s/, false,/, true,/' .kogen/intents/setup-cred-header-flag-equals/acceptance.feature > \"$d/control.feature\"; NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require features/steps/setup-cred-header-flag-equals__scan.js --format message:/dev/null \"$d/control.feature\" > /dev/null","exit":1,"output":""}]}
