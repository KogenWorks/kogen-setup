package generate

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRequiredAppDirectory(t *testing.T) {
	for _, named := range []bool{false, true} {
		form := "list"
		if named {
			form = "named"
		}
		for _, tc := range []struct {
			name, create, run, wantLog string
			success                    bool
		}{
			{"missing", `echo create >> "$LOG"`, `echo run >> "$LOG"`, "create\n", false},
			{"file", `touch {{app}}; echo create >> "$LOG"`, `echo run >> "$LOG"`, "create\n", false},
			{"removed", `mkdir {{app}}; echo create >> "$LOG"`, `echo run >> "$LOG"; rm -rf "$ROOT"`, "create\nbuild\ntest\nrun\n", false},
			{"replaced by file", `mkdir {{app}}; echo create >> "$LOG"`, `echo run >> "$LOG"; rm -rf "$ROOT"; touch "$ROOT"`, "create\nbuild\ntest\nrun\n", false},
			{"success", `mkdir {{app}}; echo create >> "$LOG"`, `echo run >> "$LOG"`, "create\nbuild\ntest\nrun\n", true},
		} {
			t.Run(form+"/"+tc.name, func(t *testing.T) {
				s, log := fixture(t)
				root := filepath.Join(s.Cwd, "target", "app")
				// Use an absolute path because named commands run inside the app.
				run := strings.ReplaceAll(tc.run, `"$ROOT"`, "'"+root+"'")
				commands := []string{tc.create, `echo build >> "$LOG"`, `echo test >> "$LOG"`, run}
				var recipe any = commands
				if named {
					recipe = map[string]string{"create": commands[0], "build": commands[1], "test": commands[2], "run": commands[3]}
				}
				prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
					json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{"commands": recipe}}})
				})
				exit, path, err := Generate(s, "sample", "app", "target", prefix)
				if tc.success {
					if exit != 0 || path != root || err != nil {
						t.Fatalf("got %d %q %v, want success %s", exit, path, err, root)
					}
				} else if exit != 1 || path != "" || err == nil || !strings.Contains(err.Error(), root) {
					t.Fatalf("got %d %q %v, want failure naming %s", exit, path, err, root)
				}
				wantLog := tc.wantLog
				if !named {
					// Unnamed lists run every command before the directory is verified.
					wantLog = "create\nbuild\ntest\nrun\n"
				}
				data, err := os.ReadFile(log)
				if err != nil || string(data) != wantLog {
					t.Fatalf("got log %q %v, want %q", data, err, wantLog)
				}
			})
		}
	}
}
