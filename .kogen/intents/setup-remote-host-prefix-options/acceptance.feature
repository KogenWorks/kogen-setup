Feature: Recognize wrapper flags in Init remote-host detection

  Scenario: Sudo run-as user wraps a remote URL
    When setup-remote-host-prefix-options: remote host detection classifies "sudo -u deploy curl https://example.com/health"
    Then setup-remote-host-prefix-options: remote host detection returns true

  Scenario: Sudo preserve environment wraps a named fetch
    When setup-remote-host-prefix-options: remote host detection classifies "sudo -E git fetch origin"
    Then setup-remote-host-prefix-options: remote host detection returns true

  Scenario: Command with default path wraps a remote URL
    When setup-remote-host-prefix-options: remote host detection classifies "command -p curl https://example.com/health"
    Then setup-remote-host-prefix-options: remote host detection returns true

  Scenario: Sudo run-as user wraps loopback
    When setup-remote-host-prefix-options: remote host detection classifies "sudo -u deploy curl http://127.0.0.1:8080/health"
    Then setup-remote-host-prefix-options: remote host detection returns false

  Scenario: Command with default path wraps a local fetch
    When setup-remote-host-prefix-options: remote host detection classifies "command -p git fetch ./local"
    Then setup-remote-host-prefix-options: remote host detection returns false

  Scenario: Time portable output wraps a remote URL
    When setup-remote-host-prefix-options: remote host detection classifies "time -p curl https://example.com/health"
    Then setup-remote-host-prefix-options: remote host detection returns true

  Scenario: Time portable output wraps loopback
    When setup-remote-host-prefix-options: remote host detection classifies "time -p curl http://127.0.0.1:8080/health"
    Then setup-remote-host-prefix-options: remote host detection returns false

  Scenario: Sudo combines value-taking options and switches
    When setup-remote-host-prefix-options: remote host detection classifies "sudo -g deploy -C 3 -h example.com -E -H -n curl https://example.com/health"
    Then setup-remote-host-prefix-options: remote host detection returns true

  Scenario: Sudo host option is not a target of the wrapped command
    When setup-remote-host-prefix-options: remote host detection classifies "sudo -h example.com curl http://127.0.0.1:8080/health"
    Then setup-remote-host-prefix-options: remote host detection returns false

  Scenario: All three wrappers accept end-of-options markers
    When setup-remote-host-prefix-options: remote host detection classifies "time -- command -- sudo -- curl https://example.com/health"
    Then setup-remote-host-prefix-options: remote host detection returns true

  Scenario: A sudo option value is not a command
    When setup-remote-host-prefix-options: remote host detection classifies "sudo -u curl echo https://example.com/health"
    Then setup-remote-host-prefix-options: remote host detection returns false

  Scenario: Command lookup is not wrapped execution
    When setup-remote-host-prefix-options: remote host detection classifies "command -v curl https://example.com/health"
    Then setup-remote-host-prefix-options: remote host detection returns false

  Scenario: Bare named fetch retains its classification
    When setup-remote-host-prefix-options: remote host detection classifies "git fetch origin"
    Then setup-remote-host-prefix-options: remote host detection returns false
