Feature: Detect uv and preloaded Node replay drivers
  This feature checks that Init discovery over a committed tree returns the make command of a Makefile target whose recipe runs the tracked replay driver through uv run or through node with preload options, and still rejects every other command.

  Background:
    Given detect-uv-and-preloaded-node-replay-drivers: the discovery driver is compiled

  Scenario: uv run replay drivers. A tracked driver run through uv, directly or through python, is returned as its make command
    When detect-uv-and-preloaded-node-replay-drivers: discovery runs over these committed trees:
      | target | recipe                                          | tracked         | untracked | replay      |
      | replay | uv run spec/replay.py                           | spec/replay.py  | -         | make replay |
      | replay | uv run ./spec/replay.py                         | spec/replay.py  | -         | make replay |
      | replay | uv run python spec/replay.py                    | spec/replay.py  | -         | make replay |
      | replay | uv run python3 ./spec/replay.py                 | spec/replay.py  | -         | make replay |
      | replay | PYTHONPATH=src uv run spec/replay.py            | spec/replay.py  | -         | make replay |
      | replay | env CI=1 uv run python spec/replay.py           | spec/replay.py  | -         | make replay |
    Then detect-uv-and-preloaded-node-replay-drivers: the discovered replay commands are the expected ones for every tree
    And detect-uv-and-preloaded-node-replay-drivers: the replay checks are the expected ones for every tree

  Scenario: Not a uv run. A printed command, another subcommand, another script, a module, code or an unusable driver creates no replay check
    When detect-uv-and-preloaded-node-replay-drivers: discovery runs over these committed trees:
      | target | recipe                                           | tracked                        | untracked      | replay |
      | replay | echo uv run spec/replay.py                       | spec/replay.py                 | -              | -      |
      | replay | uv sync spec/replay.py                           | spec/replay.py                 | -              | -      |
      | replay | uv run                                           | spec/replay.py                 | -              | -      |
      | replay | uv run scripts/other.py spec/replay.py           | spec/replay.py scripts/other.py | -             | -      |
      | replay | uv run python scripts/other.py spec/replay.py    | spec/replay.py scripts/other.py | -             | -      |
      | replay | uv run python -c spec/replay.py                  | spec/replay.py                 | -              | -      |
      | replay | uv run python -m spec/replay.py                  | spec/replay.py                 | -              | -      |
      | replay | python -m spec/replay.py                         | spec/replay.py                 | -              | -      |
      | replay | python -c spec/replay.py                         | spec/replay.py                 | -              | -      |
      | replay | uv run spec/missing.py                           | spec/replay.py                 | -              | -      |
      | replay | uv run spec/replay.py                            | -                              | spec/replay.py | -      |
    Then detect-uv-and-preloaded-node-replay-drivers: the discovered replay commands are the expected ones for every tree
    And detect-uv-and-preloaded-node-replay-drivers: the replay checks are the expected ones for every tree

  Scenario: Node preloads. A driver after its preloads is recognized, however the preload value is written, and the direct forms stay recognized
    When detect-uv-and-preloaded-node-replay-drivers: discovery runs over these committed trees:
      | target | recipe                                                        | tracked                      | untracked | replay      |
      | replay | node --import tsx spec/replay.ts                              | spec/replay.ts               | -         | make replay |
      | replay | node --import=tsx spec/replay.ts                              | spec/replay.ts               | -         | make replay |
      | replay | node -r dotenv/config spec/replay.js                          | spec/replay.js               | -         | make replay |
      | replay | node --require dotenv/config spec/replay.js                   | spec/replay.js               | -         | make replay |
      | replay | nodejs --import tsx --import other-loader -r dotenv/config spec/replay.ts | spec/replay.ts   | -         | make replay |
      | replay | NODE_ENV=test node --import tsx spec/replay.ts                | spec/replay.ts               | -         | make replay |
      | replay | env CI=1 node -r ts-node/register ./spec/replay.ts            | spec/replay.ts               | -         | make replay |
      | replay | node spec/replay.js                                           | spec/replay.js               | -         | make replay |
      | replay | bun run spec/replay.ts                                        | spec/replay.ts               | -         | make replay |
    Then detect-uv-and-preloaded-node-replay-drivers: the discovered replay commands are the expected ones for every tree
    And detect-uv-and-preloaded-node-replay-drivers: the replay checks are the expected ones for every tree

  Scenario: Not a node run. A preload value, another script, evaluation or a check creates no replay check
    When detect-uv-and-preloaded-node-replay-drivers: discovery runs over these committed trees:
      | target | recipe                                       | tracked                         | untracked      | replay |
      | replay | node -r spec/replay.js                       | spec/replay.js                  | -              | -      |
      | replay | node --require spec/replay.js                | spec/replay.js                  | -              | -      |
      | replay | node --import spec/replay.ts other.js        | spec/replay.ts scripts/other.js | -              | -      |
      | replay | node -r spec/replay.js scripts/other.js      | spec/replay.js scripts/other.js | -              | -      |
      | replay | node other.js spec/replay.js                 | spec/replay.js                  | -              | -      |
      | replay | node --check spec/replay.js                  | spec/replay.js                  | -              | -      |
      | replay | node --import tsx --check spec/replay.ts     | spec/replay.ts                  | -              | -      |
      | replay | node -e spec/replay.js                       | spec/replay.js                  | -              | -      |
      | replay | node --eval code spec/replay.js              | spec/replay.js                  | -              | -      |
      | replay | node -p spec/replay.js                       | spec/replay.js                  | -              | -      |
      | replay | node --import tsx spec/missing.ts            | spec/replay.ts                  | -              | -      |
      | replay | node --import tsx spec/replay.ts             | -                               | spec/replay.ts | -      |
    Then detect-uv-and-preloaded-node-replay-drivers: the discovered replay commands are the expected ones for every tree
    And detect-uv-and-preloaded-node-replay-drivers: the replay checks are the expected ones for every tree
