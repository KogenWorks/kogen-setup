Feature: Exclude Elixir inline evaluation from replay discovery
  This feature covers the attached value form `mix run --eval=...`, where the ellipsis stands for the inline expression.
  The reported reproduction on `4065152e` (`go test -v -run TestReproElixirEvalDriver .` in `setup/`)
  showed false positives with `drivers = ["spec/replay.exs"]`. In the recognizer, `mix run` maps to `command = "elixir"`.

  Scenario: Distinguish Elixir eval options from tracked script execution
    Given setup-replay-ignore-elixir-eval: the only tracked driver is "spec/replay.exs"
    Then setup-replay-ignore-elixir-eval: the replay recognizer returns the listed results:
      | command                                       | recognized |
      | mix run -e spec/replay.exs                     | false      |
      | mix run --eval spec/replay.exs                 | false      |
      | mix run --eval=spec/replay.exs spec/replay.exs  | false      |
      | mix run --no-halt -e spec/replay.exs           | false      |
      | elixir -e spec/replay.exs                      | false      |
      | elixir --eval spec/replay.exs                  | false      |
      | elixir --eval=spec/replay.exs spec/replay.exs   | false      |
      | mix run spec/replay.exs                        | true       |
      | mix run --no-halt spec/replay.exs               | true       |
      | elixir spec/replay.exs                         | true       |
