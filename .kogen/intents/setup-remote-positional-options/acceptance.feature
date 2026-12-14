Feature: Classify positional hosts after command options

  Scenario: SSH identity path before a remote destination
    When setup-remote-positional-options: the classifier reads "ssh -i /path/to/key user@example.com"
    Then setup-remote-positional-options: the remote-host result is true

  Scenario: SSH config path before a remote destination
    When setup-remote-positional-options: the classifier reads "ssh -F /tmp/ssh_config example.com"
    Then setup-remote-positional-options: the remote-host result is true

  Scenario: SSH login name before a remote destination
    When setup-remote-positional-options: the classifier reads "ssh -l localhost example.com"
    Then setup-remote-positional-options: the remote-host result is true

  Scenario: Ping interface option before a remote destination
    When setup-remote-positional-options: the classifier reads "ping -I localhost example.com"
    Then setup-remote-positional-options: the remote-host result is true

  Scenario: SSH identity filename before a loopback destination
    When setup-remote-positional-options: the classifier reads "ssh -i keyfile localhost"
    Then setup-remote-positional-options: the remote-host result is false

  Scenario: SSH config path before a loopback destination
    When setup-remote-positional-options: the classifier reads "ssh -F /tmp/ssh_config localhost"
    Then setup-remote-positional-options: the remote-host result is false

  Scenario: Ping interface name before a loopback destination
    When setup-remote-positional-options: the classifier reads "ping -I eth0 127.0.0.1"
    Then setup-remote-positional-options: the remote-host result is false

  Scenario: Nc source address before a remote destination
    When setup-remote-positional-options: the classifier reads "nc -s 127.0.0.1 example.invalid 443"
    Then setup-remote-positional-options: the remote-host result is true

  Scenario: Nc source address before a loopback destination
    When setup-remote-positional-options: the classifier reads "nc -s 192.0.2.1 localhost 80"
    Then setup-remote-positional-options: the remote-host result is false

  Scenario: Telnet login name before a remote destination
    When setup-remote-positional-options: the classifier reads "telnet -l localhost example.invalid 23"
    Then setup-remote-positional-options: the remote-host result is true

  Scenario: Telnet login name before a loopback destination
    When setup-remote-positional-options: the classifier reads "telnet -l user localhost 23"
    Then setup-remote-positional-options: the remote-host result is false

  Scenario: Value-less SSH option leaves the host visible
    When setup-remote-positional-options: the classifier reads "ssh -v user@example.invalid"
    Then setup-remote-positional-options: the remote-host result is true

  Scenario Outline: Preserve classification without options for <command>
    When setup-remote-positional-options: the classifier reads "<command>"
    Then setup-remote-positional-options: the remote-host result is <remote>

    Examples:
      | command                      | remote |
      | ssh user@example.invalid     | true   |
      | ssh user@localhost           | false  |
      | ping example.invalid         | true   |
      | ping 127.0.0.1               | false  |
      | nc example.invalid 443       | true   |
      | nc localhost 80              | false  |
      | telnet example.invalid 23    | true   |
      | telnet localhost 23          | false  |
