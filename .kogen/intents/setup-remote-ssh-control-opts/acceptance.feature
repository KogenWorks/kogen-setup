Feature: Classify the destination after SSH and ping option values
  The classifier reads command text without running it.

  Scenario: SSH control socket before a remote destination
    When setup-remote-ssh-control-opts: the classifier reads "ssh -S /tmp/ctl example.com"
    Then setup-remote-ssh-control-opts: the remote-host result is true

  Scenario: SSH log file before a remote destination
    When setup-remote-ssh-control-opts: the classifier reads "ssh -E /tmp/ssh.log example.com"
    Then setup-remote-ssh-control-opts: the remote-host result is true

  Scenario: Ping source address before a remote destination
    When setup-remote-ssh-control-opts: the classifier reads "ping -S 127.0.0.1 example.com"
    Then setup-remote-ssh-control-opts: the remote-host result is true

  Scenario: SSH control socket before a loopback destination
    When setup-remote-ssh-control-opts: the classifier reads "ssh -S /tmp/ctl localhost"
    Then setup-remote-ssh-control-opts: the remote-host result is false

  Scenario: SSH log file before a loopback destination
    When setup-remote-ssh-control-opts: the classifier reads "ssh -E /tmp/ssh.log 127.0.0.1"
    Then setup-remote-ssh-control-opts: the remote-host result is false

  Scenario: Ping source address before a loopback destination
    When setup-remote-ssh-control-opts: the classifier reads "ping -S 127.0.0.1 localhost"
    Then setup-remote-ssh-control-opts: the remote-host result is false
