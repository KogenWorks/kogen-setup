# Redact curl user passwords in init records

Slug: setup-redact-curl-user-flags
Model: not applicable — credential redaction is a stateless string transformation.
Acceptance:
- .kogen/intents/setup-redact-curl-user-flags/acceptance.feature
- features/steps/setup-redact-curl-user-flags__scan.js
- features/steps/setup-redact-curl-user-flags__driver/observe_test.go.txt

Fix `initCredentialLiteral(command string) (string, bool)` in `setup/init_credentials.go`. The reported `TestReproCred` on `main` (`eae1079`) found `false` and unredacted passwords in all five reproducing commands. In curl commands, recognize separate values for `-u`, `--user`, `-U`, and `--proxy-user`, attached values for `-u` and `-U`, and equals values for `--user` and `--proxy-user`. Mask the entire literal password after the first colon with `***`, preserving the username, colon, flag syntax, shell quoting, and surrounding text. Return `true` when a literal is masked. Leave whole `$PASS` and `${PASS}` password references and user flags without `:password` unchanged; return the original command and `false` if there is no other literal. Do not treat other programs’ short options as curl credentials. Leave other credential redaction, callers, and configuration unchanged.

## Decisions
- Every model call in every Kogen component goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. This fix makes no model calls. (source: request)
- Reusable modules inside a codebase come before extracting a library. No library extraction is needed. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)
- Keep the existing redaction marker and detection contract for other credential forms. (evidence: setup/init_credentials.go; setup/init_credentials_test.go) (source: request)

## Source comparison
- Addressed: the Request's five reproducing commands and Wanted 1's separate, attached, and equals basic and proxy forms are literal rows in `acceptance.feature`. Each row observes the exact returned command and detection flag. The only superseded behavior is the failure to mask the curl option passwords.
- Addressed: Wanted 2's two environment-reference spellings and passwordless options have unchanged-result rows in `acceptance.feature`. The non-curl and URL rows guard against changing unrelated short-option and existing URL behavior.
- Addressed: Wanted 3 is mapped to focused Go unit coverage below, independently of the protected acceptance observer. The Request's Decisions and Not wanted constraints are retained above. The implementation and its unit coverage are in `setup/`, not in protected acceptance artifacts or configuration. Nothing requested is omitted or conflicts with the contract.

## Tests
- Mask literal basic and proxy passwords and preserve shell syntax: add focused Go unit coverage in `setup/` that checks both scanner return values for the five reproductions and the separate, attached, and equals forms (regression)
- Preserve whole environment references and passwordless values without reporting a literal: cover both scanner return values in focused Go unit coverage in `setup/` (unit)
- Preserve unrelated short options: assert unchanged scanner output for the non-curl case (unit)
- Preserve established URL and credential redaction: retain `TestInitCredentialLiteralEmptyUsernameURL` and `TestValidateCredentials` (existing)

## Feasibility
- Go 1.27.2, Node 24.21.0 and Cucumber 13.3.0 ran locally; existing credential tests passed (probe 1: exit 0, 51.2 s). The protected Go test overlay calls the real scanner and emits ordered result tuples. Commands are synthetic strings; no curl process runs or environment credentials are read.
- The observer accepts the unchanged cases, including real URL redaction (good probe: exit 0, 19.1 s), and rejects a deliberately wrong expected result on the final row (bad probe: exit 1, 21.2 s). The generated correct and wrong patches passed applicability checks (controls generator: exit 0, 0.1 s).
- evidence: {"id":"curl-user-observer","kind":"observer","inputs":[".kogen/intents/setup-redact-curl-user-flags/acceptance.feature","setup/init_credentials.go"],"observers":["features/steps/setup-redact-curl-user-flags__scan.js","features/steps/setup-redact-curl-user-flags__driver/observe_test.go.txt"],"checks":[{"name":"good","command":"feature=.kogen/intents/setup-redact-curl-user-flags/acceptance.feature; tmp=$(mktemp -d) || exit 2; trap 'rm -rf \"$tmp\"' EXIT; sed '/^      | curl .*| true  |$/d' \"$feature\" > \"$tmp/control.feature\" || exit 2; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require features/steps/setup-redact-curl-user-flags__scan.js --format summary \"$tmp/control.feature\" 2>&1); status=$?; if [ \"$status\" -ne 0 ]; then printf '%s\\n' \"$out\"; exit \"$status\"; fi; printf '%s\\n' \"$out\" | grep -E '^[0-9]+ (scenarios?|steps?) '","exit":0,"output":"1 scenario (1 passed)\n1 step (1 passed)\n"},{"name":"bad","command":"feature=.kogen/intents/setup-redact-curl-user-flags/acceptance.feature; tmp=$(mktemp -d) || exit 2; trap 'rm -rf \"$tmp\"' EXIT; sed -e '/^      | curl .*| true  |$/d' -e 's/redis:\\/\\/:\\*\\*\\*@/redis:\\/\\/:WRONG@/' \"$feature\" > \"$tmp/control.feature\" || exit 2; out=$(NODE_PATH=\"$KOGEN_CUCUMBER\" \"$KOGEN_NODE\" \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" --strict --require features/steps/setup-redact-curl-user-flags__scan.js --format summary \"$tmp/control.feature\" 2>&1); status=$?; if [ \"$status\" -ne 1 ] || ! printf '%s\\n' \"$out\" | grep -Fq 'redis-cli -u redis://:s3cr3tPass@localhost:6379 PING: got [\"redis-cli -u redis://:***@localhost:6379 PING\",true], want [\"redis-cli -u redis://:WRONG@localhost:6379 PING\",true]'; then printf '%s\\n' \"$out\"; exit 2; fi; printf '%s\\n' \"$out\" | grep -E '^[0-9]+ (scenarios?|steps?) '; exit \"$status\"","exit":1,"output":"1 scenario (1 failed)\n1 step (1 failed)\n"}]}
