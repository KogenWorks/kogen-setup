Feature: Recognize prefixed replay commands
  This feature checks that Init registers a declared replay command that runs the spec replay driver
  behind environment assignments, env or interpreter flags, and that syntax checks and mentions stay out.

  Background:
    Given setup-recognize-prefixed-replay-commands: the Init fixture driver is compiled

  Scenario: Prefixed execution forms. A package.json script or Makefile recipe that runs the replay driver behind an environment prefix or an interpreter flag is registered with its complete command
    When setup-recognize-prefixed-replay-commands: Init runs for these declared commands:
      | source       | command                                   | environment   | arguments                           |
      | package.json | NODE_ENV=test node spec/replay.js         | NODE_ENV=test | spec/replay.js                      |
      | Makefile     | NODE_ENV=test node spec/replay.js         | NODE_ENV=test | spec/replay.js                      |
      | package.json | env CI=true node spec/replay.js           | CI=true       | spec/replay.js                      |
      | Makefile     | env CI=true node spec/replay.js           | CI=true       | spec/replay.js                      |
      | package.json | node --enable-source-maps spec/replay.js  | -             | --enable-source-maps spec/replay.js |
      | Makefile     | node --enable-source-maps spec/replay.js  | -             | --enable-source-maps spec/replay.js |
    Then setup-recognize-prefixed-replay-commands: replay registration is "present" for every declared command
    And setup-recognize-prefixed-replay-commands: the recorded executions carry each complete declared command

  Scenario: Syntax checks and mentions. A command that only syntax-checks, prints or comments the replay driver is not registered and executes nothing
    When setup-recognize-prefixed-replay-commands: Init runs for these declared commands:
      | source       | command                                   |
      | package.json | node --check spec/replay.js               |
      | Makefile     | node --check spec/replay.js               |
      | package.json | NODE_ENV=test node --check spec/replay.js |
      | Makefile     | echo spec/replay.js                       |
      | package.json | printf '%s\\n' spec/replay.js             |
      | Makefile     | # node spec/replay.js                     |
      | package.json | # CI=true node spec/replay.js             |
      | Makefile     | NODE_ENV=test echo spec/replay.js         |
      | package.json | env CI=true echo spec/replay.js           |
    Then setup-recognize-prefixed-replay-commands: replay registration is "absent" for every declared command
    And setup-recognize-prefixed-replay-commands: the recorded executions carry each complete declared command

  Scenario: Direct invocation and separators. The existing plain and separated invocations are still registered
    When setup-recognize-prefixed-replay-commands: Init runs for these declared commands:
      | source       | command                                             | environment | arguments      |
      | package.json | node spec/replay.js                                 | -           | spec/replay.js |
      | Makefile     | node spec/replay.js                                 | -           | spec/replay.js |
      | package.json | echo starting spec/replay.js && node spec/replay.js | -           | spec/replay.js |
      | Makefile     | echo spec/replay.js; node spec/replay.js            | -           | spec/replay.js |
    Then setup-recognize-prefixed-replay-commands: replay registration is "present" for every declared command
    And setup-recognize-prefixed-replay-commands: the recorded executions carry each complete declared command
