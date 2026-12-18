# Remove OpenCode Go initialization route

Slug: setup-opencode-go-route-removed
Model: not applicable — removing an obsolete provider branch and its test and qualification entries introduces no new state or transitions
Acceptance:
- .kogen/intents/setup-opencode-go-route-removed/acceptance.feature
- features/steps/setup-opencode-go-route-removed__route.js

Remove the obsolete OpenCode Go initialization route handling from `kogen-setup` without adding comments, fallbacks, options, or unrelated changes.

What changes:
- In `setup/init_route.go`, remove the OpenCode Go-specific effort branch in `initRoute.models()` so non-ChatGPT key-based routes use `medium` effort for `build` and `high` effort for `shape` and `review`.
- In `setup/init_route_test.go`, remove the OpenCode Go case, its `provider.Lookup("opencode-go")` catalog lookup, and its HTTP server branch from `TestInitSelectedRoutePersistsModelsAndTracksThem` while keeping the existing Claude Code case and its expectations unchanged.
- In `features/steps/provider-init-qualify.js`, qualify only the ChatGPT (`chatgpt`), SuperGrok (`supergrok`), Anthropic (`anthropic`), and Claude Code (`claude-code`) routes, removing `opencode-go`. If the synthetic Claude Code stub in `features/steps/provider-init.js` or `features/steps/provider-init-driver.go.txt` fails the pinned `kogen-executor` runtime size check when running `node features/steps/provider-init-qualify.js`, align the synthetic fixture stub with `setup/init_route_test.go` so qualification prints `qualified` for all four supported routes.

What stays:
- The four supported routes (ChatGPT, SuperGrok, Anthropic, and Claude Code) and their existing initialization behavior remain unchanged.
- No existing protected check is weakened or removed.

## Decisions
- Remove the OpenCode Go effort special case in setup/init_route.go so non-ChatGPT key-based routes use medium effort for build and high effort for shape and review, preserving ChatGPT, SuperGrok, Anthropic and Claude Code route behavior. (decision: D1, round 1) (evidence: setup/init_route.go) (source: request)
- Remove the OpenCode Go test case and provider catalog lookup from TestInitSelectedRoutePersistsModelsAndTracksThem in setup/init_route_test.go while keeping the Claude Code case and its expectations unchanged. (decision: D2, round 1) (evidence: setup/init_route_test.go) (source: request)
- Update features/steps/provider-init-qualify.js to qualify only chatgpt, supergrok, anthropic and claude-code, and update the synthetic Claude Code stub in features/steps/provider-init.js or features/steps/provider-init-driver.go.txt if needed so node features/steps/provider-init-qualify.js prints qualified under the pinned kogen-executor runtime size check. (decision: D3, round 1) (evidence: features/steps/provider-init-qualify.js; features/steps/provider-init.js; features/steps/provider-init-driver.go.txt; setup/init_route_test.go; go.mod) (assumption: Running node features/steps/provider-init-qualify.js in this read-only session failed on claude-code because features/steps/provider-init.js writes a 1345-byte stub while pinned kogen-executor expects the platform RuntimeSize (319598464 bytes on this host); Build may align the synthetic fixture stub with setup/init_route_test.go so qualification passes for all four supported routes.) (source: request)
- Defer controls.json rather than overlaying existing step files under features/steps/, and keep features/steps/provider-init-qualify.js and features/steps/provider-init.js out of this Intent's Acceptance list so Build can perform the authorized edits without violating protection or control boundaries. (decision: D4, round 1) (constraint: do not overlay features/steps/provider-init-qualify.js or features/steps/provider-init.js in controls.json) (constraint: do not list existing k-init-provider step files under Acceptance) (evidence: .kogen/project.yaml; .kogen/intents/k-init-provider/intent.md) (source: request)

## Source comparison
- Addressed: remove the OpenCode Go-specific effort branch in `setup/init_route.go` so key-based routes use `medium` for `build` and `high` for `shape` and `review`, verified by Scenario 1 checking `setup/init_route.go` for `opencode` and running a focused `initRoute.models()` effort test (while the configured `go-test` check runs `go test ./...`, covering `go test ./setup/...`).
- Addressed: remove the OpenCode Go case and provider catalog lookup in `setup/init_route_test.go`, keeping the existing Claude Code case and expectations unchanged, verified by Scenario 2 checking `setup/init_route_test.go` for `opencode` and `OpenCode Go` and running `go test ./setup/ -run TestInitSelectedRoutePersistsModelsAndTracksThem` (invoked with `-v` and `-count=1` to verify the named test ran and passed).
- Addressed: qualify only ChatGPT, SuperGrok, Anthropic, and Claude Code in `features/steps/provider-init-qualify.js`, verified by Scenario 3 checking `features/steps/provider-init-qualify.js` for `opencode`, asserting all four routes are qualified, and running `node features/steps/provider-init-qualify.js` to observe `qualified`.
- Addressed: exact three Scenario names copied verbatim into `acceptance.feature`; existing four supported routes and their behavior preserved; no comments, fallbacks, options, or unrelated changes added; no protected checks weakened or removed.
- Addressed: no Shape control overlays existing `features/steps/provider-init-qualify.js` or `features/steps/provider-init.js` (`controls.json` is deferred and Build performs the authorized changes).
- Superseded: earlier absolute host-path commands (`grep -n "opencode" /home/lanes/work.noindex/loops/kogen-setup/setup/init_route.go`, `grep -n "opencode\|OpenCode Go" /home/lanes/work.noindex/loops/kogen-setup/setup/init_route_test.go`, `grep -n "opencode" /home/lanes/work.noindex/loops/kogen-setup/features/steps/provider-init-qualify.js`) and instructions to apply code during Shape are replaced with repository-relative paths and normal Build execution.

## Tests
- Non-ChatGPT key-based routes use medium effort for build and high effort for shape and review without an OpenCode Go branch: focused `initRoute.models()` effort scenario on `setup/init_route.go` plus configured `go-test` check covering `go test ./setup/...` (scenario)
- Route persistence test covers Claude Code without OpenCode Go: update `TestInitSelectedRoutePersistsModelsAndTracksThem` in `setup/init_route_test.go` to remove the OpenCode Go case and catalog lookup while keeping the Claude Code case and expectations (integration)
- Provider initialization qualification covers only ChatGPT, SuperGrok, Anthropic, and Claude Code: update `features/steps/provider-init-qualify.js` and run `node features/steps/provider-init-qualify.js` (scenario)
- Existing setup, contract, formatting, compilation, and vet checks remain green: configured `format`, `compile`, `vet`, and `go-test` checks (existing)

## Feasibility
- Read `setup/init_route.go`, `setup/init_route_test.go`, `features/steps/provider-init-qualify.js`, `features/steps/provider-init.js`, `features/steps/provider-init-driver.go.txt`, `.kogen/project.yaml`, `.kogen/intents/k-init-provider/intent.md`, and `go.mod`. Confirmed `opencode` appears outside `.kogen/intents/` only in `setup/init_route.go`, `setup/init_route_test.go`, and `features/steps/provider-init-qualify.js`.
- Observed in this read-only session: a focused `initRoute.models()` effort test in a temporary copy failed on `opencode-go` returning `"default"` in 3.5s (replacing `go test ./setup/...` in Scenario 1 which exceeded the 120s acceptance limit); `go test -v ./setup/ -run '^TestInitSelectedRoutePersistsModelsAndTracksThem$'` passed in 28.6s with both `claude-code` and `opencode-go` subtests; `node features/steps/provider-init-qualify.js` failed on `claude-code` because `features/steps/provider-init.js` writes a 1345-byte synthetic `claude` stub while pinned `kogen-executor` checks `claudecode.RuntimeSize()` (319598464 bytes on this host).
- Controls are deferred because `features/steps/provider-init-qualify.js` is an implementation target of Scenario 3 and `controls.json` cannot overlay existing step files under `features/steps/`.
- evidence: {"id":"route-observer","kind":"observer","inputs":["features/steps/setup-opencode-go-route-removed__route.js"],"observers":["features/steps/setup-opencode-go-route-removed__route.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/setup-opencode-go-route-removed__route.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/setup-opencode-go-route-removed__route.js bad","exit":1,"output":"rejected\n"}]}
