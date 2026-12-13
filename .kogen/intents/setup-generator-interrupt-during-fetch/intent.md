# Keep interruption status during recipe fetch

Slug: setup-generator-interrupt-during-fetch
Model: not applicable — one fetch, decode and run sequence whose only new rule is mapping an interrupt to its signal code; no state worth modelling
Acceptance:
- .kogen/intents/setup-generator-interrupt-during-fetch/acceptance.feature
- features/steps/setup-generator-interrupt-during-fetch__generate.js

`generate.Generate` in `generate/generate.go` reports an interruption with its signal code only after the recipe is fetched. A SIGINT sent after a local HTTP handler accepted the GET but before it returned headers currently produces exit 1 and a `context canceled` error. After this change an interruption keeps its status through the request and the body read: SIGINT returns 130 and SIGTERM returns 143, both as the process exit status and as `exit` of the single JSON result, whose `path` is null, and no target directory is created. An interruption during command execution keeps returning the signal code as before. Ordinary HTTP failures (a non-200 status) and decoding failures (a body that is not JSON, a body cut short) still return exit 1 with their error naming the reason.

The acceptance steps are new and use local HTTP servers whose request events synchronize the signal; every step, hook and child process of the new step file runs without a time limit, each registration with its own `{ timeout: -1 }`. No other driver, scenario or check changes. Nothing is retired.

## Decisions
- An interruption during the request or the body read returns the interrupt's signal code (SIGINT 130, SIGTERM 143) as the returned exit, the process status and the JSON `exit`, with a null `path` and no created target directory; the JSON `error` is a string. (decision: D1, round 1) (evidence: generate/generate.go; cmd/kogen-setup/main.go) (source: request)
- A failed request or body decode is reported as the session's interrupt when the session has been interrupted; otherwise it keeps its existing error and exit 1. Command-stage interruption handling is not changed. (decision: D2, round 1) (evidence: generate/generate.go; cmd/kogen-setup/main.go) (source: request)
- Ordinary HTTP status failures and decoding failures (not JSON, body cut short) still return exit 1 and a null path, with errors naming the status or `decode`. (decision: D3, round 1) (evidence: generate/generate.go) (source: request)
- Acceptance drives the built kogen-setup generate subcommand against local HTTP servers: one withholds the response headers after accepting the request, one sends the headers and 32 MiB of leading whitespace of the body and then withholds the rest, so the client is provably inside the body read. The signal is sent only after the server's own event (request accepted, body part written, or the create command writing to a named pipe), never after a delay. (decision: D4, round 1) (evidence: features/steps/setup-honor-stack-menu-command-arrays__generate.js; features/steps/setup-generate-reads-stack-menu__menu.js; generate/generate.go) (assumption: Linux loopback socket buffers are far smaller than 32 MiB, so the server's writes can only finish once the client has read past the headers) (source: request)
- Every step and hook registration of the new step file passes `{ timeout: -1 }`, including all five asynchronous menu server Given steps, startup, waits and teardown; the child processes (go build, go test, kogen-setup, the helper reading the pipe) are spawned without time limits and with no kill timers. A scenario reads the step file and rejects any registration without its own `{ timeout: -1 }` and any other time limit. (decision: D5, round 1) (evidence: features/steps/setup-honor-stack-menu-command-arrays__generate.js) (source: request)
- The command stage keeps its behavior: a create command that has started, then SIGINT or SIGTERM, still returns 130 or 143. The offline Go tests of the generate, cmd and contract packages run in one scenario. (decision: D6, round 1) (evidence: generate/generate.go; cmd/kogen-setup/main.go) (source: request)
- No comment, fallback, option, setting or other behavior is added. (decision: D7, round 1) (source: request)

## Source comparison
- Request 1 (interruption status through request and body read, 130 and 143 in status and single JSON result, no output path or created directory): addressed by the four fetch-phase interruption scenarios.
- Request 2 (local HTTP controls for withheld headers and interrupted body synchronized by request events; ordinary HTTP and decoding failures still return 1): addressed by the withheld-header and body-withheld servers and by the status 500, not-JSON and cut-short scenarios.
- Request 3 (keep command-stage interruption behavior; run offline regression checks): addressed by the two create-command scenarios and the Go tests scenario.
- Request 4 (own `{ timeout: -1 }` on every new step and hook, including all five asynchronous menu server Given steps, startup, waits and teardown; child processes without time limits; unrelated drivers, scenarios and checks unchanged; prove every registration covered): addressed by the step file, which has exactly five menu server Given steps, and the final scenario that scans every registration. The Build 9c69a538 line numbers are not reproduced because the step file here is new.
- Decisions quoted by the request (stack.menu setup, modules before library, no AGENTS.md or GEMINI.md, no hard limits): no conflict; nothing here adds a limit.

## Tests
- Interruption while the response headers are withheld returns 130 or 143, a null path and no target directory: scenarios "SIGINT while the server withholds the response headers" and "SIGTERM while the server withholds the response headers" (scenario)
- Interruption while the response body is being read returns 130 or 143, a null path and no target directory: scenarios "SIGINT while the response body is being read" and "SIGTERM while the response body is being read" (scenario)
- A non-200 status, a body that is not JSON and a body cut short still return 1: the three scenarios "An HTTP error status still returns 1", "A body that is not JSON still returns 1" and "A body cut short by the server still returns 1" (regression)
- Interruption while the create command runs still returns 130 or 143: scenarios "SIGINT while the create command runs" and "SIGTERM while the create command runs" (regression)
- The offline regression checks still pass: scenario "The offline regression checks still pass" running the Go tests of generate, cmd/kogen-setup and contract (existing)
- Every registration of the new step file has its own timeout of -1 and no other time limit exists: scenario "Every registration of this feature's step file disables the runner deadline" (scenario)

## Feasibility
- evidence: {"id":"generate-interrupt-observer","kind":"observer","inputs":["features/steps/setup-generator-interrupt-during-fetch__generate.js"],"observers":["features/steps/setup-generator-interrupt-during-fetch__generate.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/setup-generator-interrupt-during-fetch__generate.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/setup-generator-interrupt-during-fetch__generate.js bad","exit":1,"output":"rejected\n"}]}
