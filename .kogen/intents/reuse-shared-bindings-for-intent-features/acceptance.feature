Feature: Init reuses the shared step bindings of Intent features
  This feature runs Init through its real entry point on committed git fixtures and compares the Acceptance line, the written .kogen/project.yaml and the project files.

  Scenario: The same bindings qualify with the feature beside them and in the Kogen layout
    When reuse-shared-bindings-for-intent-features: Init runs as "beside" on a committed fixture:
      """
      {"files":{"README.md":"# app\n","features/steps/README.md":"project-owned notes\n","features/steps/sample.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n","features/sample.feature":"Feature: Sample\n  Scenario: Sample\n    Given a shared step\n"},"read":["features/steps/README.md","features/steps/sample.js"]}
      """
    And reuse-shared-bindings-for-intent-features: Init runs as "intent" on a committed fixture:
      """
      {"files":{"README.md":"# app\n","features/steps/README.md":"project-owned notes\n","features/steps/sample.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n",".kogen/intents/sample/acceptance.feature":"Feature: Sample\n  Scenario: Sample\n    Given a shared step\n"},"read":["features/steps/README.md","features/steps/sample.js"]}
      """
    Then reuse-shared-bindings-for-intent-features: the run "beside" is:
      """
      {"exit":0,"acceptanceIs":"Acceptance: existing bindings, steps in features/steps","acceptanceBlockContains":["steps_dir: 'features/steps'","--require ''features/steps/*.js''"],"files":{"features/steps/README.md":"project-owned notes\n","features/steps/sample.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n"},"commitIncludes":[".kogen/project.yaml"],"commitExcludes":["features/steps/README.md","features/steps/sample.js"]}
      """
    And reuse-shared-bindings-for-intent-features: the run "intent" is:
      """
      {"exit":0,"acceptanceIs":"Acceptance: existing bindings, steps in features/steps","acceptanceBlockContains":["steps_dir: 'features/steps'","--require ''features/steps/*.js''"],"files":{"features/steps/README.md":"project-owned notes\n","features/steps/sample.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n"},"commitIncludes":[".kogen/project.yaml"],"commitExcludes":["features/steps/README.md","features/steps/sample.js"]}
      """
    And reuse-shared-bindings-for-intent-features: the runs "beside" and "intent" record the same acceptance

  Scenario: A sibling bindings directory keeps priority over the shared directory
    When reuse-shared-bindings-for-intent-features: Init runs as "sibling" on a committed fixture:
      """
      {"files":{"README.md":"# app\n","features/steps/README.md":"project-owned notes\n","features/steps/sample.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n",".kogen/intents/sample/acceptance.feature":"Feature: Sample\n  Scenario: Sample\n    Given a shared step\n",".kogen/intents/sample/steps/own.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n"},"read":["features/steps/README.md","features/steps/sample.js"]}
      """
    Then reuse-shared-bindings-for-intent-features: the run "sibling" is:
      """
      {"exit":0,"acceptanceIs":"Acceptance: existing bindings, steps in .kogen/intents/sample/steps","acceptanceBlockContains":["steps_dir: '.kogen/intents/sample/steps'"],"files":{"features/steps/README.md":"project-owned notes\n","features/steps/sample.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n"}}
      """

  Scenario: A project runner keeps priority over the shared bindings
    When reuse-shared-bindings-for-intent-features: Init runs as "runner" on a committed fixture:
      """
      {"files":{"README.md":"# app\n","package.json":"{\"scripts\":{\"test\":\"node --test\"},\"devDependencies\":{\"@cucumber/cucumber\":\"13.3.0\"}}","package-lock.json":"{}","features/steps/README.md":"project-owned notes\n","features/steps/sample.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n",".kogen/intents/sample/acceptance.feature":"Feature: Sample\n  Scenario: Sample\n    Given a shared step\n"},"read":["features/steps/README.md","features/steps/sample.js"]}
      """
    Then reuse-shared-bindings-for-intent-features: the run "runner" is:
      """
      {"exit":0,"acceptanceIs":"Acceptance: existing Cucumber runner, steps in features/steps","acceptanceBlockContains":["node_modules/@cucumber/cucumber/bin/cucumber.js"],"files":{"features/steps/README.md":"project-owned notes\n","features/steps/sample.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n"}}
      """

  Scenario: Inactive files and JavaScript elsewhere do not qualify as shared steps
    When reuse-shared-bindings-for-intent-features: Init runs as "inactive" on a committed fixture:
      """
      {"files":{"README.md":"# app\n","features/steps/README.md":"project-owned notes\n","features/steps/notes.txt":"notes\n","features/steps/sample.js.disabled":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n","scripts/tool.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n",".kogen/intents/sample/helper.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n",".kogen/intents/sample/acceptance.feature":"Feature: Sample\n  Scenario: Sample\n    Given a shared step\n"},"read":["features/steps/README.md","features/steps/sample.js.disabled"]}
      """
    Then reuse-shared-bindings-for-intent-features: the run "inactive" is:
      """
      {"exit":0,"acceptanceIs":"Acceptance: not configured: features/steps/README.md already exists, so the Cucumber bridge was left out","acceptanceBlockContains":["steps_dir: null"],"files":{"features/steps/README.md":"project-owned notes\n","features/steps/sample.js.disabled":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n"},"commitExcludes":["features/steps/README.md"]}
      """

  Scenario: A local untracked JavaScript file does not qualify as shared steps
    When reuse-shared-bindings-for-intent-features: Init runs as "untracked" on a committed fixture:
      """
      {"files":{"README.md":"# app\n","features/steps/README.md":"project-owned notes\n",".kogen/intents/sample/acceptance.feature":"Feature: Sample\n  Scenario: Sample\n    Given a shared step\n"},"untracked":{"features/steps/local.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n"},"read":["features/steps/README.md","features/steps/local.js"]}
      """
    Then reuse-shared-bindings-for-intent-features: the run "untracked" is:
      """
      {"exit":0,"acceptanceIs":"Acceptance: not configured: features/steps/README.md already exists, so the Cucumber bridge was left out","acceptanceBlockContains":["steps_dir: null"],"files":{"features/steps/README.md":"project-owned notes\n","features/steps/local.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n"},"commitExcludes":["features/steps/README.md","features/steps/local.js"]}
      """

  Scenario: A feature outside the Kogen layout does not use the shared directory
    When reuse-shared-bindings-for-intent-features: Init runs as "elsewhere" on a committed fixture:
      """
      {"files":{"README.md":"# app\n","features/steps/sample.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n","docs/sample.feature":"Feature: Sample\n  Scenario: Sample\n    Given a shared step\n"},"read":["features/steps/sample.js","features/steps/README.md"]}
      """
    Then reuse-shared-bindings-for-intent-features: the run "elsewhere" is:
      """
      {"exit":0,"acceptanceIs":"Acceptance: Cucumber bridge added in features/steps","files":{"features/steps/sample.js":"const {Given} = require('@cucumber/cucumber');\nGiven('a shared step', function () {});\n","features/steps/README.md":"Cucumber step definitions for Kogen acceptance scenarios.\n"},"commitIncludes":["features/steps/README.md"],"commitExcludes":["features/steps/sample.js"]}
      """
