# Recognize env paths and chdir in replay discovery

Slug: setup-spec-env-path-and-chdir
Model: not applicable — driver recognition is a stateless Boolean decision over command text and tracked driver paths.
Acceptance:
- .kogen/intents/setup-spec-env-path-and-chdir/acceptance.feature
- features/steps/setup-spec-env-path-and-chdir__discovery.js
- features/steps/setup-spec-env-path-and-chdir__driver/discovery_test.go.txt

Fix `initRunsDriver(text string, drivers []string) bool` in `setup/init_spec.go` so Quint replay declarations are not missed when they use a path-qualified `env` or an `env` chdir option. Replace bare-only `env` recognition; no previously recognized form is retired. This is static discovery, not a change to replay execution or qualification: do not change directories, resolve a new driver path, or execute a declaration while recognizing it.

## Decisions
- Recognize the wrapper by `path.Base(command) == "env"`, including `/usr/bin/env`. (evidence: setup/init_spec.go) (source: request)
- Skip `-C DIR`, `--chdir DIR`, `--chdir=DIR`, and attached `-CDIR` before reading environment assignments and the wrapped command. A directory operand is not a driver invocation. (evidence: setup/init_spec.go) (source: request)
- Missing option arguments or a missing wrapped command return `false` cleanly without panicking. (source: request)
- Keep existing `env` options, `--` handling, assignment and driver matching rules, and the declared npm script or Makefile target invocation. (evidence: setup/init_spec.go; setup/init_spec_env_options_test.go; setup/init_spec_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. The chdir forms are existing command syntax, not new Kogen options. (source: request)
- Reusable modules inside a codebase come before extracting a library. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- No hard limits on time, size or tries anywhere in Kogen; only soft targets. (source: request)

## Source comparison
- Addressed — Wanted 1–2 and the four failures reported at `5668436`: the `qualified`, `short`, `long`, and `equals` rows of `acceptance.feature` preserve the exact commands and tracked driver path. The `attached` and `assigned` rows cover attached `-CDIR` and option processing before environment assignments. The scenario observes the committed declarations via the existing spec discovery entry point, not by running the replay commands.
- Addressed — Wanted 3–4: the `trailing`, `trailing-equals`, and `without-run` rows cover missing directory or wrapped command; these declarations must be absent from the exact replay list and discovery must complete normally. The Tests section requires focused `setup` unit regressions for the same parser cases.
- Addressed — README behavior, Not wanted, repository decisions, and protection: keep the existing discovery and qualification boundaries and existing coverage. Only the recognizer and its unit coverage need implementation changes; neither protected configuration file nor another Intent's files need edits. No requested behavior is omitted or in conflict.

## Tests
- Qualified `env` allows replay recognition: extend `TestInitRunsDriverEnvOptions` in `setup/init_spec_env_options_test.go` with the qualified invocation (unit)
- Chdir forms allow replay recognition before assignments and the wrapped command: extend `TestInitRunsDriverEnvOptions` with the separate short and long, equals long, attached short and assignment cases (unit)
- Missing option operands or a wrapped command do not match or panic: extend `TestInitRunsDriverEnvOptions` with the trailing forms and the directory-only forms (unit)
- Committed scripts and targets are discovered under their declared names and incomplete invocations are excluded: “Discover the replay commands declared in the committed tree” compares the exact replay list through `initDiscoverSpec` (scenario)
- Previously supported `env` syntax and replay recognition remain intact: keep the cases in `TestInitRunsDriverEnvOptions` and `TestInitRunsDriver` (existing)

## Feasibility
- The focused existing env-option test passed with Go 1.27.2; the host has Git 2.43.0 and the configured Node 24.21.0 (probe: exit 0, 9.8 s). The detached Go helper uses a test overlay and its own temporary Git fixture, and returns a JSON array of discovered command strings to the step. It does not call a model, npm, make, env or Node to execute the declarations.
- The control patches were generated from the current `setup/init_spec.go` in scratch (probe: exit 0, 0.1 s); Go helper formatting and JS syntax checks passed (probe: exit 0, 0.1 s).
- The final-byte observer accepted a fixture containing a real replay declaration and a non-replay declaration, and rejected the same expectation when the second fixture declaration was a replay too (probe: good exit 0, bad exit 1, 19.9 s combined).
- evidence: {"id":"discovery-observer","kind":"observer","inputs":["features/steps/setup-spec-env-path-and-chdir__driver/discovery_test.go.txt"],"observers":["features/steps/setup-spec-env-path-and-chdir__discovery.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/setup-spec-env-path-and-chdir__discovery.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/setup-spec-env-path-and-chdir__discovery.js bad","exit":1,"output":"rejected\n"}]}
