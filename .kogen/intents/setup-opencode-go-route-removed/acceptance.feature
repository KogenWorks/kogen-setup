Feature: Remove obsolete OpenCode Go initialization route handling

  This feature verifies that OpenCode Go initialization route handling is removed from setup/init_route.go, setup/init_route_test.go, and features/steps/provider-init-qualify.js while preserving the four supported routes and their tests.

  Scenario: Key-based routes use the standard effort levels.
    Given setup-opencode-go-route-removed: the init route file exists
    When setup-opencode-go-route-removed: the init route file and setup tests are checked
    Then setup-opencode-go-route-removed: the init route file removes opencode handling and setup tests pass

  Scenario: The route persistence test covers Claude Code without OpenCode Go.
    Given setup-opencode-go-route-removed: the route persistence test file exists
    When setup-opencode-go-route-removed: the route persistence test file and targeted test are checked
    Then setup-opencode-go-route-removed: the route persistence test excludes OpenCode Go and keeps the passing Claude Code test

  Scenario: Provider initialization qualification excludes the removed route.
    Given setup-opencode-go-route-removed: the provider qualification script exists
    When setup-opencode-go-route-removed: the provider qualification script is checked and run
    Then setup-opencode-go-route-removed: the provider qualification script qualifies only the four supported routes
