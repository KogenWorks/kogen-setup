Feature: Recognize env options before replay drivers
  This feature checks which package scripts and Makefile recipes Init discovers as replay commands in committed project files.

  The request's pre-fix report (`go test -v -run TestReproSpecEnvFlags ./setup`) used `drivers := []string{"spec/replay.js", "spec/replay.py"}`:
  `cmd="env -u NODE_OPTIONS node spec/replay.js" -> false`
  `cmd="env -i python3 spec/replay.py" -> false`
  `cmd="env -- node spec/replay.js" -> false`

  At the matcher boundary, the first four fixtures exercise these calls, each of which must return `true`:
  `initRunsDriver("env -u NODE_OPTIONS node spec/replay.js", []string{"spec/replay.js"})`
  `initRunsDriver("env -i python3 spec/replay.py", []string{"spec/replay.py"})`
  `initRunsDriver("env --unset NODE_OPTIONS -- node spec/replay.js", []string{"spec/replay.js"})`
  `initRunsDriver("env --unset=NODE_OPTIONS --ignore-environment node spec/replay.js", []string{"spec/replay.js"})`

  Scenario: Discover replay behind env options
    When setup-spec-driver-env-options: Init discovers replay commands in these committed fixtures:
      | source | command                                                           | tracked                      | replay         |
      | npm    | env -u NODE_OPTIONS node spec/replay.js                           | spec/replay.js               | npm run replay |
      | make   | env -i python3 spec/replay.py                                      | spec/replay.py               | make replay    |
      | make   | env --unset NODE_OPTIONS -- node spec/replay.js                   | spec/replay.js               | make replay    |
      | npm    | env --unset=NODE_OPTIONS --ignore-environment node spec/replay.js | spec/replay.js               | npm run replay |
      | npm    | env -- node spec/replay.js                                        | spec/replay.js spec/replay.py | npm run replay |
      | npm    | env -u NODE_OPTIONS node -e "1"                                  | spec/replay.js               | none           |
    Then setup-spec-driver-env-options: each fixture has exactly its expected replay commands
