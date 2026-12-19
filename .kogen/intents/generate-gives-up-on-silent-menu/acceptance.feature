Feature: generate gives up on a menu that never answers
  This feature runs the built kogen-setup generate subcommand against local menu servers with an injected 1s fetch time.

  Scenario: A silent menu is given up on
    Given generate-gives-up-on-silent-menu: a local menu server that accepts connections and never writes
    When generate-gives-up-on-silent-menu: generate runs against that menu with an injected 1s fetch time
    Then generate-gives-up-on-silent-menu: generate exits non-zero, names the menu address and the time waited, and creates no app folder

  Scenario: A menu that stops part-way is given up on
    Given generate-gives-up-on-silent-menu: a local menu server that sends headers and part of the body and then nothing
    When generate-gives-up-on-silent-menu: generate runs against that menu with an injected 1s fetch time
    Then generate-gives-up-on-silent-menu: generate exits non-zero, names the menu address and the time waited, and creates no app folder

  Scenario: A menu that answers still works
    Given generate-gives-up-on-silent-menu: a local menu server that answers with a valid recipe
    When generate-gives-up-on-silent-menu: generate runs against that menu with an injected 1s fetch time
    Then generate-gives-up-on-silent-menu: generate exits 0 and creates the app folder
