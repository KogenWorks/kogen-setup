Feature: Recognize path-qualified commands in remote host checks
  This feature classifies command text without executing it.

  Scenario: An absolute curl path targets a remote host
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/curl https://example.com"
    Then setup-remote-host-path-qualified-commands: it returns true

  Scenario: An absolute wget path targets a remote host
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/wget https://example.com"
    Then setup-remote-host-path-qualified-commands: it returns true

  Scenario: An absolute ssh path targets a remote host
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/ssh example.com"
    Then setup-remote-host-path-qualified-commands: it returns true

  Scenario: An absolute git path clones a remote repository
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/git clone https://example.com/repo.git"
    Then setup-remote-host-path-qualified-commands: it returns true

  Scenario: An absolute ping path targets a remote host
    When setup-remote-host-path-qualified-commands: the detector classifies "/bin/ping example.com"
    Then setup-remote-host-path-qualified-commands: it returns true

  Scenario: A relative nc path targets a remote host
    When setup-remote-host-path-qualified-commands: the detector classifies "./nc example.com 443"
    Then setup-remote-host-path-qualified-commands: it returns true

  Scenario: An absolute telnet path targets a remote host
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/telnet example.com 23"
    Then setup-remote-host-path-qualified-commands: it returns true

  Scenario: An absolute env path wraps remote curl
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/env curl https://example.com"
    Then setup-remote-host-path-qualified-commands: it returns true

  Scenario: An absolute sudo path wraps remote ssh
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/sudo ssh example.com"
    Then setup-remote-host-path-qualified-commands: it returns true

  Scenario: A command path wraps a time path and a curl path
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/command /usr/bin/time /usr/bin/curl https://example.com"
    Then setup-remote-host-path-qualified-commands: it returns true

  Scenario: Absolute curl targets localhost
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/curl http://localhost:8080/health"
    Then setup-remote-host-path-qualified-commands: it returns false

  Scenario: Absolute env and wget target 127.0.0.1
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/env /usr/bin/wget http://127.0.0.1:8080/health"
    Then setup-remote-host-path-qualified-commands: it returns false

  Scenario: Absolute sudo and ssh target IPv6 loopback
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/sudo /usr/bin/ssh ::1"
    Then setup-remote-host-path-qualified-commands: it returns false

  Scenario: Absolute command and time wrap a ping to 0.0.0.0
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/command /usr/bin/time /bin/ping 0.0.0.0"
    Then setup-remote-host-path-qualified-commands: it returns false

  Scenario: Absolute nc targets localhost
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/nc localhost 80"
    Then setup-remote-host-path-qualified-commands: it returns false

  Scenario: Absolute telnet targets localhost
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/telnet localhost 23"
    Then setup-remote-host-path-qualified-commands: it returns false

  Scenario: Absolute git clones a local repository
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/git clone ./repo"
    Then setup-remote-host-path-qualified-commands: it returns false

  Scenario: Absolute git clones from a loopback host
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/git clone http://localhost:8080/repo.git"
    Then setup-remote-host-path-qualified-commands: it returns false

  Scenario: Absolute curl targets a file URL
    When setup-remote-host-path-qualified-commands: the detector classifies "/usr/bin/curl file:///tmp/x"
    Then setup-remote-host-path-qualified-commands: it returns false

  Scenario: A quoted executable path is not recognized
    When setup-remote-host-path-qualified-commands: the detector classifies "'/usr/bin/curl' https://example.com"
    Then setup-remote-host-path-qualified-commands: it returns false

  Scenario: A quoted wrapper path component is not recognized
    When setup-remote-host-path-qualified-commands: the detector classifies "'/usr/bin'/env curl https://example.com"
    Then setup-remote-host-path-qualified-commands: it returns false

  Scenario: A command path used as an assignment value is not invoked
    When setup-remote-host-path-qualified-commands: the detector classifies "FOO=/usr/bin/curl echo https://example.com"
    Then setup-remote-host-path-qualified-commands: it returns false
