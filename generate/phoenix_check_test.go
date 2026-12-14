package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPhoenixChecksSerializeSharedBuilds(t *testing.T) {
	for _, variable := range []string{"MIX_ENV", "MIX_BUILD_PATH"} {
		t.Run(variable, func(t *testing.T) {
			dir := t.TempDir()
			makefile, err := os.ReadFile("templates/phoenix/Makefile")
			if err != nil {
				t.Fatal(err)
			}
			for name, content := range map[string]string{
				"Makefile": string(makefile),
				"mix.exs":  "[{:credo, \"~> 1.7\"}]\n",
				"mix":      "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$LOG\"\n",
			} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("make", "check")
			cmd.Dir = dir
			for _, env := range os.Environ() {
				if !strings.HasPrefix(env, "MIX_ENV=") && !strings.HasPrefix(env, "MIX_BUILD_PATH=") && !strings.HasPrefix(env, "MAKEFLAGS=") {
					cmd.Env = append(cmd.Env, env)
				}
			}
			cmd.Env = append(cmd.Env, "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"), "LOG="+filepath.Join(dir, "log"), variable+"=shared")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("make check: %s %v", out, err)
			}
			data, err := os.ReadFile(filepath.Join(dir, "log"))
			if err != nil {
				t.Fatal(err)
			}
			want := "format --check-formatted\ncredo --strict\ncompile --warnings-as-errors\ntest\n"
			if string(data) != want {
				t.Fatalf("checks: got %q, want %q", data, want)
			}
		})
	}
}
