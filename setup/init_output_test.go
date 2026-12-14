package setup

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestInitOutputTail(t *testing.T) {
	for _, n := range []int{19, 20, 21} {
		var input, want []string
		for i := 0; i < n; i++ {
			input = append(input, fmt.Sprint(i))
		}
		start := 0
		if n > 20 {
			start = n - 20
		}
		for _, line := range input[start:] {
			want = append(want, "  | "+line)
		}
		if got := initOutputTail(strings.Join(input, "\n") + "\n"); !reflect.DeepEqual(got, want) {
			t.Errorf("%d lines: %q, want %q", n, got, want)
		}
	}
	for _, n := range []int{199, 200, 201} {
		line := strings.Repeat("界", n)
		want := "  | " + strings.Repeat("界", min(n, 200))
		if got := initOutputTail(line); !reflect.DeepEqual(got, []string{want}) {
			t.Errorf("width %d: %q", n, got)
		}
	}
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{"", nil}, {"one\n", []string{"  | one"}}, {"one\n\ntwo\n", []string{"  | one", "  | ", "  | two"}}, {"\n", []string{"  | "}},
		{"\x1b[31mred boom\x1b[0m\n", []string{"  | red boom"}},
		{"ok\x1b[K done\n", []string{"  | ok done"}},
		{"\x1b]0;title\x07shown\n", []string{"  | shown"}},
		{"\x1b]2;t\x1b\\kept\n", []string{"  | kept"}},
		{"a\x1b[31\n", []string{"  | a"}},
		{"a\x1b]0;open\n", []string{"  | a"}},
		{"one\rtwo\n", []string{"  | two"}},
		{"FAIL foo\r\n", []string{"  | FAIL foo"}},
		{"10%\r20%\r\n", []string{"  | 20%"}},
		{"\r\n", []string{"  | "}},
		{"a\x07b\n", []string{"  | ab"}},
		{"x\x01y\tz\x7fw\u009bv\n", []string{"  | xy\tzwv"}},
		{"\x1b(Bx\n", []string{"  | (Bx"}},
		{"\x1b[31m" + strings.Repeat("界", 200), []string{"  | " + strings.Repeat("界", 200)}},
		{"\x1b[31m" + strings.Repeat("界", 201), []string{"  | " + strings.Repeat("界", 200)}},
		{"API_TOKEN=abcd1234secretvalue\nplain line\n", []string{"  | API_TOKEN=***", "  | plain line"}},
		{"Authorization: Bearer abc123def456\n", []string{"  | Authorization: Bearer ***"}},
		{"fetching https://bot:hunter2secret@git.invalid/x.git\n", []string{"  | fetching https://bot:***@git.invalid/x.git"}},
		{"\x1b[31mAPI_TOKEN=abc\x1b[0m\n", []string{"  | API_TOKEN=***"}},
		{strings.Repeat("0", 180) + " https://bot:abcdefghijklmnop@git.invalid/x.git\n", []string{"  | " + strings.Repeat("0", 180) + " https://bot:***@git"}},
	} {
		if got := initOutputTail(tc.input); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: %q want %q", tc.input, got, tc.want)
		}
	}
}

func TestInitOutputTailCountsLinesBeforeCleaning(t *testing.T) {
	input := []string{"\x1b[31mfirst"}
	want := []string{}
	for i := 1; i <= 20; i++ {
		input = append(input, fmt.Sprint(i))
		want = append(want, fmt.Sprintf("  | %d", i))
	}
	if got := initOutputTail(strings.Join(input, "\n") + "\n"); !reflect.DeepEqual(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

func TestInitLeftOutOutputAndConfiguration(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initSubmit(map[string]any{
		"setup": []any{"echo setup-out; echo setup-err >&2; exit 4", "echo retained-setup && test -f README.md"},
		"fix":   []any{}, "checks": []any{map[string]any{"name": "bad", "run": "echo check-out; echo check-err >&2; exit 7"}, map[string]any{"name": "good", "run": "test -f README.md && echo retained-check"}}, "protect": []any{},
	}))
	f.write("README.md", "x\n")
	f.commitAll("notes")
	exit, out, stderr, err := f.run("")
	if exit != 0 || err != nil {
		t.Fatalf("exit %d err %v stdout %s stderr %s", exit, err, out, stderr)
	}
	for _, block := range []string{
		"kogen: running setup-1: echo setup-out; echo setup-err >&2; exit 4\n  | setup-out\n  | setup-err\n",
		"kogen: checking bad: echo check-out; echo check-err >&2; exit 7\n  | check-out\n  | check-err\n",
	} {
		stderr := initWithoutEndLines(stderr)
		if !strings.Contains(stderr, block) {
			t.Errorf("missing block %q in %q", block, stderr)
		}
	}
	if strings.Contains(stderr, "  | retained-") {
		t.Errorf("retained output in stderr: %s", stderr)
	}
	if !strings.Contains(out, "Left out: setup-1 (echo setup-out; echo setup-err >&2; exit 4) failed with status 4; bad (echo check-out; echo check-err >&2; exit 7) failed with status 7") {
		t.Errorf("stdout: %s", out)
	}
	cfg := f.config()
	if !reflect.DeepEqual(cfg.Setup, []string{"echo retained-setup && test -f README.md"}) || len(cfg.Checks) != 1 || cfg.Checks[0].Name != "good" || cfg.Checks[0].Run != "test -f README.md && echo retained-check" {
		t.Errorf("config: %+v", cfg)
	}
}

func TestInitLeftOutIncludesNewlyIneligibleProtection(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initSubmit(map[string]any{
		"setup": []any{}, "fix": []any{},
		"checks":  initCheckList("lint", "npm run lint", "ok", "test -f package.json"),
		"protect": []any{"package.json"},
	}))
	f.write("package.json", `{"scripts":{"lint":"eslint ."}}`)
	f.commitAll("notes")
	exit, out, stderr, err := f.run("")
	if exit != 0 || err != nil {
		t.Fatalf("exit %d err %v stdout %s stderr %s", exit, err, out, stderr)
	}
	initWantLines(t, out, "Initialized Kogen in "+f.repo, "Setup: none", "Fix: none", "Checks: ok", "Protect: none", "Left out: lint (npm run lint) failed with status 2; protect package.json: npm package and dependency metadata is editable; verification definitions or embedded settings can be protected as a whole", "Acceptance: Cucumber bridge added in features/steps", "Commit: {sha8} Add Kogen configuration")
	if cfg := f.config(); len(cfg.Protect) != 0 {
		t.Fatalf("protect: %v", cfg.Protect)
	}
}

func TestInitFailedFixerOutputBoundaries(t *testing.T) {
	parallel(t)
	var commands []any
	var blocks []string
	for _, n := range []int{19, 20, 21} {
		cmd := fmt.Sprintf(`i=1; while [ "$i" -le %d ]; do echo "$i"; i=$((i+1)); done; exit 5`, n)
		commands = append(commands, cmd)
		block := fmt.Sprintf("kogen: running fix-%d: %s\n", len(commands), cmd)
		for i := max(1, n-19); i <= n; i++ {
			block += fmt.Sprintf("  | %d\n", i)
		}
		blocks = append(blocks, block)
	}
	for _, n := range []int{199, 200, 201} {
		cmd := fmt.Sprintf(`printf '%%0%dd\n' 0; exit 5`, n)
		commands = append(commands, cmd)
		blocks = append(blocks, fmt.Sprintf("kogen: running fix-%d: %s\n  | %s\n", len(commands), cmd, strings.Repeat("0", min(n, 200))))
	}
	f := initNewFx(t, true, initSubmit(map[string]any{
		"setup": []any{}, "fix": commands, "checks": []any{}, "protect": []any{},
	}))
	f.write("README.md", "x\n")
	f.commitAll("notes")
	_, stderr := f.mustRun()
	stderr = initWithoutEndLines(stderr)
	for i, block := range blocks {
		if i+1 < len(blocks) {
			block += strings.SplitN(blocks[i+1], "\n", 2)[0] + "\n"
		}
		if !strings.Contains(stderr, block) {
			t.Errorf("missing fixer block %d: %q in %q", i+1, block, stderr)
		}
	}
	if cfg := f.config(); len(cfg.Fix) != 0 {
		t.Fatalf("config: %+v", cfg)
	}
}

func TestInitReportsReplacedDetectedCheck(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initSubmit(map[string]any{
		"setup": []any{}, "fix": []any{},
		"checks": initCheckList("go-test", "go test ./cmd/app"), "protect": []any{},
	}))
	f.program("go", `echo 'ok example.com/app 0.001s'`)
	f.program("gofmt", `exit 0`)
	f.write("go.mod", "module example.com/app\n\ngo 1.23\n")
	f.write("cmd/app/main.go", "package main\nfunc main() {}\n")
	f.commitAll("go app")
	out, _ := f.mustRun()
	line := "Replaced: go-test (go test -vet=off ./...) with (go test ./cmd/app)"
	if !strings.Contains(out, line+"\n") || strings.Index(out, "Checks: ") > strings.Index(out, line) || strings.Index(out, line) > strings.Index(out, "Acceptance: ") {
		t.Fatalf("summary: %s", out)
	}
	for _, c := range f.config().Checks {
		if c.Name == "go-test" && c.Run == "go test ./cmd/app" {
			return
		}
	}
	t.Fatalf("replacement missing from configuration: %+v", f.config().Checks)
}

func TestInitReportsReplacementLeftOutByVerification(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initSubmit(map[string]any{
		"setup": []any{}, "fix": []any{},
		"checks": initCheckList("go-test", "go test ./cmd/app"), "protect": []any{},
	}))
	f.program("go", `case "$*" in "test ./cmd/app") exit 1;; esac
echo 'ok example.com/app 0.001s'`)
	f.program("gofmt", `exit 0`)
	f.write("go.mod", "module example.com/app\n\ngo 1.23\n")
	f.write("cmd/app/main.go", "package main\nfunc main() {}\n")
	f.commitAll("go app")
	out, _ := f.mustRun()
	for _, line := range []string{
		"Replaced: go-test (go test -vet=off ./...) with (go test ./cmd/app)",
		"Left out: go-test (go test ./cmd/app) failed with status 1",
	} {
		if !strings.Contains(out, line) {
			t.Errorf("missing %q in summary: %s", line, out)
		}
	}
	for _, c := range f.config().Checks {
		if c.Name == "go-test" {
			t.Errorf("failed check configured: %+v", c)
		}
	}
}
