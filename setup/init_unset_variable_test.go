package setup

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestInitUnsetVariablesAssigningDefaults(t *testing.T) {
	cases := []struct {
		name    string
		command string
		want    []string
	}{
		{"colon equals", "echo ${FOO:=bar} && echo $FOO", nil},
		{"equals", "echo ${FOO=bar} && echo $FOO", nil},
		{"adjacent braced", "echo ${FOO:=bar}${FOO}", nil},
		{"equals braced", "echo ${FOO=bar}${FOO}", nil},
		{"default reference", "echo ${FOO:=$BAR} && echo $FOO", []string{"BAR"}},
		{"self reference", "echo ${FOO:=$FOO} && echo $FOO", []string{"FOO"}},
		{"nested expansion", "echo ${FOO:=${BAR:-bar}$FOO} && echo $FOO", []string{"FOO"}},
		{"colon minus", "echo ${FOO:-bar} && echo $FOO", []string{"FOO"}},
		{"minus", "echo ${FOO-bar} && echo $FOO", []string{"FOO"}},
		{"colon plus", "echo ${FOO:+bar} && echo $FOO", []string{"FOO"}},
		{"plus", "echo ${FOO+bar} && echo $FOO", []string{"FOO"}},
		{"empty default", "echo ${FOO:=} $FOO", nil},
		{"nested assignments", "echo ${FOO:=${BAR:=x}$BAR} $FOO", nil},
		{"substitution brace", "echo ${FOO:=$(echo })} $FOO", nil},
		{"earlier refusal", "echo $BAR $FOO ${FOO=bar} $BAR $FOO", []string{"BAR", "FOO"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := initUnsetVariables(tc.command, nil)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestInitUnsetVariablesAssignmentPosition(t *testing.T) {
	cases := []struct {
		name    string
		command string
		want    []string
	}{
		{"echo argument", "echo FOO=1; echo $FOO", []string{"FOO"}},
		{"make argument", "make TARGET=all && echo $TARGET", []string{"TARGET"}},
		{"builtin argument", "echo export FOO=1; echo $FOO", []string{"FOO"}},
		{"declaration boundary", "export FOO=1; make TARGET=all && echo $FOO $TARGET", []string{"TARGET"}},
		{"prefix", "FOO=1 sh -c true", nil},
		{"standalone", "FOO=1; echo $FOO", nil},
		{"later prefix", "FOO=1 BAR=$FOO sh -c true", nil},
		{"export", "export FOO=1; echo $FOO", nil},
		{"readonly", "readonly FOO=1; echo $FOO", nil},
		{"local", "local FOO=1; echo $FOO", nil},
		{"typeset", "typeset FOO=1; echo $FOO", nil},
		{"declare", "declare FOO=1; echo $FOO", nil},
		{"argument value", "echo FOO=$BAR; echo $FOO $BAR", []string{"BAR", "FOO"}},
		{"declaration value", "export FOO=$FOO; echo $FOO", []string{"FOO"}},
		{"substitution boundary", "export FOO=$(echo BAR=1); echo $BAR", []string{"BAR"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := initUnsetVariables(tc.command, nil)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestValidateUnsetVariables(t *testing.T) {
	const tail = ", which is not set in the init environment; use a literal value or a project path instead"
	env := InitContext{Env: []string{"SET_ONE=1"}}
	cases := []struct {
		command string
		names   []string
	}{
		{"echo ${UNSET_ONE+flag} ${UNSET_TWO:+flag}", nil},
		{"echo ${#UNSET_ONE} ${#UNSET_TWO} ${#UNSET_ONE}", []string{"UNSET_ONE", "UNSET_TWO"}},
		{"echo ${#SET_ONE} ${#}", nil},
		{"echo ${UNSET_ONE#x}", []string{"UNSET_ONE"}},
		{"UNSET_ONE=$UNSET_ONE sh -c true", []string{"UNSET_ONE"}},
		{"UNSET_ONE=\"$UNSET_ONE\" sh -c true", []string{"UNSET_ONE"}},
		{"export UNSET_ONE=$UNSET_ONE", []string{"UNSET_ONE"}},
		{"UNSET_ONE=$UNSET_TWO sh -c true", []string{"UNSET_TWO"}},
		{"UNSET_ONE=$(echo $UNSET_ONE) sh -c true", []string{"UNSET_ONE"}},
		{`UNSET_ONE="$(echo "hello world" $UNSET_ONE)" sh -c true`, []string{"UNSET_ONE"}},
		{`UNSET_ONE=${SET_ONE:-a $UNSET_ONE} sh -c true`, []string{"UNSET_ONE"}},
		{`UNSET_ONE=${SET_ONE:-a b} echo $UNSET_ONE`, nil},
		{"UNSET_ONE=$UNSET_ONE; echo $UNSET_ONE", []string{"UNSET_ONE"}},
		{"UNSET_ONE=$UNSET_ONE UNSET_TWO=$UNSET_TWO sh -c true", []string{"UNSET_ONE", "UNSET_TWO"}},
		{"mkdir $UNSET_TWO; UNSET_ONE=$UNSET_ONE", []string{"UNSET_TWO", "UNSET_ONE"}},
		{"UNSET_ONE=x UNSET_ONE=$UNSET_ONE sh -c true", nil},
		{"UNSET_ONE=x; UNSET_ONE=$UNSET_ONE", nil},
		{"SET_ONE=$SET_ONE sh -c true", nil},
		{"UNSET_ONE=${UNSET_ONE:-x} sh -c true", nil},
		{"mkdir $SET_ONE", nil},
		{"mkdir $UNSET_ONE", []string{"UNSET_ONE"}},
		{"UNSET_ONE=x sh -c 'true'", nil},
		{"export UNSET_ONE=x; mkdir \"$UNSET_ONE\"", nil},
		{"mkdir ${UNSET_ONE:-fallback}", nil},
		{"mkdir '$UNSET_ONE'", nil},
		{"mkdir \"$UNSET_ONE\"", []string{"UNSET_ONE"}},
		{"mkdir \"it's $UNSET_ONE\"", []string{"UNSET_ONE"}},
		{"mkdir \\$UNSET_ONE", nil},
		{"mkdir $(mkdir $UNSET_ONE)", []string{"UNSET_ONE"}},
		{"mkdir $((1 + 2)) $ $(true)", nil},
		{"mkdir $PWD $PATH $USER $? $1 $# $@ $* $$ $! $- $0 ${1} ${#}", nil},
		{"for UNSET_ONE in a b; do mkdir \"$UNSET_ONE\"; done", nil},
		{"mkdir ${UNSET_ONE-x} ${UNSET_ONE:=y} ${UNSET_TWO=z}", nil},
		{"mkdir ${SET_ONE}", nil},
		{"mkdir ${UNSET_ONE:?missing}", []string{"UNSET_ONE"}},
		{"mkdir $UNSET_ONE; UNSET_ONE=x", []string{"UNSET_ONE"}},
		{"mkdir $UNSET_ONE $UNSET_TWO $UNSET_ONE", []string{"UNSET_ONE", "UNSET_TWO"}},
		{"cd \"${UNSET_TWO}\" && mkdir $UNSET_ONE", []string{"UNSET_TWO", "UNSET_ONE"}},
		{"go test ./...", nil},
		{"mkdir ok # $UNSET_ONE", nil},
		{"mkdir ok #$UNSET_ONE ${UNSET_TWO}", nil},
		{"# $UNSET_ONE", nil},
		{"mkdir ok # UNSET_ONE=x; mkdir $UNSET_TWO", nil},
		{"mkdir $UNSET_ONE # $UNSET_TWO", []string{"UNSET_ONE"}},
		{"mkdir $UNSET_ONE; # comment", []string{"UNSET_ONE"}},
		{"mkdir $UNSET_ONE # $SET_ONE", []string{"UNSET_ONE"}},
		{"mkdir \"a # b\" $UNSET_ONE", []string{"UNSET_ONE"}},
		{"mkdir 'a # b' $UNSET_ONE", []string{"UNSET_ONE"}},
		{"mkdir \"# $UNSET_ONE\"", []string{"UNSET_ONE"}},
		{"mkdir a#b $UNSET_ONE", []string{"UNSET_ONE"}},
		{"mkdir \\# $UNSET_ONE", []string{"UNSET_ONE"}},
		{"mkdir $# ${#} $UNSET_ONE", []string{"UNSET_ONE"}},
	}
	for _, role := range []string{"setup", "fix", "check"} {
		for _, tc := range cases {
			t.Run(role+"/"+tc.command, func(t *testing.T) {
				args := map[string]any{role: []any{tc.command}}
				label := func(string) string { return role + " command " + tc.command }
				if role == "check" {
					args = map[string]any{"checks": initCheckList("t", tc.command)}
					label = func(string) string { return fmt.Sprintf("check t (%s)", tc.command) }
				}
				if role != "check" && tc.command == "go test ./..." {
					return
				}
				var want []string
				for _, name := range tc.names {
					want = append(want, label(name)+" references variable "+name+tail)
				}
				proposal, problems := Validate(args, env)
				if !reflect.DeepEqual(problems, want) || (len(want) > 0 && !reflect.DeepEqual(proposal, InitProposal{})) {
					t.Fatalf("proposal %#v problems %q, want %q", proposal, problems, want)
				}
				// A nil Env leaves the rule off.
				if _, problems := Validate(args, InitContext{}); len(problems) != 0 {
					t.Fatalf("nil Env problems: %q", problems)
				}
			})
		}
	}
}

// Validate refuses commands containing newlines, so a comment's end is only observable here.
func TestInitUnsetVariablesCommentEndsAtNewline(t *testing.T) {
	got := initUnsetVariables("mkdir ok # $UNSET_ONE\nmkdir $UNSET_TWO\n# $UNSET_THREE\nmkdir $UNSET_ONE", []string{"SET_ONE=1"})
	if want := []string{"UNSET_TWO", "UNSET_ONE"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestValidateUnsetVariableEmptyEnvAndHome(t *testing.T) {
	_, problems := Validate(map[string]any{"checks": initCheckList("t", "echo $X")}, InitContext{Env: []string{}})
	if len(problems) != 1 || !strings.Contains(problems[0], "references variable X") {
		t.Fatalf("problems %q", problems)
	}
	_, problems = Validate(map[string]any{"checks": initCheckList("t", "echo $HOME $PWD $?")}, InitContext{Env: []string{"EMPTY="}})
	want := []string{"check t (echo $HOME $PWD $?) reaches outside the project folder; use a path inside the project"}
	if !reflect.DeepEqual(problems, want) {
		t.Fatalf("problems %q", problems)
	}
	_, problems = Validate(map[string]any{"checks": initCheckList("t", "echo $EMPTY")}, InitContext{Env: []string{"EMPTY="}})
	if len(problems) != 0 {
		t.Fatalf("a variable set to the empty string is set: %q", problems)
	}
}

func TestInitRefusesUnsetVariablesInCommands(t *testing.T) {
	parallel(t)
	t.Run("set in the environment or tools", func(t *testing.T) {
		parallel(t)
		f := initNewFx(t, true, initSubmit(map[string]any{
			"setup": []any{}, "fix": []any{}, "protect": []any{},
			"checks": []any{map[string]any{"name": "t", "run": `test "$SET_ONE" = 1 && test -n "$KOGEN_NODE"`}}}))
		f.env = append(f.env, "SET_ONE=1")
		f.write("notes.txt", "x\n")
		f.commitAll("a")
		f.mustRun()
		if len(f.requests()) != 1 {
			t.Fatalf("%d requests", len(f.requests()))
		}
	})
	t.Run("unset", func(t *testing.T) {
		parallel(t)
		bad := initSubmit(map[string]any{
			"setup": []any{}, "fix": []any{}, "protect": []any{},
			"checks": []any{map[string]any{"name": "t", "run": `echo "$UNSET_ONE" "$UNSET_ONE"`}}})
		f := initNewFx(t, true, bad, bad)
		f.write("notes.txt", "x\n")
		f.commitAll("a")
		f.wantError("provider", "init_invalid", 4)
		if f.exists(project.ConfigPath) || f.exists(project.ModelsPath) {
			t.Fatal("configuration written")
		}
		reqs := f.requests()
		if len(reqs) != 2 {
			t.Fatalf("%d requests", len(reqs))
		}
		input := initInput(reqs[1])
		got, _ := input[len(input)-1]["output"].(string)
		want := `invalid: check t (echo "$UNSET_ONE" "$UNSET_ONE") references variable UNSET_ONE, which is not set in the init environment; use a literal value or a project path instead`
		if got != want {
			t.Fatalf("correction %q, want %q", got, want)
		}
	})
}

func TestInitUnsetVariablesSubshellScope(t *testing.T) {
	cases := []struct {
		name    string
		command string
		env     []string
		want    []string
	}{
		{"assignment", "(FOO=1); echo $FOO", nil, []string{"FOO"}},
		{"inner read", "(FOO=1; echo $FOO); echo $FOO", nil, []string{"FOO"}},
		{"substitution", "$(FOO=1); echo $FOO", nil, []string{"FOO"}},
		{"outer environment", "(unset FOO); echo $FOO", []string{"FOO=1"}, nil},
		{"local assignment", "(FOO=1; echo $FOO)", nil, nil},
		{"local unset", "(unset FOO; echo $FOO)", []string{"FOO=1"}, []string{"FOO"}},
		{"nested scopes and order", "(FOO=1; (unset FOO; echo $FOO $BAR); echo $FOO); echo $BAR $FOO", nil, []string{"FOO", "BAR"}},
		{"inherited assignment", "FOO=1; (echo $FOO; (unset FOO); echo $FOO); echo $FOO", nil, nil},
		{"default assignment", "(echo ${FOO:=x}); echo $FOO", nil, []string{"FOO"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := initUnsetVariables(tc.command, tc.env)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
