package setup

import "testing"

func TestInitRunsDriverEnvOptions(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		command string
		drivers []string
		want    bool
	}{
		{`env -u NODE_OPTIONS node spec/replay.js`, []string{"spec/replay.js"}, true},
		{`env -i python3 spec/replay.py`, []string{"spec/replay.py"}, true},
		{`env --unset NODE_OPTIONS -- node spec/replay.js`, []string{"spec/replay.js"}, true},
		{`env --unset=NODE_OPTIONS --ignore-environment node spec/replay.js`, []string{"spec/replay.js"}, true},
		{`env -- node spec/replay.js`, []string{"spec/replay.js", "spec/replay.py"}, true},
		{`env -u NODE_OPTIONS node -e "1"`, []string{"spec/replay.js"}, false},
		{`env -u spec/replay.js`, []string{"spec/replay.js"}, false},
		{`env -- -i node spec/replay.js`, []string{"spec/replay.js"}, false},
		{`env -i CI=1 node spec/replay.js`, []string{"spec/replay.js"}, true},
	} {
		t.Run(tc.command, func(t *testing.T) {
			if got := initRunsDriver(tc.command, tc.drivers); got != tc.want {
				t.Fatalf("initRunsDriver(%q) = %v, want %v", tc.command, got, tc.want)
			}
		})
	}
}
