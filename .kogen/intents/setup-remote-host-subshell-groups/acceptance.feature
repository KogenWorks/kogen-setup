Feature: Classify remote commands in shell groups

  Scenario: Remote curl in a subshell
    When setup-remote-host-subshell-groups: the classifier reads "(curl https://example.com)"
    Then setup-remote-host-subshell-groups: the remote-host result is true

  Scenario: Remote git clone in a subshell
    When setup-remote-host-subshell-groups: the classifier reads "(git clone https://github.com/org/repo.git)"
    Then setup-remote-host-subshell-groups: the remote-host result is true

  Scenario: Remote curl in a brace group
    When setup-remote-host-subshell-groups: the classifier reads "{ curl https://example.com; }"
    Then setup-remote-host-subshell-groups: the remote-host result is true

  Scenario: Remote ssh in a subshell
    When setup-remote-host-subshell-groups: the classifier reads "(ssh user@example.com id)"
    Then setup-remote-host-subshell-groups: the remote-host result is true

  Scenario: IPv4 loopback curl in a subshell
    When setup-remote-host-subshell-groups: the classifier reads "(curl http://127.0.0.1:4000)"
    Then setup-remote-host-subshell-groups: the remote-host result is false

  Scenario: Localhost curl in a brace group
    When setup-remote-host-subshell-groups: the classifier reads "{ curl http://localhost:4000; }"
    Then setup-remote-host-subshell-groups: the remote-host result is false
