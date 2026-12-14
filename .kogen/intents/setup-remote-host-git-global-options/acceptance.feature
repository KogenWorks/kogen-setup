Feature: Git global options before the subcommand

  This feature checks that remote host detection reads the git subcommand after leading git global options and keeps local and non-network git commands local.

  Scenario: A directory option before fetch of a remote URL
    When setup-remote-host-git-global-options: remote host detection runs on "git -C sub fetch https://example.com/repo.git"
    Then setup-remote-host-git-global-options: the command contacts a remote host

  Scenario: A config option before ls-remote of a remote URL
    When setup-remote-host-git-global-options: remote host detection runs on "git -c core.sshCommand=ssh ls-remote https://example.com/repo.git"
    Then setup-remote-host-git-global-options: the command contacts a remote host

  Scenario: An equals git-dir option before pull of a named remote
    Given setup-remote-host-git-global-options: the git remotes are "origin"
    When setup-remote-host-git-global-options: remote host detection runs on "git --git-dir=.git pull origin"
    Then setup-remote-host-git-global-options: the command contacts a remote host

  Scenario: A separate-value git-dir option before clone of a remote URL
    When setup-remote-host-git-global-options: remote host detection runs on "git --git-dir .git clone https://example.com/repo.git copy"
    Then setup-remote-host-git-global-options: the command contacts a remote host

  Scenario: A separate-value work-tree option before fetch of an scp-style remote
    When setup-remote-host-git-global-options: remote host detection runs on "git --work-tree wt fetch git@example.com:o/r.git"
    Then setup-remote-host-git-global-options: the command contacts a remote host

  Scenario: An equals work-tree option before pull of a remote URL
    When setup-remote-host-git-global-options: remote host detection runs on "git --work-tree=wt pull https://example.com/repo.git main"
    Then setup-remote-host-git-global-options: the command contacts a remote host

  Scenario: Flag options before clone of a remote URL
    When setup-remote-host-git-global-options: remote host detection runs on "git --no-pager --bare clone https://example.com/repo.git copy"
    Then setup-remote-host-git-global-options: the command contacts a remote host

  Scenario: Several global options before fetch of a remote
    When setup-remote-host-git-global-options: remote host detection runs on "git -C sub -c core.sshCommand=ssh --no-pager fetch git@example.com:o/r.git"
    Then setup-remote-host-git-global-options: the command contacts a remote host

  Scenario: Global options after a transparent prefix and inside a substitution
    When setup-remote-host-git-global-options: remote host detection runs on "echo $(sudo git -C sub fetch https://example.com/repo.git)"
    Then setup-remote-host-git-global-options: the command contacts a remote host

  Scenario: A non-network git command with a directory option stays local
    When setup-remote-host-git-global-options: remote host detection runs on "git -C sub status"
    Then setup-remote-host-git-global-options: the command does not contact a remote host

  Scenario: Fetch of a local path with a directory option stays local
    When setup-remote-host-git-global-options: remote host detection runs on "git -C sub fetch ./local"
    Then setup-remote-host-git-global-options: the command does not contact a remote host

  Scenario: ls-remote of a local path with a config option stays local
    When setup-remote-host-git-global-options: remote host detection runs on "git -c core.sshCommand=ssh ls-remote ./repo"
    Then setup-remote-host-git-global-options: the command does not contact a remote host

  Scenario: Pull of a name that is not a remote stays local
    When setup-remote-host-git-global-options: remote host detection runs on "git --git-dir=.git pull origin"
    Then setup-remote-host-git-global-options: the command does not contact a remote host

  Scenario: An option value that spells a subcommand is not the subcommand
    When setup-remote-host-git-global-options: remote host detection runs on "git -C fetch status https://example.com/repo.git"
    Then setup-remote-host-git-global-options: the command does not contact a remote host
