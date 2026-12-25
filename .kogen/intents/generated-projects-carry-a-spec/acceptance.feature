Feature: Generated projects carry a starting spec

  This feature runs the built kogen-setup program: generate against a local menu server, and Init against
  a model stubbed on loopback. Stand-ins take the place of the toolchains that are not exercised.

  Background:
    Given generated-projects-carry-a-spec: kogen-setup is built

  Scenario: Generate writes a spec for every supported stack and none for the others
    Then generated-projects-carry-a-spec: named and unnamed recipes write these specs:
      | stack                         | layout                | mix.exs module | app          | test file              | command                                              | mentions                                                                     |
      | elixir-phoenix-liveview       | page controller       | Shop           | my_app       | spec/app_spec_test.exs | mix test spec/app_spec_test.exs                      | Shop ; "/" ; 200                                                             |
      | elixir-phoenix-liveview       | default               | -              | big-shop_app | spec/app_spec_test.exs | mix test spec/app_spec_test.exs                      | BigShopApp ; "/" ; 200                                                       |
      | elixir-phoenix-liveview       | error JSON controller | -              | my_api       | spec/app_spec_test.exs | mix test spec/app_spec_test.exs                      | MyApi ; 404                                                                  |
      | elixir-phoenix-liveview       | plain Mix             | Greeter        | my_lib       | spec/app_spec_test.exs | mix test spec/app_spec_test.exs                      | Greeter                                                                      |
      | go-service                    | -                     | -              | demo_svc     | spec/spec_test.go      | go test -count=1 -tags spec ./spec                   | //go:build spec ; 127.0.0.1:8080                                             |
      | go-cli                        | -                     | -              | demo_cli     | spec/spec_test.go      | go test -count=1 -tags spec ./spec                   | //go:build spec ; --help                                                     |
      | rust-cli                      | -                     | -              | demo_rs      | tests/spec.rs          | cargo test --test spec                               | Hello, world!                                                                |
      | rust-service                  | -                     | -              | demo-svc     | tests/spec.rs          | cargo test --test spec                               | Hello, world!                                                                |
      | python-fastapi                | -                     | -              | demo_api     | spec/test_spec.py      | uv run --locked python -m unittest spec/test_spec.py | 200                                                                          |
      | python-django                 | -                     | -              | demo_web     | spec/test_spec.py      | uv run --locked python -m unittest spec/test_spec.py | wsgi ; 200                                                                   |
      | python-scripts-workers        | -                     | -              | demo_worker  | spec/test_spec.py      | uv run --locked python -m unittest spec/test_spec.py | pyproject.toml ; Hello from                                                  |
      | typescript-react-vite-browser | -                     | -              | demo_ui      | spec/app.spec.test.mjs | node --test spec/app.spec.test.mjs                   | 127.0.0.1 ; 200 ; id="root"                                                  |
      | typescript-next-node          | -                     | -              | demo_next    | spec/app.spec.test.mjs | node --test spec/app.spec.test.mjs                   | NEXT_TELEMETRY_DISABLED ; NEXT_FONT_GOOGLE_MOCKED_RESPONSES ; To get started |
      | astro-content                 | -                     | -              | demo_site    | spec/app.spec.test.mjs | node --test spec/app.spec.test.mjs                   | ASTRO_TELEMETRY_DISABLED ; .astro ; index.html ; <body ; Astro               |
    And generated-projects-carry-a-spec: each of those checks needs the README, a Feature and Scenario line and a passing command, under any feature file name
    And generated-projects-carry-a-spec: the unnamed Phoenix generation committed its spec
    And generated-projects-carry-a-spec: these stacks get no spec directory: "swift-swiftui-ios, kotlin-compose-android, expo-react-native, laravel-livewire-postgresql, rails-hotwire-postgresql, unknown-stack"

  Scenario: The go-service check needs its own starter on a free address
    Given generated-projects-carry-a-spec: a generated "go-service" project
    Then generated-projects-carry-a-spec: with the address moved to a free port its check passes only for its own starter answering "ok"

  Scenario: The go-cli check reads standard output only
    Given generated-projects-carry-a-spec: a generated "go-cli" project
    Then generated-projects-carry-a-spec: its check passes only when the CLI and its --help exit 0 and print to standard output

  Scenario: The Astro check reads the built body
    Given generated-projects-carry-a-spec: a generated "astro-content" project
    Then generated-projects-carry-a-spec: its check accepts "Astro" in the built body and removes the temporary build
    And generated-projects-carry-a-spec: its check rejects "Astro" found only in the built head

  Scenario: The Next check runs offline and does not hang
    Given generated-projects-carry-a-spec: a generated "typescript-next-node" project
    Then generated-projects-carry-a-spec: its check passes offline with mocked starter fonts and telemetry disabled
    And generated-projects-carry-a-spec: its check fails on a page without "To get started"
    And generated-projects-carry-a-spec: its check fails promptly when the server exits early

  Scenario: The Django and console script spec tests judge their starter
    Then generated-projects-carry-a-spec: the Django and console script spec tests accept a working starter and reject a broken one

  Scenario: Init configures a tracked spec check without Quint or features
    Then generated-projects-carry-a-spec: Init on a fresh repository tracking spec/README.md and spec/check.sh configures these checks:
      | script     | mode       | wrapper                            | checks                |
      | sh         | plain      | none                               | spec=sh spec/check.sh |
      | none       | plain      | none                               | spec=sh spec/check.sh |
      | env sh     | plain      | none                               | spec=sh spec/check.sh |
      | failing sh | plain      | none                               | -                     |
      | bash       | executable | none                               | spec=./spec/check.sh  |
      | bash       | plain      | none                               | -                     |
      | sh         | plain      | Makefile targets spec and verify   | spec=make spec        |
      | sh         | plain      | package.json script spec           | spec=npm run spec     |
      | sh         | plain      | package.json script test           | test=npm run test     |
      | sh         | plain      | Makefile replay with a Quint model | spec=make spec        |

  Scenario: An established repository is only told about a missing spec check
    Then generated-projects-carry-a-spec: an established repository configuring "make spec" gets no detected-check note
    And generated-projects-carry-a-spec: an established repository not configuring it gets the note naming "spec" and "sh spec/check.sh"
