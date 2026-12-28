package generate

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-loop/sys"
)

func argvFixture(t *testing.T) (*sys.Session, string) {
	t.Helper()
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
if [ -n "$MARKER" ]; then
  echo ran > "$LOG_DIR/$MARKER"
fi
for arg in "$@"; do
  printf '%s\0' "$arg" >> "$LOG_DIR/argv.bin"
done
mkdir -p "$1"
`
	if err := os.WriteFile(filepath.Join(bin, "fake-create"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	logDir := filepath.Join(root, "logs")
	if err := os.Mkdir(logDir, 0o755); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(),
		"PATH="+bin+":"+os.Getenv("PATH"),
		"LOG_DIR="+logDir,
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	s := sys.NewWith(env, root)
	s.Stdout, s.Stderr = io.Discard, io.Discard
	return s, logDir
}

func readRecordedArgv(t *testing.T, logDir string) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(logDir, "argv.bin"))
	if err != nil {
		t.Fatalf("reading argv.bin: %v", err)
	}
	if len(data) == 0 {
		return nil
	}
	raw := strings.TrimSuffix(string(data), "\x00")
	return strings.Split(raw, "\x00")
}

func TestGenerateWithStartingPointAndExtraFlags(t *testing.T) {
	twoEntries := func(t *testing.T) string {
		t.Helper()
		return menu(t, func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(map[string]any{
				"starting_points": []any{
					map[string]any{"commands": map[string]string{
						"create": "MARKER=sp1 fake-create {{app}} --base-one",
						"build":  "true",
						"test":   "true",
						"run":    "true",
					}},
					map[string]any{"commands": map[string]string{
						"create": "MARKER=sp2 fake-create {{app}} --base-two",
						"build":  "true",
						"test":   "true",
						"run":    "true",
					}},
				},
			})
		})
	}

	for _, tc := range []struct {
		name         string
		opts         Options
		wantMarker   string
		absentMarker string
		wantArgv     []string
	}{
		{
			name:         "select starting point 2 with extra flags",
			opts:         Options{StartingPoint: 2, ExtraFlags: []string{"--alpha", "--beta"}},
			wantMarker:   "sp2",
			absentMarker: "sp1",
			wantArgv:     []string{"my_app", "--base-two", "--alpha", "--beta"},
		},
		{
			name:         "shell quoting preserves spaces, quotes and metacharacters",
			opts:         Options{StartingPoint: 1, ExtraFlags: []string{"--name=a b", "--x='y'", `$HOME;echo nope`, `""`, ""}},
			wantMarker:   "sp1",
			absentMarker: "sp2",
			wantArgv:     []string{"my_app", "--base-one", "--name=a b", "--x='y'", `$HOME;echo nope`, `""`, ""},
		},
		{
			name:         "extra flags not subject to app placeholder substitution",
			opts:         Options{StartingPoint: 1, ExtraFlags: []string{"--tpl={{app}}", "--other={{other}}"}},
			wantMarker:   "sp1",
			absentMarker: "sp2",
			wantArgv:     []string{"my_app", "--base-one", "--tpl={{app}}", "--other={{other}}"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, logDir := argvFixture(t)
			exit, path, err := GenerateWith(s, "demo", "my_app", "target", twoEntries(t), tc.opts)
			wantPath := filepath.Join(s.Cwd, "target", "my_app")
			if exit != 0 || err != nil || path != wantPath {
				t.Fatalf("got exit=%d path=%q err=%v; want exit=0 path=%q err=nil", exit, path, err, wantPath)
			}
			if _, err := os.Stat(filepath.Join(logDir, tc.wantMarker)); err != nil {
				t.Errorf("marker %s missing: %v", tc.wantMarker, err)
			}
			if _, err := os.Stat(filepath.Join(logDir, tc.absentMarker)); !os.IsNotExist(err) {
				t.Errorf("unexpected marker %s exists", tc.absentMarker)
			}
			gotArgv := readRecordedArgv(t, logDir)
			if !reflect.DeepEqual(gotArgv, tc.wantArgv) {
				t.Errorf("argv got %q, want %q", gotArgv, tc.wantArgv)
			}
		})
	}
}

func TestGenerateWithStartingPointRunReady(t *testing.T) {
	s, _ := argvFixture(t)
	prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"starting_points": []any{
				map[string]any{
					"commands":  map[string]string{"create": "mkdir {{app}}", "build": "true", "test": "true", "run": "true"},
					"run_ready": map[string]any{"url": "http://127.0.0.1:99999/", "body": "ok"},
				},
				map[string]any{
					"commands":  map[string]string{"create": "mkdir {{app}}", "build": "true", "test": "true", "run": "true"},
					"run_ready": map[string]any{"url": "not-a-valid-url", "body": "ok"},
				},
			},
		})
	})
	exit, path, err := GenerateWith(s, "demo", "my_app", "target", prefix, Options{StartingPoint: 2})
	if exit != 1 || path != "" || err == nil || !strings.Contains(err.Error(), "run_ready") {
		t.Fatalf("got exit=%d path=%q err=%v; want exit=1 run_ready error from starting point 2", exit, path, err)
	}
	if _, err := os.Stat(filepath.Join(s.Cwd, "target")); !os.IsNotExist(err) {
		t.Errorf("target created: %v", err)
	}
}

func TestGenerateWithInvalidStartingPoint(t *testing.T) {
	for _, tc := range []struct {
		name          string
		startingPoint int
		body          string
		forbidFetch   bool
	}{
		{"zero", 0, `{"starting_points":[{"commands":["true"]}]}`, true},
		{"negative", -2, `{"starting_points":[{"commands":["true"]}]}`, true},
		{"above count", 3, `{"starting_points":[{"commands":["true"]},{"commands":["true"]}]}`, false},
		{"above empty list", 2, `{"starting_points":[]}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, logDir := argvFixture(t)
			prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
				if tc.forbidFetch {
					t.Errorf("starting point %d fetched menu", tc.startingPoint)
				}
				io.WriteString(w, tc.body)
			})
			exit, path, err := GenerateWith(s, "demo", "my_app", "target", prefix, Options{StartingPoint: tc.startingPoint})
			if exit != 2 || path != "" || err == nil {
				t.Fatalf("got exit=%d path=%q err=%v; want exit=2 path=\"\" non-nil err", exit, path, err)
			}
			if _, err := os.Stat(filepath.Join(s.Cwd, "target")); !os.IsNotExist(err) {
				t.Errorf("target created: %v", err)
			}
			if _, err := os.Stat(filepath.Join(logDir, "argv.bin")); !os.IsNotExist(err) {
				t.Errorf("command ran unexpectedly")
			}
		})
	}
}

func TestGenerateWithMissingCommands(t *testing.T) {
	for _, tc := range []struct {
		name          string
		startingPoint int
		body          string
	}{
		{
			name:          "default 1 on empty starting_points",
			startingPoint: 1,
			body:          `{"starting_points":[]}`,
		},
		{
			name:          "selected starting point 2 lacks commands",
			startingPoint: 2,
			body:          `{"starting_points":[{"commands":["mkdir {{app}}","true","true","true"]},{"name":"no commands"}]}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, logDir := argvFixture(t)
			prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, tc.body)
			})
			exit, path, err := GenerateWith(s, "demo", "my_app", "target", prefix, Options{StartingPoint: tc.startingPoint})
			if exit != 1 || path != "" || err == nil || !strings.Contains(err.Error(), "missing commands") {
				t.Fatalf("got exit=%d path=%q err=%v; want exit=1 missing commands", exit, path, err)
			}
			if _, err := os.Stat(filepath.Join(s.Cwd, "target")); !os.IsNotExist(err) {
				t.Errorf("target created: %v", err)
			}
			if _, err := os.Stat(filepath.Join(logDir, "argv.bin")); !os.IsNotExist(err) {
				t.Errorf("command ran unexpectedly")
			}
		})
	}
}

func TestGenerateWithPhoenixExtraFlags(t *testing.T) {
	s, log := fixture(t)
	prefix := commandMenu(t, []string{
		"mix phx.new {{app}} --database postgres --install",
		"cd {{app}}",
		"mix deps.get",
	})
	exit, path, err := GenerateWith(s, "elixir-phoenix-liveview", "my_app", "target", prefix, Options{
		StartingPoint: 1,
		ExtraFlags:    []string{"--no-html", "--no-assets"},
	})
	if exit != 0 || err != nil {
		t.Fatalf("got exit=%d path=%q err=%v; want exit=0", exit, path, err)
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	assertCheckTrace(t, data, "phx.new my_app --database postgres --install --no-html --no-assets\ndeps.get\n", false)
	cmd := exec.Command("git", "rev-list", "--count", "HEAD")
	cmd.Dir = path
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != "1\n" {
		t.Fatalf("commits got %q err=%v; want \"1\\n\"", out, err)
	}
}

func TestGenerateWithCreateFlagFailureNoCommit(t *testing.T) {
	s, _ := fixture(t)
	// Replace fake mix so --bad-flag fails phx.new.
	bin := filepath.Join(s.Cwd, "bin")
	script := `#!/bin/sh
for arg in "$@"; do
  if [ "$arg" = "--bad-flag" ]; then
    echo "unknown option --bad-flag" >&2
    exit 1
  fi
done
exit 0
`
	if err := os.WriteFile(filepath.Join(bin, "mix"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	prefix := commandMenu(t, []string{
		"mix phx.new {{app}} --database postgres --install",
		"cd {{app}}",
		"mix deps.get",
	})
	exit, path, err := GenerateWith(s, "elixir-phoenix-liveview", "my_app", "target", prefix, Options{
		StartingPoint: 1,
		ExtraFlags:    []string{"--bad-flag"},
	})
	if exit != 1 || path != "" || err == nil || !strings.Contains(err.Error(), "mix phx.new") {
		t.Fatalf("got exit=%d path=%q err=%v; want exit=1 naming mix phx.new", exit, path, err)
	}
	if _, err := os.Stat(filepath.Join(s.Cwd, "target", "my_app", ".git")); !os.IsNotExist(err) {
		t.Errorf("unexpected git repository created on failed create")
	}
}

func TestGenerateWithSequenceExtraFlagsOnCreatingCommand(t *testing.T) {
	t.Run("installer precedes creating command", func(t *testing.T) {
		s, log := fixture(t)
		exit, path, err := GenerateWith(s, "elixir-phoenix-liveview", "my_app", "target", phoenixMenu(t), Options{
			StartingPoint: 1,
			ExtraFlags:    []string{"--database", "sqlite3", "--no-mailer"},
		})
		if exit != 0 || err != nil {
			t.Fatalf("got exit=%d path=%q err=%v; want exit=0", exit, path, err)
		}
		data, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		wantPrefix := "archive.install hex phx_new --force\nphx.new my_app --database postgres --install --database sqlite3 --no-mailer\nphx.gen.auth Accounts User users\nanswer=y\ndeps.get\n"
		assertCheckTrace(t, data, wantPrefix, false)
	})

	t.Run("fallback to index 0 when no non-cd command contains app placeholder", func(t *testing.T) {
		s, log := fixture(t)
		prefix := commandMenu(t, []string{
			"mix phx.new my_app",
			"cd {{app}}",
			"mix deps.get",
		})
		exit, path, err := GenerateWith(s, "elixir-phoenix-liveview", "my_app", "target", prefix, Options{
			StartingPoint: 1,
			ExtraFlags:    []string{"--no-mailer"},
		})
		if exit != 0 || err != nil {
			t.Fatalf("got exit=%d path=%q err=%v; want exit=0", exit, path, err)
		}
		data, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		assertCheckTrace(t, data, "phx.new my_app --no-mailer\ndeps.get\n", false)
	})

	t.Run("four unnamed commands with installer and cd", func(t *testing.T) {
		s, log := fixture(t)
		mixPath := filepath.Join(s.Cwd, "bin", "mix")
		orig, err := os.ReadFile(mixPath)
		if err != nil {
			t.Fatal(err)
		}
		script := string(orig) + `if [ "$1" = deps.get ]; then printf 'deps.get cwd=%s\n' "$(pwd -P)" >> "$LOG"; fi` + "\n"
		if err := os.WriteFile(mixPath, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(map[string]any{
				"starting_points": []any{
					map[string]any{"commands": []string{"exit 99"}},
					map[string]any{"commands": []string{
						"mix archive.install hex phx_new --force",
						"mix phx.new {{app}} --no-html --no-assets --install",
						"cd {{app}}",
						"mix deps.get",
					}},
				},
			})
		})
		exit, path, err := GenerateWith(s, "elixir-phoenix-liveview", "halcyon", "target", prefix, Options{
			StartingPoint: 2,
			ExtraFlags:    []string{"--database", "sqlite3", "--no-mailer"},
		})
		wantPath := filepath.Join(s.Cwd, "target", "halcyon")
		if exit != 0 || err != nil || path != wantPath {
			t.Fatalf("got exit=%d path=%q err=%v; want exit=0 path=%q err=nil", exit, path, err, wantPath)
		}
		realPath, err := filepath.EvalSymlinks(path)
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		wantPrefix := "archive.install hex phx_new --force\nphx.new halcyon --no-html --no-assets --install --database sqlite3 --no-mailer\ndeps.get\ndeps.get cwd=" + realPath + "\n"
		assertCheckTrace(t, data, wantPrefix, false)
		if _, err := os.Stat(filepath.Join(path, "Makefile")); err != nil {
			t.Fatalf("got Makefile stat err=%v; want present", err)
		}
		for _, env := range []string{"dev", "test"} {
			cfg, err := os.ReadFile(filepath.Join(path, "config", env+".exs"))
			if err != nil {
				t.Fatal(err)
			}
			for _, part := range []string{`System.get_env("PGHOST", "localhost")`, `String.to_integer(System.get_env("PGPORT", "5432"))`} {
				if !strings.Contains(string(cfg), part) {
					t.Errorf("config/%s.exs got %q; want substring %q", env, cfg, part)
				}
			}
		}
		cmd := exec.Command("git", "rev-list", "--count", "HEAD")
		cmd.Dir = path
		if out, err := cmd.CombinedOutput(); err != nil || string(out) != "1\n" {
			t.Fatalf("commits got %q err=%v; want \"1\\n\"", out, err)
		}
	})
}

func TestHelp(t *testing.T) {
	helpMenu := func(t *testing.T) string {
		t.Helper()
		return menu(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/generators/demo-stack.json":
				json.NewEncoder(w).Encode(map[string]any{
					"starting_points": []any{
						map[string]any{
							"command_details": []any{
								map[string]string{"run": "fake-tool --version"},
								map[string]string{"run": "fake-tool --helper"},
								map[string]string{"run": "fake-tool help phx.new"},
								map[string]string{"run": "fake-tool -h"},
							},
						},
						map[string]any{
							"command_details": []any{
								map[string]string{"run": "fake-tool --help"},
							},
						},
					},
				})
			case "/generators/plain-stack.json":
				json.NewEncoder(w).Encode(map[string]any{
					"starting_points": []any{
						map[string]any{
							"command_details": []any{
								map[string]string{"run": "fake-tool new my_app"},
							},
						},
					},
				})
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		})
	}

	for _, tc := range []struct {
		name          string
		stack         string
		startingPoint int
		wantExit      int
		wantStderr    []string
		wantLogged    []string
	}{
		{
			name:          "runs help and -h tokens only",
			stack:         "demo-stack",
			startingPoint: 1,
			wantExit:      0,
			wantStderr:    []string{"help-out: help phx.new\n", "help-out: -h\n"},
			wantLogged:    []string{"help phx.new", "-h"},
		},
		{
			name:          "selects starting point 2 with --help",
			stack:         "demo-stack",
			startingPoint: 2,
			wantExit:      0,
			wantStderr:    []string{"help-out: --help\n"},
			wantLogged:    []string{"--help"},
		},
		{
			name:          "no help commands listed exits 0 with message",
			stack:         "plain-stack",
			startingPoint: 1,
			wantExit:      0,
			wantStderr:    []string{"no generator help commands listed"},
			wantLogged:    nil,
		},
		{
			name:          "out of range starting point exits 2",
			stack:         "demo-stack",
			startingPoint: 3,
			wantExit:      2,
			wantLogged:    nil,
		},
		{
			name:          "invalid stack exits 2",
			stack:         "../bad",
			startingPoint: 1,
			wantExit:      2,
			wantLogged:    nil,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			bin := filepath.Join(root, "bin")
			if err := os.Mkdir(bin, 0o755); err != nil {
				t.Fatal(err)
			}
			work := filepath.Join(root, "work")
			if err := os.Mkdir(work, 0o755); err != nil {
				t.Fatal(err)
			}
			logFile := filepath.Join(root, "help.log")
			script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$HELP_LOG\"\necho \"help-out: $*\"\n"
			if err := os.WriteFile(filepath.Join(bin, "fake-tool"), []byte(script), 0o755); err != nil {
				t.Fatal(err)
			}
			env := append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "HELP_LOG="+logFile)
			var stderr bytes.Buffer
			s := sys.NewWith(env, work)
			s.Stdout, s.Stderr = io.Discard, &stderr

			exit, err := Help(s, tc.stack, helpMenu(t), tc.startingPoint)
			if exit != tc.wantExit {
				t.Fatalf("got exit=%d err=%v, want exit=%d", exit, err, tc.wantExit)
			}
			if tc.wantExit == 0 && err != nil {
				t.Fatalf("got unexpected err=%v", err)
			}
			if tc.wantExit != 0 && err == nil {
				t.Fatalf("got nil err, want error")
			}
			for _, want := range tc.wantStderr {
				if !strings.Contains(stderr.String(), want) {
					t.Errorf("stderr got %q, want substring %q", stderr.String(), want)
				}
			}
			var gotLogged []string
			if data, readErr := os.ReadFile(logFile); readErr == nil {
				for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
					if line != "" {
						gotLogged = append(gotLogged, line)
					}
				}
			}
			if !reflect.DeepEqual(gotLogged, tc.wantLogged) {
				t.Errorf("logged commands got %q, want %q", gotLogged, tc.wantLogged)
			}
			entries, err := os.ReadDir(work)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 0 {
				t.Errorf("work directory not empty after Help: %v", entries)
			}
		})
	}
}
