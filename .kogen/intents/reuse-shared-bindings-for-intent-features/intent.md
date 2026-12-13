# Reuse shared bindings for Intent features

Slug: reuse-shared-bindings-for-intent-features
Model: not applicable — the change is one discovery rule in Init with no evolving state
Acceptance:
- .kogen/intents/reuse-shared-bindings-for-intent-features/acceptance.feature
- features/steps/reuse-shared-bindings-for-intent-features__init.js

Init keeps established bindings when a project has no acceptance runner. Today it finds the bindings directory only next to a feature, so a committed `.kogen/intents/<slug>/acceptance.feature` whose JavaScript bindings live in the standard shared `features/steps` directory ends with no acceptance runner and the diagnostic "Acceptance: not configured: features/steps/README.md already exists, so the Cucumber bridge was left out". After this change that layout behaves exactly like the same feature beside the shared steps: Init keeps `features/steps`, qualifies the existing bindings, reports `Acceptance: existing bindings, steps in features/steps` and writes a successful run command and `steps_dir: 'features/steps'` in `.kogen/project.yaml`. The project-owned `features/steps/README.md` and every existing step stay byte-identical and out of the Init commit. Nothing else changes: runner priority, sibling bindings, the refusal to overwrite unrelated files when there is no binding, Quint, runner support and phase behavior stay as they are. Nothing is replaced or removed.

## Decisions
- A committed `.kogen/intents/<slug>/acceptance.feature` with tracked `.js` bindings directly in `features/steps` makes `features/steps` the bindings directory: the existing bindings are qualified and `project.yaml` records the run command and `steps_dir: 'features/steps'`. (evidence: setup/init_spec.go; setup/init.go) (source: request)
- Priority stays: an existing project Cucumber runner first, bindings beside a feature second, the shared `features/steps` third, the bridge with its refusal to overwrite last. (evidence: setup/init.go; setup/init_spec.go) (source: request)
- Inactive files (tracked files in `features/steps` that are not `.js`), JavaScript elsewhere and local untracked files never qualify as shared steps; with no qualifying binding the existing outcome stays, including the diagnostic that `features/steps/README.md` already exists. (evidence: setup/init_spec.go; setup/init.go) (assumption: a tracked non-.js file in the steps directory is what the request calls an inactive file) (source: request)
- Keep the project-owned `features/steps/README.md` and all existing steps byte-identical, and write nothing beside the kept steps directory. (evidence: setup/init.go) (source: request)
- Features outside the `.kogen/intents/<slug>/acceptance.feature` layout and every other behavior stay as they are; no option, setting, fallback or comment is added. (evidence: setup/init_spec.go; README.md) (source: request)
- New Cucumber steps use `{timeout: -1}` and their child processes have no deadline. (evidence: features/steps/k-setup-bridge-keeps-existing-steps-readme__init.js) (source: request)
- Init treats a committed .kogen/intents/<slug>/acceptance.feature whose JavaScript bindings sit in the standard shared features/steps directory as having established bindings: features/steps becomes the bindings directory, the existing bindings are qualified by the Kogen runner, and project.yaml records the successful run command and steps_dir: 'features/steps'. (decision: D1, round 1) (constraint: only a tracked .kogen/intents/<slug>/acceptance.feature enables the shared directory) (constraint: only tracked .js files directly in features/steps qualify) (evidence: setup/init_spec.go; setup/init.go) (assumption: none beyond the fixtures) (source: request)
- Priority is unchanged and the shared directory comes last: an existing project Cucumber runner first, a bindings directory beside a feature second, the shared features/steps directory third, the bridge with its refusal to overwrite last. (decision: D2, round 1) (constraint: Init must not move the shared directory ahead of runner or sibling bindings) (evidence: setup/init.go; setup/init_spec.go) (assumption: none) (source: request)
- Inactive files (tracked files in features/steps that are not .js), JavaScript elsewhere in the tree, and local untracked files never qualify as shared steps; with no qualifying binding, the existing outcome stays, including the diagnostic that features/steps/README.md already exists and the bridge being left out. (decision: D3, round 1) (constraint: discovery reads the committed tree only) (evidence: setup/init_spec.go; setup/init.go) (assumption: the request does not define inactive files; this reading is that a tracked file which is not a .js binding is inactive) (source: request)
- Keep the project-owned features/steps/README.md and all existing steps byte-identical, and write nothing beside the kept steps directory. (decision: D4, round 1) (constraint: the README and the steps are not part of the Init commit) (evidence: setup/init.go) (assumption: none) (source: request)
- Features outside the Kogen layout and every other behavior stay as they are: no change to Quint, runner support or phase behavior. (decision: D5, round 1) (constraint: no new option, setting, comment or fallback) (evidence: setup/init_spec.go; README.md) (assumption: none) (source: request)
- New Cucumber steps use {timeout: -1} and spawn their child process with no deadline. (decision: D6, round 1) (constraint: no child process deadlines in the new steps) (evidence: features/steps/k-setup-bridge-keeps-existing-steps-readme__init.js) (assumption: none) (source: request)

## Source comparison
- Intent feature with shared bindings and a project-owned README is kept and qualified, with the same acceptance as the feature beside the steps: addressed by scenario 1 (paired real Init fixtures differing only in feature location).
- Runner priority and existing sibling bindings preserved: addressed by scenarios 2 and 3.
- Refusal to overwrite unrelated files when there is no binding; inactive files, arbitrary JavaScript elsewhere and local untracked files do not qualify: addressed by scenarios 4 and 5.
- Stay within this case: addressed by scenario 6 (a feature outside the Kogen layout still gets the bridge).
- `{timeout: -1}` and no child process deadlines: addressed by the step file.

## Tests
- A committed Intent feature with shared bindings keeps `features/steps`, qualifies it and leaves README and steps byte-identical, matching the feature-beside-steps fixture: paired real Init fixtures, scenario 1 (scenario)
- Bindings beside the Intent feature keep priority over the shared directory: scenario 2 (regression)
- An existing project Cucumber runner keeps priority over the shared bindings: scenario 3 (regression)
- Inactive files and JavaScript elsewhere leave the bridge refused with the README untouched: scenario 4 (regression)
- A local untracked JavaScript file does not qualify: scenario 5 (regression)
- A feature outside the Kogen layout still gets the bridge: scenario 6 (regression)
- Existing Init and discovery tests stay green: existing setup package tests (existing)

## Feasibility
- evidence: {"id":"observer","kind":"observer","inputs":["features/steps/reuse-shared-bindings-for-intent-features__init.js"],"observers":["features/steps/reuse-shared-bindings-for-intent-features__init.js"],"checks":[{"name":"good","command":"node features/steps/reuse-shared-bindings-for-intent-features__init.js good","exit":0,"output":"accepted\n"},{"name":"bad","command":"node features/steps/reuse-shared-bindings-for-intent-features__init.js bad","exit":1,"output":"rejected\n"}]}
