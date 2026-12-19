Feature: Init finds checks for any stack

  This feature checks that kogen init lets its agent see tracked files and read
  any tracked file by path so repositories outside the fixed manifest list still
  receive verified checks, while failing commands are left out, zero-check runs
  are reported plainly, and repositories that work today keep the same output.

  Scenario: A repo with none of the known files still gets checks
    Given init-finds-checks-for-any-stack: a repository whose only manifest is project.yml with stand-in build and test tools
    When init-finds-checks-for-any-stack: init runs with a stand-in agent that reads project.yml and proposes build and test checks
    Then init-finds-checks-for-any-stack: init exits 0 and writes the build and test checks

  Scenario: The agent can see what the repo contains
    Given init-finds-checks-for-any-stack: a repository whose only manifest is project.yml with stand-in build and test tools
    When init-finds-checks-for-any-stack: init runs with a stand-in agent that reads project.yml and proposes build and test checks
    Then init-finds-checks-for-any-stack: the agent session received the tracked file names and the contents of project.yml

  Scenario: A proposed command that fails is not written
    Given init-finds-checks-for-any-stack: a repository whose only manifest is project.yml where the stand-in test tool fails
    When init-finds-checks-for-any-stack: init runs with a stand-in agent that reads project.yml and proposes build and test checks
    Then init-finds-checks-for-any-stack: only the passing check is written and the summary names the failed check

  Scenario: Nothing found is said plainly
    Given init-finds-checks-for-any-stack: a repository whose only manifest is project.yml with stand-in build and test tools
    When init-finds-checks-for-any-stack: init runs with no proposed checks and with only a failing check
    Then init-finds-checks-for-any-stack: both runs plainly report no checks in the summary with the Next line and no Warning line

  Scenario: Repos that work today are unchanged
    Given init-finds-checks-for-any-stack: a package.json repository with stand-in npm
    And init-finds-checks-for-any-stack: a mix.exs repository with stand-in mix
    When init-finds-checks-for-any-stack: init runs on both known-stack repositories with an empty stand-in proposal
    Then init-finds-checks-for-any-stack: both known-stack repositories receive their unchanged configurations
