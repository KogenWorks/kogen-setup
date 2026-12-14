Feature: Discover replay drivers inside subshell groups

  Scenario: Discover grouped replay without splitting literal parentheses
    Given setup-spec-driver-subshell-group: the committed discovery fixtures below
      | source | command                             | driver             | replay         |
      | npm    | (cd . && node spec/replay.js)       | spec/replay.js     | npm run replay |
      | make   | (sh spec/replay.sh)                 | spec/replay.sh     | make replay    |
      | make   | (sh spec/replay.sh)>replay.log      | spec/replay.sh     | make replay    |
      | npm    | node 'spec/replay(alt).js'          | spec/replay(alt).js | npm run replay |
      | make   | node "spec/replay(alt).js"          | spec/replay(alt).js | make replay    |
      | npm    | node 'spec/replay.js(extra)'        | spec/replay.js     | none           |
      | make   | node "spec/replay.js(extra)"        | spec/replay.js     | none           |
      | npm    | echo ready # (node spec/replay.js)  | spec/replay.js     | none           |
      | make   | sh spec/replay\\(alt\\).sh         | spec/replay(alt).sh | make replay    |
    Then setup-spec-driver-subshell-group: discovery reports exactly the expected replay commands for every fixture
