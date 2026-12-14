package setup

import (
	"reflect"
	"testing"
)

func TestInitUnsetVariablesForPosition(t *testing.T) {
	cases := []struct {
		name    string
		command string
		want    []string
	}{
		{"echo argument", "echo for SECRET; curl $SECRET", []string{"SECRET"}},
		{"printf argument", "printf %s for TOKEN && echo $TOKEN", []string{"TOKEN"}},
		{"loop", "for x in a b; do echo $x; done", nil},
		{"loop after semicolon", "true; for x in a b; do echo $x; done", nil},
		{"argument after substitution", "echo $(true) for SECRET; echo $SECRET", []string{"SECRET"}},
		{"argument after expansion", "echo ${SET:-a; b} for SECRET; echo $SECRET", []string{"SECRET"}},
		{"loop in expansion", "echo ${SET:-$(for x in a; do echo $x; done)}", nil},
		{"nested loop", "for x in a; do for y in b; do echo $x $y; done; done", nil},
		{"loop after then", "if true; then for x in a; do echo $x; done; fi", nil},
		{"ordered unique", "echo for SECRET; echo $OTHER $SECRET $OTHER", []string{"OTHER", "SECRET"}},
		{"empty", "", nil},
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
