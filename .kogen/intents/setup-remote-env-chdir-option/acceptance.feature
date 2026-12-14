Feature: Classify the command wrapped by env with a directory option
  Scenario: Separate short option wraps a remote command
    Then setup-remote-env-chdir-option: classifying "env -C /tmp curl https://example.com" returns true

  Scenario: Separate long option wraps a remote command
    Then setup-remote-env-chdir-option: classifying "env --chdir /tmp curl https://example.com" returns true

  Scenario: Separate short option wraps a loopback command
    Then setup-remote-env-chdir-option: classifying "env -C /tmp curl http://127.0.0.1:8080/health" returns false

  Scenario: Separate long option wraps a loopback command
    Then setup-remote-env-chdir-option: classifying "env --chdir /tmp curl http://127.0.0.1:8080/health" returns false

  Scenario: Attached short option wraps a remote command
    Then setup-remote-env-chdir-option: classifying "env -C/tmp curl https://example.com" returns true

  Scenario: Attached long option wraps a remote command
    Then setup-remote-env-chdir-option: classifying "env --chdir=/tmp curl https://example.com" returns true

  Scenario: Attached short option wraps a loopback command
    Then setup-remote-env-chdir-option: classifying "env -C/tmp curl http://127.0.0.1:8080/health" returns false

  Scenario: Attached long option wraps a loopback command
    Then setup-remote-env-chdir-option: classifying "env --chdir=/tmp curl http://127.0.0.1:8080/health" returns false

  Scenario: Continue after the env option terminator
    Then setup-remote-env-chdir-option: classifying "env -C /tmp -- curl https://example.com" returns true

  Scenario: Stop scanning env options at the terminator
    Then setup-remote-env-chdir-option: classifying "env -C /tmp -- -i curl https://example.com" returns false
