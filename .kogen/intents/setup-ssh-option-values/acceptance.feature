Feature: Classify SSH destinations after separate option values
  This feature corrects the reported classifier results for
  initContactsRemoteHost("ssh -o ControlPath=/tmp/sock example.com") and
  initContactsRemoteHost("ssh -o BatchMode=yes localhost").

  Scenario: ControlPath does not hide a remote SSH destination
    When setup-ssh-option-values: the classifier reads "ssh -o ControlPath=/tmp/sock example.com"
    Then setup-ssh-option-values: the remote-host result is true

  Scenario: BatchMode does not make loopback SSH remote
    When setup-ssh-option-values: the classifier reads "ssh -o BatchMode=yes localhost"
    Then setup-ssh-option-values: the remote-host result is false

  Scenario: Port operand is skipped as a word rather than as a number
    When setup-ssh-option-values: the classifier reads "ssh -p port localhost"
    Then setup-ssh-option-values: the remote-host result is false

  Scenario: A jump host does not make a loopback destination remote
    When setup-ssh-option-values: the classifier reads "ssh -J jump.example.com localhost"
    Then setup-ssh-option-values: the remote-host result is false

  Scenario: A forwarding operand is not the SSH destination
    When setup-ssh-option-values: the classifier reads "ssh -W localhost:80 localhost"
    Then setup-ssh-option-values: the remote-host result is false

  Scenario: Existing login-name option still skips its operand
    When setup-ssh-option-values: the classifier reads "ssh -l localhost example.com"
    Then setup-ssh-option-values: the remote-host result is true

  Scenario: Value-less SSH switch keeps the destination
    When setup-ssh-option-values: the classifier reads "ssh -v user@example.invalid"
    Then setup-ssh-option-values: the remote-host result is true

  Scenario Outline: Classify the destination in <command>
    When setup-ssh-option-values: the classifier reads "<command>"
    Then setup-ssh-option-values: the remote-host result is <remote>

    Examples:
      | command                               | remote |
      | ssh -p 2222 example.com                | true   |
      | ssh -J localhost example.com           | true   |
      | ssh -b 127.0.0.1 example.com           | true   |
      | ssh -b 192.0.2.1 localhost             | false  |
      | ssh -c aes128-ctr example.com          | true   |
      | ssh -c aes128-ctr localhost            | false  |
      | ssh -W localhost:80 example.com        | true   |
      | ssh -L 8080:localhost:80 example.com   | true   |
      | ssh -L 8080:localhost:80 localhost     | false  |
      | ssh -R 8080:localhost:80 example.com   | true   |
      | ssh -R 8080:localhost:80 localhost     | false  |
      | ssh -D 127.0.0.1:1080 example.com      | true   |
      | ssh -D 127.0.0.1:1080 localhost        | false  |
      | ssh -i /path/to/key user@example.com   | true   |
      | ssh -i keyfile localhost               | false  |
      | ssh -F /tmp/ssh_config example.com     | true   |
      | ssh -F /tmp/ssh_config localhost       | false  |
      | ssh -l user localhost                 | false  |
