Feature: Init writes a run record
  This feature verifies that setup.Init writes a kogen-coordinator/record NDJSON
  file under .kogen/local/records with standard events, version metadata, clean
  git status, and a run_end summary on both success and failure.

  Scenario: Native two-turn init records start, turns, checks, version, clean git status, and end totals
    When setup-writes-run-record: native init runs with two scripted turns of input 800/900 and output 40/30, two scripted checks, and version "1.2.3-test"
    Then setup-writes-run-record: the run record records two native model turns totaling input 1700 and output 70, version "1.2.3-test", check runs for "pass-check" and "fail-check", and clean git status

  Scenario: External agent init records rounds, tool calls, missing usage, and removes its temporary folder
    When setup-writes-run-record: external init runs with two scripted rounds including a tool call and a round with missing usage
    Then setup-writes-run-record: the run record records two external model turns with null figures on the missing-usage round, unknown_requests 1, a tool_use event, removed temporary folder, and clean git status

  Scenario: Init stopped by a refused check closes the record as failed with a one-line first error
    When setup-writes-run-record: native init runs with a refused check on both attempts
    Then setup-writes-run-record: the run record closes with outcome "failed", error_class "provider", a one-line first_error, and clean git status

  Scenario: Interactive route selection records a person wait
    When setup-writes-run-record: init runs with two saved routes and interactive selection
    Then setup-writes-run-record: the run record includes a wait event of kind "person" and run_end counts 1 person wait
