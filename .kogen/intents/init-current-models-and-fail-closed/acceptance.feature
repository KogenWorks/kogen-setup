Feature: Current init models and fail-closed setup

  This feature checks current route default models, the --model override and refusals, and fail-closed leftover configuration handling through the built kogen-setup binary.

  Scenario: Current defaults, model override, and fail-closed refusals
    Given init-current-models-and-fail-closed: the repository checkout is ready
    When init-current-models-and-fail-closed: I run the current-models and fail-closed acceptance check
    Then init-current-models-and-fail-closed: the acceptance check exits with code 0
