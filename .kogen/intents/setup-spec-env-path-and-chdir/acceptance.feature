Feature: Discover replay behind env paths and chdir options

  Scenario: Discover the replay commands declared in the committed tree
    Then setup-spec-env-path-and-chdir: discovery returns exactly the declarations marked as replay for the tracked driver "specs/replay.js":
      | declaration           | command                                  | replay |
      | npm run attached      | env -Csubdir node specs/replay.js        | yes    |
      | npm run qualified     | /usr/bin/env node specs/replay.js        | yes    |
      | npm run short         | env -C subdir node specs/replay.js       | yes    |
      | npm run trailing      | env -C                                   | no     |
      | npm run without-run   | env -C specs/replay.js                   | no     |
      | make long             | env --chdir subdir node specs/replay.js  | yes    |
      | make equals           | env --chdir=subdir node specs/replay.js  | yes    |
      | make assigned         | env -C subdir CI=1 node specs/replay.js  | yes    |
      | make trailing         | env --chdir                              | no     |
      | make without-run      | env --chdir specs/replay.js              | no     |
      | make trailing-equals  | env --chdir=                             | no     |
