package setup

import "testing"

func TestInitRunsDriverElixirEval(t *testing.T) {
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"mix run -e spec/replay.exs", false},
		{"mix run --eval spec/replay.exs", false},
		{"mix run --eval=spec/replay.exs spec/replay.exs", false},
		{"mix run --no-halt -e spec/replay.exs", false},
		{"elixir -e spec/replay.exs", false},
		{"elixir --eval spec/replay.exs", false},
		{"elixir --eval=spec/replay.exs spec/replay.exs", false},
		{"mix run spec/replay.exs", true},
		{"mix run --no-halt spec/replay.exs", true},
		{"elixir spec/replay.exs", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := initRunsDriver(tc.name, []string{"spec/replay.exs"}); got != tc.want {
				t.Fatalf("initRunsDriver(%q) = %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}
