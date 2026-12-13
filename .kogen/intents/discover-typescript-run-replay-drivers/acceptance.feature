Feature: Recognize Deno and Bun run replay drivers
  This feature checks that Init discovery over a committed tree returns the project's npm run and make commands for a package.json script and a Makefile target that run the tracked replay driver with deno run or bun run, and still rejects mentions, deno check, other files and untracked drivers.

  Background:
    Given discover-typescript-run-replay-drivers: the discovery driver is compiled

  Scenario: Deno and Bun run replay drivers. The package.json script verify-spec and the Makefile target audit that run the tracked driver beside the model are returned as npm run verify-spec and make audit
    When discover-typescript-run-replay-drivers: discovery runs over these committed trees:
      | recipe                  | tracked         | untracked | replay                          |
      | deno run spec/replay.ts | spec/replay.ts  | -         | npm run verify-spec, make audit |
      | bun run spec/replay.ts  | spec/replay.ts  | -         | npm run verify-spec, make audit |
      | tsx spec/replay.ts      | spec/replay.ts  | -         | npm run verify-spec, make audit |
      | mix run spec/replay.exs | spec/replay.exs | -         | npm run verify-spec, make audit |
    Then discover-typescript-run-replay-drivers: the discovered replay commands are the expected ones for every tree
    And discover-typescript-run-replay-drivers: the replay checks are the expected ones for every tree

  Scenario: Not a replay run. A printed command, deno check, a different script or a driver that is not tracked creates no replay command
    When discover-typescript-run-replay-drivers: discovery runs over these committed trees:
      | recipe                       | tracked                         | untracked      | replay |
      | echo deno run spec/replay.ts | spec/replay.ts                  | -              | -      |
      | echo bun run spec/replay.ts  | spec/replay.ts                  | -              | -      |
      | deno check spec/replay.ts    | spec/replay.ts                  | -              | -      |
      | deno run scripts/other.ts    | spec/replay.ts scripts/other.ts | -              | -      |
      | bun run scripts/other.ts     | spec/replay.ts scripts/other.ts | -              | -      |
      | deno run spec/replay.ts      | -                               | spec/replay.ts | -      |
      | bun run spec/replay.ts       | -                               | spec/replay.ts | -      |
    Then discover-typescript-run-replay-drivers: the discovered replay commands are the expected ones for every tree
    And discover-typescript-run-replay-drivers: the replay checks are the expected ones for every tree
