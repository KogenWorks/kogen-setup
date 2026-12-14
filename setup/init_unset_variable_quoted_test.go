package setup

import (
	"reflect"
	"testing"
)

func TestInitUnsetVariablesQuotedForAndAssign(t *testing.T) {
	cases := []struct {
		name    string
		command string
		want    []string
	}{
		{"quoted for", `echo "waiting for SECRET" && echo $SECRET`, []string{"SECRET"}},
		{"quoted assignment", `echo "prefix TOKEN=1" && echo $TOKEN`, []string{"TOKEN"}},
		{"unquoted assignment", `TOKEN=1; echo $TOKEN`, nil},
		{"unquoted loop", `for f in a b; do echo $f; done`, nil},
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
