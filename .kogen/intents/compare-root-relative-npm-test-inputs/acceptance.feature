Feature: Root-relative npm test inputs

  This feature compares the tracked files that proven root npm scripts pass to node --test, spelling each file with or without a single leading ./ and keeping every check whose inputs or side effects are uncertain.

  Background:
    Given compare-root-relative-npm-test-inputs: the tracked files are "test/a.js test/b.js test/c.js test/z.js"
    And compare-root-relative-npm-test-inputs: the root script "known" is "node --test ./test/z.js"
    And compare-root-relative-npm-test-inputs: the root script "known2" is "node --test test/z.js"

  Scenario Outline: A script covers a smaller set whichever way the files are spelled and whichever check comes first
    Given compare-root-relative-npm-test-inputs: the root script "test" is "node --test <covering>"
    And compare-root-relative-npm-test-inputs: the root script "part" is "node --test <covered>"
    And compare-root-relative-npm-test-inputs: the verified checks in order are "<order>"
    When compare-root-relative-npm-test-inputs: overlap selection runs
    Then compare-root-relative-npm-test-inputs: the kept checks are "npm test"

    Examples:
      | order                  | covering                | covered   |
      | npm test, npm run part | ./test/a.js ./test/b.js | test/b.js |
      | npm test, npm run part | test/a.js test/b.js     | ./test/b.js |
      | npm test, npm run part | ./test/a.js test/b.js   | ./test/b.js |
      | npm run part, npm test | ./test/a.js ./test/b.js | test/b.js |
      | npm run part, npm test | test/a.js test/b.js     | ./test/b.js |
      | npm run part, npm test | ./test/b.js test/a.js   | test/b.js |

  Scenario Outline: Equal sets retain the earlier check
    Given compare-root-relative-npm-test-inputs: the root script "first" is "node --test <first>"
    And compare-root-relative-npm-test-inputs: the root script "second" is "node --test <second>"
    And compare-root-relative-npm-test-inputs: the verified checks in order are "<order>"
    When compare-root-relative-npm-test-inputs: overlap selection runs
    Then compare-root-relative-npm-test-inputs: the kept checks are "<kept>"

    Examples:
      | order                       | first                   | second                  | kept           |
      | npm run first, npm run second | ./test/a.js             | test/a.js               | npm run first  |
      | npm run first, npm run second | test/a.js               | ./test/a.js             | npm run first  |
      | npm run second, npm run first | ./test/a.js ./test/b.js | test/b.js ./test/a.js   | npm run second |

  Scenario: Partly overlapping sets keep both checks
    Given compare-root-relative-npm-test-inputs: the root script "left" is "node --test ./test/a.js ./test/b.js"
    And compare-root-relative-npm-test-inputs: the root script "right" is "node --test test/b.js ./test/c.js"
    And compare-root-relative-npm-test-inputs: the verified checks in order are "npm run left, npm run right, npm run known, npm run known2"
    When compare-root-relative-npm-test-inputs: overlap selection runs
    Then compare-root-relative-npm-test-inputs: the kept checks are "npm run left, npm run right, npm run known"

  Scenario Outline: Uncertain inputs and compound scripts are never dropped
    Given compare-root-relative-npm-test-inputs: the root script "wide" is "<wide>"
    And compare-root-relative-npm-test-inputs: the root script "narrow" is "<narrow>"
    And compare-root-relative-npm-test-inputs: the verified checks in order are "npm run wide, npm run narrow, npm run known, npm run known2"
    When compare-root-relative-npm-test-inputs: overlap selection runs
    Then compare-root-relative-npm-test-inputs: the kept checks are "npm run wide, npm run narrow, npm run known"

    Examples:
      | wide                                             | narrow                                       |
      | node --test ./test/*.js                          | node --test ./test/a.js                      |
      | node --test ./test/a.js ./test/missing.js        | node --test ./test/a.js                      |
      | node --test ./test/a.js ./test/b.js              | node --test ./test/a.js ./test/missing.js    |
      | node --test ./test/a.js ./test/b.js              | node --test ./../test/a.js                   |
      | node --test ./test/a.js ./test/b.js              | node --test ./test/../test/a.js              |
      | node --test ./test/a.js ./test/b.js              | node --test ././test/a.js                    |
      | node --test ./test/a.js ./test/b.js              | node --test ./test/a.js && node other.js     |
      | node --test ./test/a.js ./test/b.js && node other.js | node --test test/a.js                    |

  Scenario Outline: A lifecycle hook makes the script uncertain
    Given compare-root-relative-npm-test-inputs: the root script "test" is "node --test ./test/a.js ./test/b.js"
    And compare-root-relative-npm-test-inputs: the root script "part" is "node --test test/b.js"
    And compare-root-relative-npm-test-inputs: the root script "<hook>" is "node hook.js"
    And compare-root-relative-npm-test-inputs: the verified checks in order are "npm test, npm run part, npm run known, npm run known2"
    When compare-root-relative-npm-test-inputs: overlap selection runs
    Then compare-root-relative-npm-test-inputs: the kept checks are "npm test, npm run part, npm run known"

    Examples:
      | hook     |
      | pretest  |
      | posttest |
      | prepart  |
      | postpart |

  Scenario: A direct node check is not equated with an npm script that covers it
    Given compare-root-relative-npm-test-inputs: the root script "test" is "node --test ./test/a.js ./test/b.js"
    And compare-root-relative-npm-test-inputs: the verified checks in order are "npm test, node --test ./test/b.js, npm run known, npm run known2"
    When compare-root-relative-npm-test-inputs: overlap selection runs
    Then compare-root-relative-npm-test-inputs: the kept checks are "npm test, node --test ./test/b.js, npm run known"

  Scenario: A direct node check does not cover an npm script
    Given compare-root-relative-npm-test-inputs: the root script "part" is "node --test test/b.js"
    And compare-root-relative-npm-test-inputs: the verified checks in order are "node --test ./test/a.js ./test/b.js, npm run part, npm run known, npm run known2"
    When compare-root-relative-npm-test-inputs: overlap selection runs
    Then compare-root-relative-npm-test-inputs: the kept checks are "node --test ./test/a.js ./test/b.js, npm run part, npm run known"
