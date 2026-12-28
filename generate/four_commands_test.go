package generate

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFourCommands(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		index                        int
		replacement, reason, wantLog string
	}{
		{name: "success", index: -1},
		{name: "placeholder", index: 3, replacement: "echo {{other}}", reason: "{{other}}"},
		{name: "failure", index: 2, replacement: "exit 7", reason: "exit 7 exited 7", wantLog: "partial"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, log := fixture(t)
			cargo := `#!/bin/sh
printf 'cargo %s in %s\n' "$*" "$PWD" >> "$LOG"
if [ "$1" = new ]; then
 mkdir -p "$2/src"
 echo manifest > "$2/Cargo.toml"
 echo main > "$2/src/main.rs"
else
 test -f Cargo.toml
fi
`
			if err := os.WriteFile(filepath.Join(s.Cwd, "bin", "cargo"), []byte(cargo), 0755); err != nil {
				t.Fatal(err)
			}
			commands := []string{"cargo new {{app}} --bin", "(cd {{app}} && cargo build)", "(cd {{app}} && cargo test)", "(cd {{app}} && cargo run)"}
			if tc.index >= 0 {
				commands[tc.index] = tc.replacement
			}
			prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{"commands": commands}}})
			})
			exit, path, err := Generate(s, "rust-cli", "my_app", "target", prefix)
			target := filepath.Join(s.Cwd, "target")
			root := filepath.Join(target, "my_app")
			if tc.reason != "" {
				if exit != 1 || path != "" || err == nil || !strings.Contains(err.Error(), tc.reason) {
					t.Fatalf("got %d %q %v, want error %s", exit, path, err, tc.reason)
				}
				if tc.wantLog == "" {
					if _, err := os.Stat(target); !os.IsNotExist(err) {
						t.Fatalf("got target stat %v, want absent", err)
					}
					if _, err := os.Stat(log); !os.IsNotExist(err) {
						t.Fatalf("got log stat %v, want absent", err)
					}
					return
				}
			} else if exit != 0 || path != root || err != nil {
				t.Fatalf("got %d %q %v, want success %s", exit, path, err, root)
			}
			want := "cargo new my_app --bin in " + target + "\ncargo build in " + root + "\n"
			if tc.reason == "" {
				want += "cargo test in " + root + "\ncargo run in " + root + "\ncargo test --test spec in " + root + "\n"
			}
			data, err := os.ReadFile(log)
			if err != nil || string(data) != want {
				t.Fatalf("got log %q %v, want %q", data, err, want)
			}
			if tc.reason == "" {
				var files []string
				err := filepath.WalkDir(target, func(p string, d os.DirEntry, err error) error {
					if err != nil {
						return err
					}
					if d.IsDir() && d.Name() == ".git" {
						return filepath.SkipDir
					}
					if p != target {
						rel, err := filepath.Rel(target, p)
						if err != nil {
							return err
						}
						files = append(files, rel)
					}
					return nil
				})
				wantFiles := strings.Join([]string{
					"my_app",
					"my_app/.gitignore",
					"my_app/Cargo.toml",
					"my_app/spec",
					"my_app/spec/README.md",
					"my_app/spec/app.feature",
					"my_app/spec/check.sh",
					"my_app/src",
					"my_app/src/main.rs",
					"my_app/tests",
					"my_app/tests/spec.rs",
				}, "\n")
				if err != nil || strings.Join(files, "\n") != wantFiles {
					t.Fatalf("got files %v %v, want %q", files, err, wantFiles)
				}
				if _, err := os.Stat(filepath.Join(root, ".git")); err != nil {
					t.Fatalf("missing .git: %v", err)
				}
			}
		})
	}
}
