Feature: Validate expansions before shell assignment
  This feature covers Validate of a proposed setup, fix or check command through its public
  result. The init environment is exactly SET_ONE=1, so UNSET_ONE and UNSET_TWO are not set.
  A reported variable is one that the command reads while neither the environment nor an
  earlier part of the command provides it, listed once each in order of first reference.

  Scenario Outline: An optional plus expansion may be absent
    When validate-expansions-before-shell-assignment: Validate this proposal with the init environment SET_ONE=1
      """
      {"role":"<role>","command":<command>}
      """
    Then validate-expansions-before-shell-assignment: the reported unset variables are exactly
      """
      []
      """

    Examples:
      | role  | command |
      | check | "echo \"${UNSET_ONE:+--flag}\"" |
      | check | "echo \"${UNSET_ONE+--flag}\"" |
      | check | "echo ${UNSET_ONE:+--flag} ${UNSET_TWO+--other}" |
      | setup | "echo \"${UNSET_ONE:+--flag}\"" |
      | fix   | "echo \"${UNSET_ONE:+--flag}\"" |

  Scenario Outline: A missing variable used for its length is reported
    When validate-expansions-before-shell-assignment: Validate this proposal with the init environment SET_ONE=1
      """
      {"role":"<role>","command":<command>}
      """
    Then validate-expansions-before-shell-assignment: the reported unset variables are exactly
      """
      <names>
      """

    Examples:
      | role  | command | names |
      | check | "echo \"${#UNSET_ONE}\"" | ["UNSET_ONE"] |
      | check | "echo ${#UNSET_ONE} ${#UNSET_TWO} ${#UNSET_ONE}" | ["UNSET_ONE", "UNSET_TWO"] |
      | check | "echo ${#SET_ONE} ${#}" | [] |
      | setup | "echo \"${#UNSET_ONE}\"" | ["UNSET_ONE"] |
      | fix   | "echo \"${#UNSET_ONE}\"" | ["UNSET_ONE"] |

  Scenario Outline: A missing variable read on the right-hand side of its first assignment is reported
    When validate-expansions-before-shell-assignment: Validate this proposal with the init environment SET_ONE=1
      """
      {"role":"<role>","command":<command>}
      """
    Then validate-expansions-before-shell-assignment: the reported unset variables are exactly
      """
      <names>
      """

    Examples:
      | role  | command | names |
      | check | "UNSET_ONE=$UNSET_ONE sh -c true" | ["UNSET_ONE"] |
      | check | "UNSET_ONE=\"$UNSET_ONE\" sh -c true" | ["UNSET_ONE"] |
      | check | "export UNSET_ONE=$UNSET_ONE" | ["UNSET_ONE"] |
      | check | "UNSET_ONE=$UNSET_TWO sh -c true" | ["UNSET_TWO"] |
      | check | "UNSET_ONE=$(echo $UNSET_ONE) sh -c true" | ["UNSET_ONE"] |
      | check | "UNSET_ONE=$UNSET_ONE; echo $UNSET_ONE" | ["UNSET_ONE"] |
      | check | "UNSET_ONE=$UNSET_ONE UNSET_TWO=$UNSET_TWO sh -c true" | ["UNSET_ONE", "UNSET_TWO"] |
      | check | "mkdir $UNSET_TWO; UNSET_ONE=$UNSET_ONE" | ["UNSET_TWO", "UNSET_ONE"] |
      | setup | "UNSET_ONE=$UNSET_ONE sh -c true" | ["UNSET_ONE"] |
      | fix   | "UNSET_ONE=$UNSET_ONE sh -c true" | ["UNSET_ONE"] |

  Scenario Outline: Assigned and supplied values, defaults, comments, quoting and special parameters are not reported
    When validate-expansions-before-shell-assignment: Validate this proposal with the init environment SET_ONE=1
      """
      {"role":"<role>","command":<command>}
      """
    Then validate-expansions-before-shell-assignment: the reported unset variables are exactly
      """
      []
      """

    Examples:
      | role  | command |
      | check | "SET_ONE=$SET_ONE sh -c true" |
      | check | "mkdir $SET_ONE ${SET_ONE}" |
      | check | "UNSET_ONE=x sh -c true" |
      | check | "UNSET_ONE=x UNSET_ONE=$UNSET_ONE sh -c true" |
      | check | "UNSET_ONE=x; UNSET_ONE=$UNSET_ONE" |
      | check | "export UNSET_ONE=x; mkdir \"$UNSET_ONE\"" |
      | check | "for UNSET_ONE in a b; do mkdir \"$UNSET_ONE\"; done" |
      | check | "mkdir ${UNSET_ONE:-fallback} ${UNSET_ONE-x} ${UNSET_ONE:=y} ${UNSET_TWO=z}" |
      | check | "UNSET_ONE=${UNSET_ONE:-x} sh -c true" |
      | check | "mkdir ok # $UNSET_ONE" |
      | check | "mkdir '$UNSET_ONE'" |
      | check | "mkdir \\\\$UNSET_ONE" |
      | check | "mkdir $PWD $PATH $USER $? $1 $# $@ $* $$ $! $- $0 ${1} ${#}" |
      | setup | "export UNSET_ONE=x; mkdir \"$UNSET_ONE\"" |
      | fix   | "mkdir ${UNSET_ONE:-fallback}" |

  Scenario Outline: A variable still unset where it is read is reported once in order
    When validate-expansions-before-shell-assignment: Validate this proposal with the init environment SET_ONE=1
      """
      {"role":"<role>","command":<command>}
      """
    Then validate-expansions-before-shell-assignment: the reported unset variables are exactly
      """
      <names>
      """

    Examples:
      | role  | command | names |
      | check | "mkdir ${UNSET_ONE:?missing}" | ["UNSET_ONE"] |
      | check | "mkdir $UNSET_ONE; UNSET_ONE=x" | ["UNSET_ONE"] |
      | check | "mkdir $UNSET_ONE $UNSET_TWO $UNSET_ONE" | ["UNSET_ONE", "UNSET_TWO"] |
      | check | "mkdir \"$UNSET_ONE\" $(mkdir $UNSET_TWO)" | ["UNSET_ONE", "UNSET_TWO"] |
      | check | "mkdir $UNSET_ONE # $UNSET_TWO" | ["UNSET_ONE"] |
      | setup | "mkdir $UNSET_ONE" | ["UNSET_ONE"] |
      | fix   | "mkdir $UNSET_ONE" | ["UNSET_ONE"] |

  Scenario Outline: An unknown init environment reports nothing
    When validate-expansions-before-shell-assignment: Validate this proposal with an unknown init environment
      """
      {"role":"check","command":<command>}
      """
    Then validate-expansions-before-shell-assignment: the reported unset variables are exactly
      """
      []
      """

    Examples:
      | command |
      | "echo \"${#UNSET_ONE}\"" |
      | "UNSET_ONE=$UNSET_ONE sh -c true" |
      | "mkdir $UNSET_ONE" |
