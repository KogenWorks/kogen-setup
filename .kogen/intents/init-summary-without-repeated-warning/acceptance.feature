Feature: Init summary without repeated warning

  This feature checks that kogen init omits the repeated Warning line when no
  checks are configured, still reports no checks plainly with Checks: none found
  and the Next line for commands.checks, and keeps the tracked-file list and
  passing proposed-check behavior for stacks without known source files.

  Scenario: Init with no checks prints the earlier summary
    Given init-summary-without-repeated-warning: a sample repository with no checks
    When init-summary-without-repeated-warning: init runs with a scripted session that proposes no commands
    Then init-summary-without-repeated-warning: init exits 0 with only the Next line after Commit and no Warning line

  Scenario: Nothing found is still said plainly
    Given init-summary-without-repeated-warning: a sample repository with no checks
    When init-summary-without-repeated-warning: init runs with a scripted session that proposes no commands
    Then init-summary-without-repeated-warning: the output contains Checks: none found and the Next line for checks

  Scenario: The rest of the earlier change is kept
    Given init-summary-without-repeated-warning: a sample repository with none of the six formerly known file names
    When init-summary-without-repeated-warning: init runs with a scripted session that reads project.yml and proposes a passing check
    Then init-summary-without-repeated-warning: the scripted session received the tracked file list and the passing check is written to project config
