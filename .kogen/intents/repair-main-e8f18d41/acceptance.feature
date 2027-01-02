Feature: Go starter spec check tests on a slow host

  Scenario: The Go service spec check test passes with a slow go command
    Given repair-main-e8f18d41: the generator tests are compiled
    And repair-main-e8f18d41: every go command a spec check starts takes 22 seconds longer
    When repair-main-e8f18d41: the generator test "TestGoServiceSpecRejectsOccupiedPort" runs
    Then repair-main-e8f18d41: it passes after 3 slowed go commands

  Scenario: The Go CLI spec check test passes with a slow go command
    Given repair-main-e8f18d41: the generator tests are compiled
    And repair-main-e8f18d41: every go command a spec check starts takes 22 seconds longer
    When repair-main-e8f18d41: the generator test "TestGoCLISpecRejectsStderrOnly" runs
    Then repair-main-e8f18d41: it passes after 2 slowed go commands
