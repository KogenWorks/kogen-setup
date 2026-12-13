# Validate expansions before shell assignment

Slug: validate-expansions-before-shell-assignment
Model: not applicable — the change is a stateless lexical rule in a text scanner
Acceptance:
- .kogen/intents/validate-expansions-before-shell-assignment/acceptance.feature
- features/steps/validate-expansions-before-shell-assignment__validate.js
- features/steps/validate-expansions-before-shell-assignment__driver/main.go

When Init validates a proposed setup, fix or check command against a known init environment, `initUnsetVariables` in `setup/init_unset_variable.go` wrongly refuses an optional `+` or `:+` expansion, and wrongly accepts a missing variable used for its length (`${#NAME}`) and a missing variable read on the right-hand side of its own first assignment (`NAME=$NAME`). After this change, with the environment containing only SET_ONE=1, `echo "${UNSET_ONE:+--flag}"` is accepted, while `echo "${#UNSET_ONE}"` and `UNSET_ONE=$UNSET_ONE sh -c true` each report UNSET_ONE through Validate. Assigned and supplied values, defaults, comments, quoting, special parameters and the unknown-environment case behave as they do now. Validation stays a static scan and never runs a user command. The change is confined to `setup/init_unset_variable.go` and `setup/init_unset_variable_test.go`; Validate's problem text is unchanged, and no code comments, options or fallbacks are added.

## Decisions
- A `${NAME+word}` or `${NAME:+word}` expansion may be absent, so it is not reported; `${NAME:?word}`, `${NAME#x}` and every other form that reads the value remain reported. (decision: D1, round 1) (evidence: setup/init_unset_variable.go; setup/init_unset_variable_test.go) (source: request)
- `${#NAME}` reads NAME for its length, so a NAME not set in the environment and not assigned earlier is reported; `${#}` stays the special parameter and is never reported. (decision: D2, round 1) (constraint: ${#SET_ONE} is not reported) (evidence: setup/init_unset_variable.go) (source: request)
- A variable read on the right-hand side of an assignment before that assignment's first completion is reported; the assigned name counts as set only from the end of that assignment word onward, so a later reference, a repeated assignment of the same name and an assignment such as `UNSET_ONE=x UNSET_ONE=$UNSET_ONE` are unaffected. A command substitution on the right-hand side, such as `UNSET_ONE=$(echo $UNSET_ONE)`, is read before the assignment as well. (decision: D3, round 1) (evidence: setup/init_unset_variable.go) (assumption: Command substitution on the right-hand side is treated as part of the assignment word, matching /bin/sh -u, which fails on UNSET_ONE=$(echo $UNSET_ONE).) (source: request)
- Each missing variable is reported once, in order of first refused reference, as before; the existing problem text is unchanged. (decision: D4, round 1) (constraint: reported once each, in order) (evidence: setup/init_unset_variable.go; setup/init_unset_variable_test.go) (source: request)
- Previously assigned and supplied values, defaults (`-`, `=`, `:-`, `:=`), comments, quoting, special parameters, the `for` loop variable and the unknown-environment case (nil Env turns the rule off) are preserved exactly. (decision: D5, round 1) (evidence: setup/init_unset_variable.go; setup/init_unset_variable_test.go; setup/init.go) (source: request)
- The scanner stays a static text scan and never executes a user command to inspect it. (decision: D6, round 1) (constraint: no execution of user commands) (evidence: setup/init_unset_variable.go) (source: request)

## Source comparison
- Request: optional `+` and `:+` expansions may be absent: addressed by D1 and scenario "An optional plus expansion may be absent".
- Request: a missing variable used for length is reported: addressed by D2 and scenario "A missing variable used for its length is reported".
- Request: a missing variable read on the right-hand side before its first assignment is reported once, in order: addressed by D3, D4 and scenarios "A missing variable read on the right-hand side of its first assignment is reported" and "A variable still unset where it is read is reported once in order".
- Request: preserve previously assigned and supplied values, defaults, comments, quoting, special parameters and the unknown-environment case: addressed by D5 and the scenarios "Assigned and supplied values, defaults, comments, quoting and special parameters are not reported" and "An unknown init environment reports nothing".
- Request: keep validation static: addressed by D6; the scenarios only call Validate.
- Request: no comments, fallbacks or options: the change adds none.
- The request's host Decisions listing (modules before library, no AGENTS.md/GEMINI.md, no hard limits, setup covers stack.menu stacks) is unrelated to this change and adds no behavior.

## Tests
- Optional `+` and `:+` expansions are not reported: add cases to the table of `TestValidateUnsetVariables` in `setup/init_unset_variable_test.go` (unit)
- `${#NAME}` of a missing variable is reported, `${#SET_ONE}` and `${#}` are not: add cases to the same table (unit)
- A missing variable read on the right-hand side of its first assignment is reported, once and in order, and earlier assignments still count: add cases to the same table (unit)
- The existing cases of the table keep passing unchanged, including `${UNSET_ONE:?missing}`, defaults, comments, quoting and special parameters: existing `TestValidateUnsetVariables`, `TestInitUnsetVariablesCommentEndsAtNewline`, `TestValidateUnsetVariableEmptyEnvAndHome` and `TestInitRefusesUnsetVariablesInCommands` (existing)
- The requested behavior through Validate for setup, fix and check commands and for an unknown environment: the acceptance scenarios (scenario)

## Feasibility
- none
