package setup

import (
	"reflect"
	"testing"
)

func TestInitUnsetVariablesUnsetCommand(t *testing.T) {
	cases := []struct {
		name    string
		command string
		want    []string
	}{
		{"empty", "", nil},
		{"guard before reference", "FOO=1; unset FOO; echo ${FOO:-x} $FOO", []string{"FOO"}},
		{"plain", "FOO=1; unset FOO; echo $FOO", []string{"FOO"}},
		{"plain end of options", "FOO=1; unset -- FOO; echo $FOO", []string{"FOO"}},
		{"variable mode", "FOO=1; unset -v FOO; echo $FOO", []string{"FOO"}},
		{"variable mode end of options", "BAR=1; unset -v -- BAR; echo $BAR", []string{"BAR"}},
		{"variable mode multiple end of options", "FOO=1; BAR=2; unset -v -- FOO BAR; echo $BAR $FOO", []string{"BAR", "FOO"}},
		{"multiple", "FOO=1; BAR=2; unset FOO BAR; echo $BAR $FOO", []string{"BAR", "FOO"}},
		{"function mode", "FOO=1; unset -f FOO; echo $FOO", nil},
		{"function mode end of options", "FOO=1; unset -f -- FOO; echo $FOO", nil},
		{"argument", "FOO=1; echo unset FOO; echo $FOO", nil},
		{"quoted", `FOO=1; "unset" FOO; echo $FOO`, nil},
		{"reassignment and guard", "FOO=1; unset FOO; echo ${FOO:-x}; FOO=2; echo $FOO", nil},
		{"operand reference precedes clearing", "FOO=1; unset FOO $FOO; echo $BAR $FOO", []string{"BAR", "FOO"}},
		{"redirection", "FOO=1; unset FOO>/dev/null; echo $FOO", []string{"FOO"}},
		{"ordered once", "FOO=1; BAR=2; unset FOO BAR; echo $BAR $FOO $BAR", []string{"BAR", "FOO"}},
		{"plain double quoted", `FOO=1; unset "FOO"; echo $FOO`, []string{"FOO"}},
		{"plain single quoted", `FOO=1; unset 'FOO'; echo $FOO`, []string{"FOO"}},
		{"variable mode double quoted", `FOO=1; unset -v "FOO"; echo $FOO`, []string{"FOO"}},
		{"variable mode single quoted", `FOO=1; unset -v 'FOO'; echo $FOO`, []string{"FOO"}},
		{"end of options double quoted", `FOO=1; unset -- "FOO"; echo $FOO`, []string{"FOO"}},
		{"end of options single quoted", `FOO=1; unset -- 'FOO'; echo $FOO`, []string{"FOO"}},
		{"multiple quoted with modifiers", `FOO=1; BAR=2; unset -v -- "FOO" 'BAR'; echo $BAR $FOO`, []string{"BAR", "FOO"}},
		{"function mode double quoted", `FOO=1; unset -f "FOO"; echo $FOO`, nil},
		{"function mode single quoted", `FOO=1; unset -f 'FOO'; echo $FOO`, nil},
		{"quoted argument", `FOO=1; BAR=2; echo unset "FOO"; unset "BAR"; echo $FOO $BAR`, []string{"BAR"}},
		{"dynamic quoted operand", `BAR=FOO; FOO=1; REF=1; unset "$BAR"; unset "REF"; echo $FOO $BAR $REF`, []string{"REF"}},
		{"invalid quoted operand", `BAD=1; REF=1; unset "1BAD"; unset "REF"; echo $BAD $REF`, []string{"REF"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := initUnsetVariables(tc.command, nil)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("result %q; expected %q", got, tc.want)
			}
		})
	}
}

func TestInitUnsetVariablesUnsetEnvironment(t *testing.T) {
	got := initUnsetVariables("unset FOO; echo $FOO", []string{"FOO=1"})
	if !reflect.DeepEqual(got, []string{"FOO"}) {
		t.Fatalf("result %q; expected [FOO]", got)
	}
}
