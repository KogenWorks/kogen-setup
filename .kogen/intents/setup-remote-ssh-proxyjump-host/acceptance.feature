Feature: Recognize remote SSH jump hosts

  Scenario: Remote jump with a loopback destination
    When setup-remote-ssh-proxyjump-host: the classifier reads "ssh -J jump.example.com 127.0.0.1 true"
    Then setup-remote-ssh-proxyjump-host: the remote-host result is true

  Scenario: Remote hop after a loopback hop
    When setup-remote-ssh-proxyjump-host: the classifier reads "ssh -J 127.0.0.1,jump.example.com 127.0.0.1 true"
    Then setup-remote-ssh-proxyjump-host: the remote-host result is true

  Scenario: Remote jump with login and port
    When setup-remote-ssh-proxyjump-host: the classifier reads "ssh -J user@jump.example.com:2222 127.0.0.1 true"
    Then setup-remote-ssh-proxyjump-host: the remote-host result is true

  Scenario: Attached remote jump
    When setup-remote-ssh-proxyjump-host: the classifier reads "ssh -Jjump.example.com 127.0.0.1 true"
    Then setup-remote-ssh-proxyjump-host: the remote-host result is true

  Scenario: Loopback jump and destination
    When setup-remote-ssh-proxyjump-host: the classifier reads "ssh -J 127.0.0.1 localhost true"
    Then setup-remote-ssh-proxyjump-host: the remote-host result is false

  Scenario: Loopback chain with login and port
    When setup-remote-ssh-proxyjump-host: the classifier reads "ssh -J 127.0.0.1,user@localhost:2222 localhost true"
    Then setup-remote-ssh-proxyjump-host: the remote-host result is false

  Scenario: Attached loopback jump
    When setup-remote-ssh-proxyjump-host: the classifier reads "ssh -J127.0.0.1 localhost true"
    Then setup-remote-ssh-proxyjump-host: the remote-host result is false

  Scenario: Remote jump with a localhost destination
    When setup-remote-ssh-proxyjump-host: the classifier reads "ssh -J jump.example.com localhost"
    Then setup-remote-ssh-proxyjump-host: the remote-host result is true

  Scenario: Loopback jump with a remote destination
    When setup-remote-ssh-proxyjump-host: the classifier reads "ssh -J localhost example.com"
    Then setup-remote-ssh-proxyjump-host: the remote-host result is true
