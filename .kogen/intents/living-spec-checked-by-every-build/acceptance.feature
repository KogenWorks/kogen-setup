Feature: Living behavioral specification checked on every Build
  This feature verifies that the repository carries a zero-dependency living specification under spec/, runs all 21 offline scenarios through sh spec/check.sh, reuses the warm Go test cache in under 2 seconds, rejects invalid feature files and broken assertions, wires the spec check into .kogen/project.yaml, and updates the hash recorded by setup-make-check-entry.

  Scenario: Living spec runs all 21 scenarios offline and is wired into .kogen/project.yaml
    Then living-spec-checked-by-every-build: the living spec script "spec/check.sh" is executable, runs offline, and passes all 21 scenarios across the three feature files
    And living-spec-checked-by-every-build: "spec/check.sh" reuses the warm Go test cache from go-test and finishes in under 2 seconds
    And living-spec-checked-by-every-build: "spec/spec_test.go" fails on unexpected lines before Feature or a scenario step, missing Then, unbound steps, and broken assertions
    And living-spec-checked-by-every-build: "spec/README.md" explains why no separate Quint model runs and the three prose files cover init recovery, discovery, and generate
    And living-spec-checked-by-every-build: "spec/spec_test.go" has no comments or TODOs and "go.mod", "go.sum", and "Makefile" are unchanged
    And living-spec-checked-by-every-build: ".kogen/project.yaml" registers the "spec" check running "sh spec/check.sh" after "go-test" with SHA-256 "8d69c6052fb743cc91fda9eb509678b3ec3aaddfdc149667d7fab98d4d312270"

  Scenario: Earlier Intent setup-make-check-entry records the updated project configuration hash
    Then living-spec-checked-by-every-build: "features/steps/setup-make-check-entry__make-check.js" records SHA-256 "8d69c6052fb743cc91fda9eb509678b3ec3aaddfdc149667d7fab98d4d312270"
