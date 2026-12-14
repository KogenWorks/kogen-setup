# Preserve shell parentheses in credential checks

Slug: setup-credentials-split-subshell-parens
Model: not applicable — credential detection transforms one string without state transitions.
Acceptance:
- .kogen/intents/setup-credentials-split-subshell-parens/acceptance.feature
- features/steps/setup-credentials-split-subshell-parens__detect.js
- features/steps/setup-credentials-split-subshell-parens__driver/observe_test.go.txt

Fix `initCredentialLiteral(command string) (string, bool)` at the reported `setup/init_credentials.go:36,60`. Unquoted shell parentheses delimit words in subshells `(...)` and command substitutions `$(...)`. If there is no credential literal, including when there are only environment references, return `(command, false)`. For a hardcoded credential, return the redacted command with `matched=true`: replace the entire literal with `***`, retaining the shell parentheses, quote delimiters and the rest of the command. Parentheses inside quoted values remain part of the same word and are removed along with the rest of the literal on redaction. This replaces the behavior that treats the terminating `)` as part of the credential value. No comments, no fallbacks, no options, nothing beyond the outcomes above.

## Decisions
- Treat both unquoted shell parentheses as word boundaries without splitting quoted values or changing the existing handling of escapes. (evidence: setup/init_credentials.go) (source: request)
- Keep the existing credential recognition and redaction behavior outside these shell word boundaries; do not broaden the change to other shell parsing rules or change callers. (evidence: setup/init_credentials.go; setup/init.go) (source: request)
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. (source: request)
- No hard limits on time, size or tries anywhere in Kogen; only soft targets. (source: request)
- Reusable modules inside a codebase come before extracting a library. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)

- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)

## Source comparison
- Addressed: Wanted 1 and both supplied environment-reference reproductions are the first scenario in `acceptance.feature`; it checks the exact original strings and `false`. The Intent replaces the reported false positives caused by the closing parenthesis entering the value.
- Addressed: Wanted 2 and the subshell literal reproduction are in the second scenario, alongside the requested command-substitution literal. An attached assignment in that scenario distinguishes recognizing both boundaries from recognizing only the closing boundary. The expected strings keep the closing parenthesis and return `true`, superseding the reported truncation.
- Addressed: Wanted 3 is in the third scenario with the supplied double-quoted value and its single-quoted counterpart. It expects full redaction of the value with the quotes intact.
- Addressed: Wanted 4 and AT1 are in Tests; the new package tests cover the requested cases and existing checks retain their scope. The request's four Decisions and its Not wanted constraints are carried above. No requested behavior or example is omitted; there is no protected-path conflict, since the behavior and unit tests can change in `setup/` without editing the acceptance baseline or configuration.

## Tests
- Environment references in subshells and command substitutions remain unchanged and return false: add named table-driven cases to a new `TestInitCredentialLiteralParens` in `setup/init_credentials_test.go` (regression)
- Literal redaction in subshells and command substitutions preserves surrounding shell parentheses and returns true: cover the literal cases including the attached assignment in `TestInitCredentialLiteralParens` (regression)
- Quoted values containing parentheses redact whole and keep their quotes: cover both quoting forms in `TestInitCredentialLiteralParens` (unit)
- Existing credential validation and Authorization parsing remain unchanged: `TestValidateCredentials` and `TestInitCredentialLiteralAuthorization` in `setup/init_credentials_test.go` (existing)

## Feasibility
- Go 1.27.2, Node 24.21.0 and Cucumber 13.3.0 ran in scratch; both existing credential tests passed (exit 0, 40.2 s). The acceptance helper uses the Go test overlay to call the real package function without adding a production entry point. Its input is a JSON array of synthetic command strings that are never executed; its output is an ordered JSON array of objects with string `output` and Boolean `matched`.
- The implementation control patches were generated in scratch (exit 0, under 0.1 s). They use a correct scratch overlay and independently challenge reference recognition, retention of the closing parenthesis, recognition of the opening boundary and grouping of quoted values. The separate observer controls exercise the unchanged quoted scenario with both the correct expectations and altered redaction expectations, so missing-feature failures cannot mask the observer check. The good fixture passed (exit 0, 21.9 s); the altered fixture was rejected by the result assertion (exit 1, 18.0 s).
- evidence: {"id":"parens-observer","kind":"observer","inputs":[".kogen/intents/setup-credentials-split-subshell-parens/acceptance.feature","setup/init_credentials.go"],"observers":["features/steps/setup-credentials-split-subshell-parens__detect.js","features/steps/setup-credentials-split-subshell-parens__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"feature=.kogen/intents/setup-credentials-split-subshell-parens/acceptance.feature; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require features/steps/setup-credentials-split-subshell-parens__detect.js --format summary --name '^Quoted parentheses stay inside the redacted value$' \"$feature\" 2>&1); status=$?; if [ \"$status\" -ne 0 ]; then printf '%s\\n' \"$out\"; else printf '%s\\n' \"$out\" | grep -E '^[0-9]+ (scenarios?|steps?) '; fi; exit \"$status\"","exit":0,"output":"1 scenario (1 passed)\n1 step (1 passed)\n"},{"name":"bad","command":"feature=.kogen/intents/setup-credentials-split-subshell-parens/acceptance.feature; tmp=$(mktemp -d) || exit 2; trap 'rm -rf \"$tmp\"' EXIT; sed 's/\\*\\*\\*/wrong/g' \"$feature\" > \"$tmp/bad.feature\" || exit 2; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require features/steps/setup-credentials-split-subshell-parens__detect.js --format summary --name '^Quoted parentheses stay inside the redacted value$' \"$tmp/bad.feature\" 2>&1); status=$?; if [ \"$status\" -ne 1 ] || ! printf '%s\\n' \"$out\" | grep -Fq 'TestSetupCredentialParensAcceptance: got ['; then printf '%s\\n' \"$out\"; exit 2; fi; printf '%s\\n' \"$out\" | grep -E '^[0-9]+ (scenarios?|steps?) '; exit \"$status\"","exit":1,"output":"1 scenario (1 failed)\n1 step (1 failed)\n"}]}
