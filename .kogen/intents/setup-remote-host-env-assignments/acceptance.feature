Feature: Environment assignments before the command name

  This feature checks that remote host detection skips leading environment assignments and env flags and assignments before the command name, and keeps loopback and local targets local.

  Scenario: A leading assignment before git fetch of a remote URL
    When setup-remote-host-env-assignments: remote host detection runs on "GIT_TERMINAL_PROMPT=0 git fetch https://example.com/repo.git"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: A leading assignment before wget of a remote URL
    When setup-remote-host-env-assignments: remote host detection runs on "FOO=bar wget https://example.com/file"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: Several leading assignments before curl of a remote URL
    When setup-remote-host-env-assignments: remote host detection runs on "A=1 B_2=x curl https://example.com/health"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: A leading assignment with a quoted value before curl of a remote URL
    When setup-remote-host-env-assignments: remote host detection runs on "FOO=\"a b\" curl https://example.com/health"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: A leading assignment before pull of a named remote
    Given setup-remote-host-env-assignments: the git remotes are "origin"
    When setup-remote-host-env-assignments: remote host detection runs on "GIT_TERMINAL_PROMPT=0 git pull origin"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: env with an assignment before curl of a remote URL
    When setup-remote-host-env-assignments: remote host detection runs on "env FOO=1 curl https://example.com/health"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: env with -u and a name before curl of a remote URL
    When setup-remote-host-env-assignments: remote host detection runs on "env -u FOO curl https://example.com/health"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: env with --unset and a separate name before curl of a remote URL
    When setup-remote-host-env-assignments: remote host detection runs on "env --unset FOO curl https://example.com/health"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: env with --unset=NAME before curl of a remote URL
    When setup-remote-host-env-assignments: remote host detection runs on "env --unset=FOO curl https://example.com/health"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: env with -i before curl of a remote URL
    When setup-remote-host-env-assignments: remote host detection runs on "env -i curl https://example.com/health"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: env with -0 before curl of a remote URL
    When setup-remote-host-env-assignments: remote host detection runs on "env -0 curl https://example.com/health"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: env with flags and assignments before curl of a remote URL
    When setup-remote-host-env-assignments: remote host detection runs on "env -i -u FOO BAR=2 curl https://example.com/health"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: An assignment before env with an assignment before wget of a remote URL
    When setup-remote-host-env-assignments: remote host detection runs on "FOO=1 env BAR=2 wget https://example.com/file"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: A leading assignment inside a command substitution
    When setup-remote-host-env-assignments: remote host detection runs on "echo $(FOO=1 curl https://example.com/health)"
    Then setup-remote-host-env-assignments: the command contacts a remote host

  Scenario: A leading assignment before curl of a loopback URL stays local
    When setup-remote-host-env-assignments: remote host detection runs on "FOO=1 curl http://127.0.0.1:4000/health"
    Then setup-remote-host-env-assignments: the command does not contact a remote host

  Scenario: A leading assignment before git fetch of a local path stays local
    When setup-remote-host-env-assignments: remote host detection runs on "GIT_TERMINAL_PROMPT=0 git fetch ./local"
    Then setup-remote-host-env-assignments: the command does not contact a remote host

  Scenario: env with an assignment before curl of a localhost URL stays local
    When setup-remote-host-env-assignments: remote host detection runs on "env FOO=1 curl http://localhost:4000/health"
    Then setup-remote-host-env-assignments: the command does not contact a remote host

  Scenario: env with -u and a name before curl of a loopback URL stays local
    When setup-remote-host-env-assignments: remote host detection runs on "env -u FOO curl http://127.0.0.1:4000/health"
    Then setup-remote-host-env-assignments: the command does not contact a remote host

  Scenario: A leading assignment before pull of a name that is not a remote stays local
    When setup-remote-host-env-assignments: remote host detection runs on "GIT_TERMINAL_PROMPT=0 git pull origin"
    Then setup-remote-host-env-assignments: the command does not contact a remote host

  Scenario: A word that is not an assignment name is the command
    When setup-remote-host-env-assignments: remote host detection runs on "1FOO=bar curl https://example.com/health"
    Then setup-remote-host-env-assignments: the command does not contact a remote host

  Scenario: A quoted assignment-like word is the command
    When setup-remote-host-env-assignments: remote host detection runs on "'FOO=1' curl https://example.com/health"
    Then setup-remote-host-env-assignments: the command does not contact a remote host

  Scenario: Assignments alone name no command
    When setup-remote-host-env-assignments: remote host detection runs on "FOO=1 BAR=2"
    Then setup-remote-host-env-assignments: the command does not contact a remote host
