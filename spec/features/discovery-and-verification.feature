Feature: Command discovery, spec asset detection, proposal validation, and isolated verification

  Scenario: Fresh repository verifies detected commands on a committed copy, leaves out failing checks, and preserves unrelated edits
    Given a committed Node repository with passing test and failing lint scripts
    And the repository has uncommitted file "notes.txt" with content "keep uncommitted\n"
    And the provider replies with an empty valid configuration
    When setup Init runs
    Then Init exits with code 0
    And the provider received 1 requests
    And the latest commit subject is "Add Kogen configuration"
    And the latest commit changed exactly ".gitignore,.kogen/models.yaml,.kogen/project.yaml,features/steps/README.md"
    And the written project config contains check "test" and omits check "lint"
    And Init stdout contains "Left out:"
    And file "notes.txt" remains untracked in git status

  Scenario: Maintained spec assets with bindings, model, and replay command are discovered in place
    Given a committed repository with maintained spec assets and replay target
    And the provider replies with an empty valid configuration
    When setup Init runs
    Then Init exits with code 0
    And the written project config sets acceptance steps_dir to "spec/steps"
    And the written project config contains a check running "make spec-replay"
    And the written project config contains a check referencing "spec/model.qnt"
    And file "features/steps/README.md" does not exist

  Scenario: Proposal validation rejects unsafe commands, redacts credentials, and succeeds on correction
    Given a committed Node repository with passing test and failing lint scripts
    And the provider rejects once with unsafe proposals then submits an empty valid configuration
    When setup Init runs
    Then Init exits with code 0
    And the provider received 2 requests
    And the second provider request reports validation problems for credentials redacted, lockfile protect, dependency install, watch server, git mutation, failure masking, and unset variable

  Scenario: Two invalid model answers end Init with provider/init_invalid and write nothing
    Given a committed Node repository with passing test and failing lint scripts
    And the provider replies twice without calling submit_configuration
    When setup Init runs
    Then Init fails with code 4 and error "provider/init_invalid"
    And the provider received 2 requests
    And the repository HEAD is unchanged
    And file ".kogen/project.yaml" does not exist

  Scenario: Verification drops checks that mutate tracked files or run no tests
    Given a committed repository with a tracked source file
    And the provider proposes a mutating check, a zero-test check, and a good check
    When setup Init runs
    Then Init exits with code 0
    And the written project config contains check "good" and omits check "mutator"
    And the written project config omits check "empty"
    And Init stdout contains "changed "
    And Init stdout contains "ran no tests"

  Scenario: Verification drops a fixer that breaks a kept check
    Given a committed repository with a tracked source file
    And the provider proposes a passing check and a fixer that breaks it
    When setup Init runs
    Then Init exits with code 0
    And the written project config contains check "verify" and has no fixers
    And Init stdout contains "breaks check verify"

  Scenario: Unattended route selection honors KOGEN_INIT_ROUTE and refuses unavailable or ambiguous routes
    Given a committed repository with saved logins "chatgpt,anthropic"
    And KOGEN_INIT_ROUTE is unset
    When setup Init runs
    Then Init fails with code 4 and error "provider/selection_required"
    Given a committed repository with saved logins "chatgpt"
    And KOGEN_INIT_ROUTE is set to "unknown"
    When setup Init runs
    Then Init fails with code 4 and error "provider/selection_required"
    Given a committed repository with saved logins "chatgpt,anthropic"
    And KOGEN_INIT_ROUTE is set to "chatgpt"
    And the provider replies with an empty valid configuration
    When setup Init runs
    Then Init exits with code 0
    And the provider received 1 requests

  Scenario: Removed provider credentials are not offered as init routes and receive the ordinary refusal
    Given a committed repository with saved logins "supergrok"
    When setup Init runs
    Then Init fails with code 4 and error "provider/login"
    And Init error detail is "not signed in; run kogen provider login for a supported provider"
    Given a committed repository with saved logins "openai-compatible"
    When setup Init runs
    Then Init fails with code 4 and error "provider/login"
    And Init error detail is "not signed in; run kogen provider login for a supported provider"
    Given a committed repository with saved logins "supergrok,openai-compatible,chatgpt"
    And KOGEN_INIT_ROUTE is unset
    And the provider replies with an empty valid configuration
    When setup Init runs
    Then Init exits with code 0
    And the provider received 1 requests
