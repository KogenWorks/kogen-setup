Feature: Classify SSH ProxyJump option hosts

  Scenario: A separate ProxyJump option names a remote jump
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -o ProxyJump=bastion.example.com localhost" reports true

  Scenario: A remote jump includes a login and port
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -o ProxyJump=user@bastion.example.com:2222 localhost" reports true

  Scenario: A remote jump follows a loopback jump
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -o ProxyJump=127.0.0.1,bastion.example.com localhost" reports true

  Scenario: An attached ProxyJump option names a remote jump
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -oProxyJump=bastion.example.com localhost" reports true

  Scenario: The ProxyJump option name is case insensitive
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -o pRoXyJuMp=bastion.example.com localhost" reports true

  Scenario: A space separates ProxyJump from its value in one option argument
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -o \"ProxyJump bastion.example.com\" localhost" reports true

  Scenario: None disables jumping
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -o ProxyJump=none localhost" reports false

  Scenario: Mixed-case none also disables jumping
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -oProxyJump=NoNe localhost" reports false

  Scenario: A loopback chain with a login and port stays local
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -o ProxyJump=127.0.0.1,user@[::1]:2222 localhost" reports false

  Scenario: A loopback jump does not hide a remote destination
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -o ProxyJump=localhost example.com" reports true

  Scenario: The existing separate jump flag still detects a remote jump
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -J jump.example.com localhost" reports true

  Scenario: The existing attached jump flag still accepts a loopback jump as local
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -J127.0.0.1 localhost true" reports false

  Scenario: An unrelated option leaves a loopback destination local
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -o BatchMode=yes localhost" reports false

  Scenario: An unrelated option leaves a remote destination remote
    Then setup-ssh-o-proxyjump-remote-host: classifying "ssh -o ControlPath=/tmp/sock example.com" reports true
