# Detect URL passwords with an empty username

Slug: setup-cred-empty-username-url
Model: not applicable — detection and redaction transform a single string without state transitions.
Acceptance:
- .kogen/intents/setup-cred-empty-username-url/acceptance.feature
- features/steps/setup-cred-empty-username-url__scan.js
- features/steps/setup-cred-empty-username-url__driver/observe_test.go.txt
- features/steps/setup-cred-empty-username-url__driver/main.go.txt

Fix `initCredentialLiteral(command string) (string, bool)` in `setup/init_credentials.go`. A URL with a password but no username currently escapes detection. For a literal password in that position, return the command with only the password replaced by `***`, and `found=true`. Preserve the empty username, colon, `@`, and all other command text. If that password is only an environment variable reference and the command contains no other credential literal, return the command unchanged and `found=false`. Keep existing credential handling and checks. No comments, no fallbacks, no options, nothing beyond the requested outcomes.

## Decisions
- Empty usernames do not change URL password detection or masking; the same return contract applies to the Redis and HTTPS examples. Keep existing environment-reference handling when the username is empty. (evidence: setup/init_credentials.go) (source: request)
- The function is the observed entry point. Acceptance passes each command as text without executing it or expanding variables, calls the scanner in the real `setup` package, and compares the exact returned text and flag in that order. (evidence: setup/init_credentials.go; setup/init_credentials_test.go; .kogen/project.yaml) (source: request)
- [all components] Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. Reason: kogen-doctor was built calling OpenAI's API with a key and cannot run on any host. Decided by Almir in chat on 9 Dec 2026, restated 11 Dec 2026. (source: request)
- [all repositories] Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- [kogen] No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)
- [kogen-setup] Setup generates any stack that stack.menu covers, and learns what to run from stack.menu. There is no separate "starter" product. Decided by Almir in chat on 10 Dec 2026. (source: request)

## Source comparison
- Superseded — The Request's reported behavior on `2b6317f` (`go test -v -run TestReproEmptyUserCredentialURL ./setup`) was to return the original command and `found=false` for the Redis literal because `credentialURL` required a username. Wanted 1 replaces this; “Redact a Redis URL password with no username” preserves the exact reproducer and checks the new return pair. The historical test command is evidence, not a required test name for Build.
- Addressed — Wanted 2 is covered by “Redact an HTTPS URL password with no username,” which preserves the exact HTTPS command and its expected pair. Wanted 3 is covered by “Leave a URL environment reference alone,” which preserves the exact Redis reference command and verifies it stays unchanged with `found=false`.
- Addressed — Wanted 4 keeps `go test ./...` passing and leaves the configured checks in force. The Decisions above carry the Request's repository decisions unchanged. The scanner and its Go regression tests are outside the protected baseline; no protected configuration change or out-of-scope work is required. No requested outcome is omitted or conflicting.

## Tests
- Literal passwords in Redis and HTTPS URLs with no username are masked without changing surrounding text and are reported as found: table-driven cases in `setup/init_credentials_test.go` for the two literal examples (regression)
- An environment reference alone in the URL password position leaves the command unchanged and does not count as found: a case in the same Go test (unit)
- Each supplied example produces its specified return pair through `initCredentialLiteral`: three scenarios in `acceptance.feature`, using synthetic command strings and an acceptance-only Go driver (scenario)
- Existing behavior, including redaction when a URL contains a username, still passes: `go test ./...`, including `TestValidateCredentials` in `setup/init_credentials_test.go` (existing)

## Feasibility
- `go test ./...` passed on the unchanged tree with Go 1.27.2 (exit 0, 76.4 s). The scratch control generator produced the correct and wrong overlay patches (exit 0, 0.1 s).
- The initial test overlay reached the scanner but readiness could not verify the named harness test. The final driver instead builds a standalone acceptance binary with a temporary package shim and observes the scanner's return pair on stdout. No Build-authored tests are invoked.
- Final-byte observer checks isolate the environment-reference scenario from the missing literal handling. The binding accepted the original expectation (exit 0, 31.2 s) and rejected the deliberately flipped flag with the exact returned tuple (exit 1, 52.1 s).
- The final binding, loaded through the configured steps glob on the unchanged tree, observed the Redis literal's unredacted text and false flag; it reported an assertion mismatch, not a driver failure (exit 1, 50.8 s).
- evidence: {"id":"url-scanner-observer","kind":"observer","inputs":[".kogen/intents/setup-cred-empty-username-url/acceptance.feature","setup/init_credentials.go"],"observers":["features/steps/setup-cred-empty-username-url__scan.js","features/steps/setup-cred-empty-username-url__driver/observe_test.go.txt","features/steps/setup-cred-empty-username-url__driver/main.go.txt"],"checks":[{"name":"good","command":"feature=.kogen/intents/setup-cred-empty-username-url/acceptance.feature; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require features/steps/setup-cred-empty-username-url__scan.js --format summary --name '^Leave a URL environment reference alone$' \"$feature\" 2>&1); status=$?; if [ \"$status\" -ne 0 ]; then printf '%s\\n' \"$out\"; else printf '%s\\n' \"$out\" | grep -E '^[0-9]+ (scenarios?|steps?) '; fi; exit \"$status\"","exit":0,"output":"1 scenario (1 passed)\n1 step (1 passed)\n"},{"name":"bad","command":"feature=.kogen/intents/setup-cred-empty-username-url/acceptance.feature; tmp=$(mktemp -d) || exit 2; trap 'rm -rf \"$tmp\"' EXIT; bad=\"$tmp/bad.feature\"; sed 's/PING\", false)/PING\", true)/' \"$feature\" > \"$bad\" || exit 2; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require features/steps/setup-cred-empty-username-url__scan.js --format summary --name '^Leave a URL environment reference alone$' \"$bad\" 2>&1); status=$?; if [ \"$status\" -ne 1 ] || ! printf '%s\\n' \"$out\" | grep -Fq 'got [\"redis-cli -u redis://:$REDIS_PASS@localhost:6379 PING\",false], want [\"redis-cli -u redis://:$REDIS_PASS@localhost:6379 PING\",true]'; then printf '%s\\n' \"$out\"; exit 2; fi; printf '%s\\n' \"$out\" | grep -E '^[0-9]+ (scenarios?|steps?) '; exit \"$status\"","exit":1,"output":"1 scenario (1 failed)\n1 step (1 failed)\n"}]}
