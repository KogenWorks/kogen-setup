# Bound generate menu fetches with a 30s timeout

Slug: generate-gives-up-on-silent-menu
Model: not applicable — one fixed request deadline on HTTP menu fetches with no state machine
Acceptance:
- .kogen/intents/generate-gives-up-on-silent-menu/acceptance.feature
- features/steps/generate-gives-up-on-silent-menu__generate.js

`generate` currently fetches its menu in `generate/generate.go` using `http.NewRequestWithContext(s.Context(), ...)` and `http.DefaultClient.Do(req)` with no deadline, so an invocation such as `kogen-setup generate --menu http://127.0.0.1:<port>/generators/ ...` against a server that accepts a connection and never writes, or stops mid-body, blocks `generate` indefinitely.

Fetching the menu, and any file the menu points to, is bounded by one fixed duration of `30 * time.Second` in `generate/` for the whole fetch of one address (from sending the request through reading the response body), with no setting, flag or environment variable. When that time passes, `generate` stops, prints which address did not answer and after how long (both on stderr and in the JSON `error` field), exits non-zero with a null JSON `path`, and creates no target or app folder. A menu that answers in time behaves exactly as today, and signal interruption during fetch keeps returning its signal exit code. Tests use a local server and a short time the test injects; no test waits the real 30 seconds.

## Decisions
- Fetching the menu, and any file the menu points to, is bounded by one fixed time of 30 seconds in generate/ for the whole fetch of one address, with no setting, flag or environment variable. (decision: D1, round 1) (constraint: 30 seconds for the whole fetch of one address) (constraint: no setting, flag or environment variable) (evidence: generate/generate.go; cmd/kogen-setup/main.go) (assumption: generate/generate.go currently fetches only the stack menu JSON document; if another menu-referenced HTTP fetch is added inside generate, it uses the same 30-second bound.) (source: request)
- When the fetch time passes during either the response headers wait or the body read, generate stops, prints which address did not answer and after how long, exits non-zero (exit 1 with null path in JSON stdout and the error on stderr), and has created nothing. (decision: D2, round 1) (constraint: names the address and the time waited) (constraint: exits non-zero and creates nothing) (evidence: generate/generate.go; cmd/kogen-setup/main.go) (assumption: The exact error phrasing is up to the builder as long as it names the fetched address and the duration waited.) (source: request)
- A menu that answers in time behaves exactly as today, signal interruption during fetch keeps returning its signal exit code, and service readiness in generate/readiness.go keeps no elapsed cutoff. (decision: D3, round 1) (constraint: interruption during fetch keeps its signal exit code) (constraint: run_ready startup wait keeps no elapsed cutoff) (evidence: generate/generate.go; generate/readiness.go; generate/generate_test.go; generate/readiness_test.go) (source: request)
- Tests use a local server and a short time the test injects; acceptance injects 1s in a disposable overlay copy of generate/*.go and exercises the built kogen-setup generate binary, while Go tests in package generate inject a short duration directly. (decision: D4, round 1) (constraint: no test waits the real 30 seconds) (evidence: generate/generate.go; generate/generate_test.go; go.mod) (assumption: The acceptance overlay replaces the 30-second Go duration literal in non-test generate/*.go files so no invented exported symbol or setting is required.) (source: request)

## Source comparison
- Request Problem & Need (`kogen-setup generate --menu http://127.0.0.1:<port>/generators/ ...`, 30-second fixed bound in `generate/generate.go` for the whole fetch of one address; no setting, flag or environment variable; stops, prints address and time waited, exits non-zero, creates nothing; normal menu unchanged; tests inject a short time and never wait 30 seconds): addressed by D1-D4 and all three acceptance scenarios.
- Request Acceptance (exact scenario names "A silent menu is given up on", "A menu that stops part-way is given up on", "A menu that answers still works"): addressed verbatim in `acceptance.feature`.
- Principles and owner decisions (simpler is always better, no options/knobs, no AGENTS.md/GEMINI.md, stack.menu setup): preserved; no flag, setting, env var or extra abstraction is introduced.

## Tests
- A silent menu that accepts the connection and never writes is given up on after the fetch time, naming the address and time waited and creating nothing: scenario "A silent menu is given up on" and a Go regression test in `generate/` with an injected short timeout (scenario)
- A menu that sends headers and part of the body and then stops is given up on the same way: scenario "A menu that stops part-way is given up on" and a Go regression test in `generate/` with an injected short timeout (scenario)
- A menu that answers in time behaves as today: scenario "A menu that answers still works" and the existing `generate` and `cmd/kogen-setup` Go tests (existing)

## Feasibility
- evidence: {"id":"menu-timeout-observer","kind":"observer","inputs":["features/steps/generate-gives-up-on-silent-menu__generate.js"],"observers":["features/steps/generate-gives-up-on-silent-menu__generate.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/generate-gives-up-on-silent-menu__generate.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/generate-gives-up-on-silent-menu__generate.js bad","exit":1,"output":"rejected\n"}]}
