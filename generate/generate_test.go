package generate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/KogenAI/kogen-loop/sys"
)

func assertCheckTrace(t *testing.T, data []byte, prefix string, credo bool) {
	t.Helper()
	trace := string(data)
	if !strings.HasPrefix(trace, prefix) {
		t.Fatalf("commands: %q; want prefix %q", trace, prefix)
	}
	checks := strings.Split(strings.TrimSuffix(strings.TrimPrefix(trace, prefix), "\n"), "\n")
	want := []string{"format --check-formatted", "compile --warnings-as-errors", "test"}
	if credo {
		want = append(want, "credo --strict")
	}
	if len(checks) != len(want) {
		t.Fatalf("checks: %q; want exactly %q", checks, want)
	}
	positions := make(map[string]int)
	for i, check := range checks {
		positions[check] = i
	}
	for _, check := range want {
		if _, ok := positions[check]; !ok {
			t.Fatalf("checks: %q; missing %q", checks, check)
		}
	}
	if positions["compile --warnings-as-errors"] > positions["test"] || (credo && positions["format --check-formatted"] > positions["credo --strict"]) {
		t.Fatalf("checks out of order: %q", checks)
	}
}

func TestGenerate(t *testing.T) {
	for _, credo := range []bool{false, true} {
		t.Run(map[bool]string{false: "without credo", true: "with credo"}[credo], func(t *testing.T) {
			s, log := fixture(t)
			if credo {
				s.Env = append(s.Env, "CREDO=1")
			}
			exit, path, err := Generate(s, "elixir-phoenix-liveview", "my_app", "target", phoenixMenu(t))
			if err != nil || exit != 0 {
				t.Fatalf("Generate: %d %v", exit, err)
			}
			data, err := os.ReadFile(log)
			if err != nil {
				t.Fatal(err)
			}
			assertCheckTrace(t, data, "archive.install hex phx_new --force\nphx.new my_app --database postgres --install\nphx.gen.auth Accounts User users\nanswer=y\ndeps.get\n", credo)
			for _, env := range []string{"dev", "test"} {
				data, err := os.ReadFile(filepath.Join(path, "config", env+".exs"))
				if err != nil {
					t.Fatal(err)
				}
				for _, part := range []string{`System.get_env("PGHOST", "localhost")`, `String.to_integer(System.get_env("PGPORT", "5432"))`} {
					if !strings.Contains(string(data), part) {
						t.Errorf("config lacks %s: %s", part, data)
					}
				}
			}
			cmd := exec.Command("git", "rev-list", "--count", "HEAD")
			cmd.Dir = path
			if out, err := cmd.CombinedOutput(); err != nil || string(out) != "1\n" {
				t.Fatalf("commits: %s %v", out, err)
			}
		})
	}
}

func TestRefusals(t *testing.T) {
	for _, tc := range []struct {
		name, stack, app string
		nonempty         bool
		checkAppErr      bool
	}{
		{"stack", "../other", "app", false, false},
		{"name", "elixir-phoenix-liveview", "Bad; name", false, true},
		{"space", "elixir-phoenix-liveview", "Bad Name", false, true},
		{"quote", "elixir-phoenix-liveview", "Bad'Name", false, true},
		{"double_quote", "elixir-phoenix-liveview", `Bad"Name`, false, true},
		{"slash", "elixir-phoenix-liveview", "Bad/Name", false, true},
		{"dollar", "elixir-phoenix-liveview", "Bad$Name", false, true},
		{"empty", "elixir-phoenix-liveview", "", false, true},
		{"leading_hyphen", "elixir-phoenix-liveview", "-app", false, true},
		{"leading_underscore", "elixir-phoenix-liveview", "_app", false, true},
		{"trailing_newline", "elixir-phoenix-liveview", "app\n", false, true},
		{"non_ascii", "elixir-phoenix-liveview", "café", false, true},
		{"nonempty", "elixir-phoenix-liveview", "app", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, log := fixture(t)
			target := filepath.Join(s.Cwd, "target")
			if tc.nonempty {
				if err := os.Mkdir(target, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(target, "keep"), []byte("keep"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			exit, path, err := Generate(s, tc.stack, tc.app, target, menu(t, func(w http.ResponseWriter, r *http.Request) {
				t.Error("refusal fetched menu")
				w.WriteHeader(http.StatusInternalServerError)
			}))
			if exit != 2 || path != "" || err == nil {
				t.Fatalf("result: got exit=%d path=%q err=%v; want exit=2 path=\"\" err!=nil", exit, path, err)
			}
			if tc.checkAppErr {
				msg := err.Error()
				if strings.Contains(msg, "^[a-z][a-z0-9_]*$") {
					t.Errorf("error got %q; must not cite retired lowercase-only pattern", msg)
				}
				for _, want := range []string{"ASCII letters", "digits", "underscores", "hyphens"} {
					if !strings.Contains(msg, want) {
						t.Errorf("error got %q; want mention of %q", msg, want)
					}
				}
			}
			if _, err := os.Stat(log); !os.IsNotExist(err) {
				t.Fatalf("command ran: %v", err)
			}
			if !tc.nonempty {
				if _, err := os.Stat(target); !os.IsNotExist(err) {
					t.Fatalf("target created: %v", err)
				}
			}
		})
	}
}

func TestSafeAppNamesReachGeneratorUnchanged(t *testing.T) {
	for _, tc := range []struct {
		name, stack, app string
	}{
		{"capitalised", "swift-swiftui-ios", "ProbeApp"},
		{"lowercase_underscore", "swift-swiftui-ios", "probe_app"},
		{"digit_and_hyphen", "elixir-phoenix-liveview", "0-App_1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, log := fixture(t)
			commands := map[string]string{
				"create": `mkdir -p {{app}}; printf 'create %s\n' {{app}} >> "$LOG"`,
				"build":  `printf 'build %s\n' {{app}} >> "$LOG"`,
				"test":   `printf 'test %s\n' {{app}} >> "$LOG"`,
				"run":    `printf 'run %s\n' {{app}} >> "$LOG"`,
			}
			prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/generators/"+tc.stack+".json" {
					t.Errorf("request path: got %q, want %q", r.URL.Path, "/generators/"+tc.stack+".json")
				}
				json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{"commands": commands}}})
			})
			target := filepath.Join(s.Cwd, "target")
			exit, path, err := Generate(s, tc.stack, tc.app, target, prefix)
			wantPath := filepath.Join(target, tc.app)
			if exit != 0 || err != nil || path != wantPath {
				t.Fatalf("Generate: got exit=%d path=%q err=%v; want exit=0 path=%q err=nil", exit, path, err, wantPath)
			}
			data, err := os.ReadFile(log)
			if err != nil {
				t.Fatal(err)
			}
			want := "create " + tc.app + "\nbuild " + tc.app + "\ntest " + tc.app + "\nrun " + tc.app + "\n"
			if string(data) != want {
				t.Fatalf("commands: got %q, want %q", string(data), want)
			}
		})
	}
}

func TestGeneratorRefusalIsPrintedOnStderr(t *testing.T) {
	s, log := fixture(t)
	var stderr bytes.Buffer
	s.Stderr = &stderr
	const genErr = "swift-gen: invalid app name RejectMe"
	commands := map[string]string{
		"create": `printf 'create %s\n' {{app}} >> "$LOG"; printf '%s\n' '` + genErr + `' >&2; exit 3`,
		"build":  `printf 'build %s\n' {{app}} >> "$LOG"`,
		"test":   `printf 'test %s\n' {{app}} >> "$LOG"`,
		"run":    `printf 'run %s\n' {{app}} >> "$LOG"`,
	}
	prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{"commands": commands}}})
	})
	exit, path, err := Generate(s, "swift-swiftui-ios", "RejectMe", filepath.Join(s.Cwd, "target"), prefix)
	if exit == 0 || path != "" || err == nil {
		t.Fatalf("Generate: got exit=%d path=%q err=%v; want non-zero exit, empty path, err!=nil", exit, path, err)
	}
	if !strings.Contains(stderr.String(), genErr) {
		t.Errorf("stderr: got %q; want substring %q", stderr.String(), genErr)
	}
	data, readErr := os.ReadFile(log)
	if readErr != nil || string(data) != "create RejectMe\n" {
		t.Fatalf("commands: got %q err=%v; want %q", string(data), readErr, "create RejectMe\n")
	}
}

func TestFailedPhoenixCheckLeavesScaffoldUncommitted(t *testing.T) {
	s, _ := fixture(t)
	s.Env = append(s.Env, "FAIL_CHECK=1")
	exit, path, err := Generate(s, "elixir-phoenix-liveview", "app", "target", phoenixMenu(t))
	if exit != 1 || path != "" || err == nil {
		t.Fatalf("result: %d %q %v", exit, path, err)
	}
	root := filepath.Join(s.Cwd, "target", "app")
	if _, err := os.Stat(filepath.Join(root, "Makefile")); err != nil {
		t.Fatalf("scaffold missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".git")); !os.IsNotExist(err) {
		t.Fatalf("failed check initialized git: %v", err)
	}
}

func TestMissingConfigLineLeavesConfigUnchanged(t *testing.T) {
	for _, tc := range []struct {
		name     string
		env      string
		wantText string
	}{
		{"without localhost line", "NO_HOST=1", "  hostname: \"localhost_extra\",\n"},
		{"without config files", "NO_CONFIG=1", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, log := fixture(t)
			s.Env = append(s.Env, tc.env)
			exit, path, err := Generate(s, "elixir-phoenix-liveview", "app", "target", phoenixMenu(t))
			if exit != 0 || err != nil {
				t.Fatalf("got exit=%d path=%q err=%v; want exit=0 err=nil", exit, path, err)
			}
			for _, env := range []string{"dev", "test"} {
				cfgPath := filepath.Join(path, "config", env+".exs")
				data, readErr := os.ReadFile(cfgPath)
				if tc.wantText == "" {
					if !os.IsNotExist(readErr) {
						t.Fatalf("config/%s.exs: got err=%v data=%q; want not exist", env, readErr, data)
					}
					continue
				}
				if readErr != nil {
					t.Fatalf("reading config/%s.exs: %v", env, readErr)
				}
				if string(data) != tc.wantText {
					t.Errorf("config/%s.exs got %q, want %q", env, string(data), tc.wantText)
				}
			}
			data, err := os.ReadFile(log)
			if err != nil {
				t.Fatal(err)
			}
			assertCheckTrace(t, data, "archive.install hex phx_new --force\nphx.new app --database postgres --install\nphx.gen.auth Accounts User users\nanswer=y\ndeps.get\n", false)
			cmd := exec.Command("git", "rev-list", "--count", "HEAD")
			cmd.Dir = path
			if out, err := cmd.CombinedOutput(); err != nil || string(out) != "1\n" {
				t.Fatalf("commits got %q err=%v; want \"1\\n\"", out, err)
			}
		})
	}
}

func fixture(t *testing.T) (*sys.Session, string) {
	t.Helper()
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
printf '%s\n' "$*" >> "$LOG"
case "$1" in
format)
 if [ -n "$FAIL_CHECK" ]; then exit 1; fi
 ;;
phx.new)
 mkdir -p "$2/config"
 echo '[]' > "$2/mix.exs"
 if [ -n "$CREDO" ]; then echo '{:credo, "~> 1.7"}' >> "$2/mix.exs"; fi
 if [ -z "$NO_CONFIG" ]; then
  for env in dev test; do
   if [ -n "$NO_HOST" ]; then echo '  hostname: "localhost_extra",'; else echo '  hostname: "localhost",'; fi > "$2/config/$env.exs"
  done
 fi
 ;;
phx.gen.auth)
 read -r answer
 echo "answer=$answer" >> "$LOG"
 ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "mix"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(root, "commands")
	env := append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "LOG="+log,
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com")
	s := sys.NewWith(env, root)
	s.Stdout, s.Stderr = io.Discard, io.Discard
	return s, log
}

func TestGenerateIgnoresInheritedGitRepository(t *testing.T) {
	s, _ := fixture(t)
	other := filepath.Join(s.Cwd, "other")
	if err := os.Mkdir(other, 0755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "init", other)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %s %v", out, err)
	}
	s.Env = append(s.Env, "GIT_DIR="+filepath.Join(other, ".git"), "GIT_WORK_TREE="+other)
	exit, path, err := Generate(s, "elixir-phoenix-liveview", "app", "target", phoenixMenu(t))
	if exit != 0 || err != nil {
		t.Fatalf("Generate: %d %v", exit, err)
	}
	cmd = exec.Command("git", "-C", path, "rev-list", "--count", "HEAD")
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != "1\n" {
		t.Fatalf("generated commit: %s %v", out, err)
	}
	cmd = exec.Command("git", "-C", other, "rev-parse", "--verify", "HEAD")
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("unexpected commit in other repository: %s", out)
	}
}

func menu(t *testing.T, handler http.HandlerFunc) string {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server.URL + "/generators/"
}

func commandMenu(t *testing.T, commands []string) string {
	t.Helper()
	return menu(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/generators/elixir-phoenix-liveview.json" {
			t.Errorf("request: %s %s", r.Method, r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{
			map[string]any{"commands": commands}, map[string]any{"commands": []string{"exit 99"}},
		}})
	})
}

func phoenixMenu(t *testing.T) string {
	t.Helper()
	return commandMenu(t, []string{
		"mix archive.install hex phx_new --force", "mix phx.new {{app}} --database postgres --install", "cd {{app}}",
		"yes y | mix phx.gen.auth Accounts User users", "mix deps.get",
	})
}

func TestMenuCommandsAndDirectories(t *testing.T) {
	s, log := fixture(t)
	prefix := commandMenu(t, []string{
		`echo '{{app}} {{app}}' >> "$LOG"`, `pwd -P >> "$LOG"`, "mix phx.new {{app}}", "cd {{app}}",
		`pwd -P >> "$LOG"`, "cd ..", `pwd -P >> "$LOG"`, "cd " + s.Cwd, `pwd -P >> "$LOG"`,
	})
	exit, path, err := Generate(s, "elixir-phoenix-liveview", "my_app", "target", prefix)
	if exit != 0 || err != nil {
		t.Fatalf("Generate: %d %v", exit, err)
	}
	target := filepath.Join(s.Cwd, "target")
	want := "my_app my_app\n" + target + "\nphx.new my_app\n" + path + "\n" + target + "\n" + s.Cwd + "\n"
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	assertCheckTrace(t, data, want, false)
}

func TestBadMenuStopsBeforeAnything(t *testing.T) {
	for _, name := range []string{"404", "commands", "{{name}}"} {
		t.Run(name, func(t *testing.T) {
			s, log := fixture(t)
			var prefix string
			if name == "{{name}}" {
				prefix = commandMenu(t, []string{`echo ran >> "$LOG"`, "echo {{name}}"})
			} else {
				prefix = menu(t, func(w http.ResponseWriter, r *http.Request) {
					if name == "404" {
						w.WriteHeader(http.StatusNotFound)
					} else {
						io.WriteString(w, `{"starting_points":[{}]}`)
					}
				})
			}
			exit, path, err := Generate(s, "elixir-phoenix-liveview", "app", "target", prefix)
			reason := name
			if name == "404" {
				reason = prefix + "elixir-phoenix-liveview.json"
			}
			if exit != 1 || path != "" || err == nil || !strings.Contains(err.Error(), reason) {
				t.Fatalf("result: %d %q %v; want reason %s", exit, path, err, reason)
			}
			if _, err := os.Stat(log); !os.IsNotExist(err) {
				t.Fatalf("command ran: %v", err)
			}
			if _, err := os.Stat(filepath.Join(s.Cwd, "target")); !os.IsNotExist(err) {
				t.Fatalf("target created: %v", err)
			}
		})
	}
}

func TestNamedCommands(t *testing.T) {
	names := []string{"create", "build", "test", "run"}
	for _, missing := range append([]string{""}, names...) {
		t.Run("missing="+missing, func(t *testing.T) {
			s, log := fixture(t)
			commands := map[string]string{
				"create": `mkdir {{app}}; echo "create $PWD {{app}} {{app}}" >> "$LOG"`,
				"build":  `echo "build $PWD" >> "$LOG"`,
				"test":   `echo "test $PWD" >> "$LOG"`,
				"run":    `echo "run $PWD" >> "$LOG"`,
			}
			if missing != "" {
				delete(commands, missing)
			}
			prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/generators/go-service.json" {
					t.Errorf("path: %s", r.URL.Path)
				}
				json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{"commands": commands}}})
			})
			exit, path, err := Generate(s, "go-service", "my_app", "target", prefix)
			target := filepath.Join(s.Cwd, "target")
			if missing != "" {
				if exit != 1 || path != "" || err == nil || !strings.Contains(err.Error(), missing) {
					t.Fatalf("result: %d %q %v", exit, path, err)
				}
				for _, name := range names {
					if name != missing && strings.Contains(err.Error(), name) {
						t.Errorf("error names %s: %v", name, err)
					}
				}
				if _, err := os.Stat(target); !os.IsNotExist(err) {
					t.Fatalf("target created: %v", err)
				}
				if _, err := os.Stat(log); !os.IsNotExist(err) {
					t.Fatalf("command ran: %v", err)
				}
				return
			}
			if exit != 0 || err != nil || path != filepath.Join(target, "my_app") {
				t.Fatalf("result: %d %q %v", exit, path, err)
			}
			data, err := os.ReadFile(log)
			want := "create " + target + " my_app my_app\nbuild " + path + "\ntest " + path + "\nrun " + path + "\n"
			if err != nil || string(data) != want {
				t.Fatalf("commands: %q %v; want %q", data, err, want)
			}
			for _, name := range []string{"Makefile", ".git"} {
				if _, err := os.Stat(filepath.Join(path, name)); !os.IsNotExist(err) {
					t.Errorf("unexpected %s: %v", name, err)
				}
			}
		})
	}
}

func TestGenerateMenuPrefixSlash(t *testing.T) {
	for _, tc := range []struct {
		name      string
		trimSlash bool
	}{
		{"with trailing slash", false},
		{"without trailing slash", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := fixture(t)
			paths := make(chan string, 1)
			prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
				paths <- r.URL.Path
				io.WriteString(w, `{"starting_points":[{"commands":["mkdir {{app}}", "true", "true", "true"]}]}`)
			})
			if tc.trimSlash {
				prefix = strings.TrimSuffix(prefix, "/")
			}
			exit, path, err := Generate(s, "go-cli", "demo", "target", prefix)
			if exit != 0 || err != nil || path != filepath.Join(s.Cwd, "target", "demo") {
				t.Fatalf("Generate: exit %d path %q error %v; expected success and generated path", exit, path, err)
			}
			if got := <-paths; got != "/generators/go-cli.json" {
				t.Errorf("request path: %q; expected %q", got, "/generators/go-cli.json")
			}
		})
	}
}

func TestFetchMenuTimeout(t *testing.T) {
	const timeout = 150 * time.Millisecond
	cases := []struct {
		name        string
		partialBody bool
	}{
		{name: "silent menu", partialBody: false},
		{name: "partial body", partialBody: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := fixture(t)
			release := make(chan struct{})
			prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
				if tc.partialBody {
					w.Header().Set("Content-Type", "application/json")
					w.Header().Set("Content-Length", "1000")
					w.WriteHeader(http.StatusOK)
					_, _ = io.WriteString(w, `{"starting_points":[`)
					if f, ok := w.(http.Flusher); ok {
						f.Flush()
					}
				}
				<-release
			})
			t.Cleanup(func() { close(release) })
			wantAddr := prefix + "sample-stack.json"
			_, _, exit, err := fetchMenuWithTimeout(s, "sample-stack", prefix, timeout)
			if exit != 1 {
				t.Fatalf("got exit=%d, want 1 (err=%v)", exit, err)
			}
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("got err=%v, want context.DeadlineExceeded", err)
			}
			if !strings.Contains(err.Error(), wantAddr) {
				t.Errorf("got err=%q, want address %q", err.Error(), wantAddr)
			}
			if !strings.Contains(err.Error(), timeout.String()) {
				t.Errorf("got err=%q, want duration %q", err.Error(), timeout.String())
			}
		})
	}
}

func TestCaptureScriptsGenerated(t *testing.T) {
	t.Run("phoenix unnamed commits scripts", func(t *testing.T) {
		s, log := fixture(t)
		exit, appDir, err := Generate(s, "elixir-phoenix-liveview", "my_app", "target", phoenixMenu(t))
		if exit != 0 || err != nil {
			t.Fatalf("Generate: got exit=%d err=%v; want 0 nil", exit, err)
		}
		data, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		assertCheckTrace(t, data, "archive.install hex phx_new --force\nphx.new my_app --database postgres --install\nphx.gen.auth Accounts User users\nanswer=y\ndeps.get\n", false)
		cmd := exec.Command("git", "ls-tree", "--name-only", "-r", "HEAD")
		cmd.Dir = appDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git ls-tree: %s %v", out, err)
		}
		files := string(out)
		for _, want := range []string{"scripts/capture-screen\n", "scripts/README.md\n"} {
			if !strings.Contains(files, want) {
				t.Errorf("initial commit files %q missing %q", files, want)
			}
		}
		info, err := os.Stat(filepath.Join(appDir, "scripts", "capture-screen"))
		if err != nil || info.Mode()&0o111 == 0 {
			t.Fatalf("capture-screen stat: info=%v err=%v; want executable file", info, err)
		}
	})

	cases := []struct {
		name    string
		stack   string
		named   bool
		want    bool
		wantURL string
		wantIOS bool
	}{
		{name: "ios named", stack: "swift-swiftui-ios", named: true, want: true, wantIOS: true},
		{name: "ios unnamed", stack: "swift-swiftui-ios", named: false, want: true, wantIOS: true},
		{name: "next named", stack: "typescript-next-node", named: true, want: true, wantURL: "http://127.0.0.1:3000"},
		{name: "vite unnamed", stack: "typescript-react-vite-browser", named: false, want: true, wantURL: "http://127.0.0.1:5173"},
		{name: "phoenix named", stack: "elixir-phoenix-liveview", named: true, want: true, wantURL: "http://127.0.0.1:4000"},
		{name: "non-ui named", stack: "go-service", named: true, want: false},
		{name: "non-ui unnamed", stack: "go-service", named: false, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := fixture(t)
			var commands any
			if tc.named {
				commands = map[string]string{
					"create": "mkdir -p {{app}}",
					"build":  "true",
					"test":   "true",
					"run":    "true",
				}
			} else {
				commands = []string{"mkdir -p {{app}}", "cd {{app}}", "true"}
			}
			prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{"commands": commands}}})
			})
			exit, appDir, err := Generate(s, tc.stack, "probe", "target", prefix)
			if exit != 0 || err != nil {
				t.Fatalf("Generate: got exit=%d err=%v; want 0 nil", exit, err)
			}
			driver, err := os.ReadFile(filepath.Join(appDir, "features", "screen", "driver.js"))
			if tc.wantIOS {
				if err != nil || !strings.Contains(string(driver), "const APP = 'probe';") {
					t.Fatalf("screen driver: err=%v; want the app name in it", err)
				}
				driverSrc := string(driver)
				for _, want := range []string{"Array.isArray(parsed)", "!parsed.error", "Array.isArray(parsed.elements)"} {
					if !strings.Contains(driverSrc, want) {
						t.Errorf("screen driver missing %q", want)
					}
				}
				catchIdx := strings.Index(driverSrc, ".catch(")
				endIdx := -1
				if catchIdx >= 0 {
					endIdx = strings.Index(driverSrc[catchIdx:], "});")
				}
				if catchIdx < 0 || endIdx < 0 {
					t.Errorf("screen driver missing preparation catch handler")
				} else {
					catchBody := driverSrc[catchIdx : catchIdx+endIdx]
					stopIdx := strings.Index(catchBody, "stopping = true")
					killIdx := strings.Index(catchBody, "killAll()")
					if stopIdx < 0 || killIdx < 0 || stopIdx > killIdx {
						t.Errorf("screen driver preparation catch handler must set stopping = true before killAll()")
					}
				}
				screenFiles := []string{
					"features/steps/screen.js",
					"features/screen/steps.js",
					"features/screen/driver.js",
					"features/screen/README.md",
					"features/screen/driver/project.yml",
					"features/screen/driver/Host.swift",
					"features/screen/driver/ScreenDriverUITests.swift",
				}
				for _, name := range screenFiles {
					if _, err := os.Stat(filepath.Join(appDir, filepath.FromSlash(name))); err != nil {
						t.Errorf("screen file: %v", err)
					}
				}
				repoReadme, err := os.ReadFile(filepath.Join("..", "README.md"))
				if err != nil {
					t.Fatalf("repo README: %v", err)
				}
				for _, name := range screenFiles {
					if !strings.Contains(string(repoReadme), name) {
						t.Errorf("repo README missing %s", name)
					}
				}
				screenReadme, err := os.ReadFile(filepath.Join(appDir, "features", "screen", "README.md"))
				if err != nil {
					t.Fatalf("screen README: %v", err)
				}
				if strings.Contains(string(screenReadme), "not on the screen fails") {
					t.Errorf("screen README still claims identifiers not on the screen fail")
				}
				for _, want := range []string{`Exact numbers and "same left edge"`, "empty or duplicated", "zero-sized", "zero-opacity", "vertical overlap", "Label"} {
					if !strings.Contains(string(screenReadme), want) {
						t.Errorf("screen README missing %q", want)
					}
				}
				projectYML, err := os.ReadFile(filepath.Join(appDir, "features", "screen", "driver", "project.yml"))
				if err != nil {
					t.Fatalf("driver project.yml: %v", err)
				}
				if strings.Contains(string(projectYML), `iOS: "26.0"`) || !strings.Contains(string(projectYML), `iOS: "17.0"`) {
					t.Errorf("driver project.yml deployment target: got %q; want iOS 17.0", string(projectYML))
				}
				uiTests, err := os.ReadFile(filepath.Join(appDir, "features", "screen", "driver", "ScreenDriverUITests.swift"))
				if err != nil {
					t.Fatalf("ScreenDriverUITests.swift: %v", err)
				}
				uiTestsSrc := string(uiTests)
				for _, want := range []string{"super.record(issue)", "isFinite", "?.host != nil"} {
					if !strings.Contains(uiTestsSrc, want) {
						t.Errorf("ScreenDriverUITests.swift missing %q", want)
					}
				}
				deferIdx := strings.Index(uiTestsSrc, "defer {")
				if deferIdx < 0 {
					t.Errorf("ScreenDriverUITests.swift missing defer block")
				} else {
					rest := uiTestsSrc[deferIdx:]
					depth := 0
					deferBody := ""
					for i := 0; i < len(rest); i++ {
						if rest[i] == '{' {
							depth++
						} else if rest[i] == '}' {
							depth--
							if depth == 0 {
								deferBody = rest[:i+1]
								break
							}
						}
					}
					if !strings.Contains(deferBody, "app.terminate()") {
						t.Errorf("ScreenDriverUITests.swift must call app.terminate() inside defer")
					}
				}
			} else if _, err := os.Stat(filepath.Join(appDir, "features")); !os.IsNotExist(err) {
				t.Fatalf("features dir: got err=%v; want not exist", err)
			}
			scriptsDir := filepath.Join(appDir, "scripts")
			if !tc.want {
				if _, err := os.Stat(scriptsDir); !os.IsNotExist(err) {
					t.Fatalf("scripts dir: got err=%v; want not exist", err)
				}
				return
			}
			scriptPath := filepath.Join(scriptsDir, "capture-screen")
			info, err := os.Stat(scriptPath)
			if err != nil {
				t.Fatalf("capture-screen missing: %v", err)
			}
			if info.Mode()&0o111 == 0 {
				t.Fatalf("capture-screen mode %o is not executable", info.Mode())
			}
			readmeBytes, err := os.ReadFile(filepath.Join(scriptsDir, "README.md"))
			if err != nil {
				t.Fatalf("README.md missing: %v", err)
			}
			readme := string(readmeBytes)
			if tc.wantIOS {
				if !strings.Contains(readme, "-screen") {
					t.Errorf("iOS README %q missing -screen", readme)
				}
			} else {
				if !strings.Contains(readme, "route") {
					t.Errorf("web README %q missing route", readme)
				}
			}

			runScript := func(args []string, env []string) (int, string, string) {
				t.Helper()
				toolBin := t.TempDir()
				toolLog := filepath.Join(t.TempDir(), "calls")
				shim := `#!/bin/sh
if [ "${FAIL_TOOL:-}" = "1" ]; then
  printf 'line one\nline two\n' >&2
  exit 1
fi
printf '%s\n' "$*" >> "$TOOL_LOG"
`
				for _, name := range []string{"xcrun", "npx"} {
					if err := os.WriteFile(filepath.Join(toolBin, name), []byte(shim), 0o755); err != nil {
						t.Fatal(err)
					}
				}
				cmd := exec.Command(scriptPath, args...)
				cmd.Env = append([]string{"PATH=" + toolBin + ":/usr/bin:/bin", "TOOL_LOG=" + toolLog}, env...)
				var stderr bytes.Buffer
				cmd.Stderr = &stderr
				runErr := cmd.Run()
				code := 0
				if runErr != nil {
					var exitErr *exec.ExitError
					if errors.As(runErr, &exitErr) {
						code = exitErr.ExitCode()
					} else {
						t.Fatalf("exec %s: %v", scriptPath, runErr)
					}
				}
				logged, _ := os.ReadFile(toolLog)
				return code, stderr.String(), string(logged)
			}

			captureDir := t.TempDir()
			code, stderr, logged := runScript([]string{"home"}, []string{"KOGEN_CAPTURE_DIR=" + captureDir})
			if code != 0 {
				t.Fatalf("capture-screen home: got exit=%d stderr=%q; want 0", code, stderr)
			}
			outPNG := filepath.Join(captureDir, "home.png")
			if tc.wantIOS {
				want := "simctl launch booted com.example.probe -screen home\nsimctl io booted screenshot " + outPNG + "\n"
				if logged != want {
					t.Fatalf("xcrun calls: got %q; want %q", logged, want)
				}
			} else {
				want := "playwright screenshot --viewport-size=393,852 " + tc.wantURL + "/home " + outPNG + "\n"
				if logged != want {
					t.Fatalf("npx calls: got %q; want %q", logged, want)
				}
				code, stderr, logged = runScript([]string{"home", "/a/b"}, []string{"KOGEN_CAPTURE_DIR=" + captureDir, "KOGEN_APP_URL=http://127.0.0.1:8080"})
				wantOverride := "playwright screenshot --viewport-size=393,852 http://127.0.0.1:8080/a/b " + outPNG + "\n"
				if code != 0 || logged != wantOverride {
					t.Fatalf("override capture: got code=%d stderr=%q logged=%q; want 0 %q", code, stderr, logged, wantOverride)
				}
			}

			notADir := filepath.Join(t.TempDir(), "file")
			if err := os.WriteFile(notADir, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			for _, bad := range []struct {
				name        string
				args        []string
				env         []string
				mustContain string
			}{
				{name: "unset dir", args: []string{"home"}, env: nil, mustContain: "KOGEN_CAPTURE_DIR"},
				{name: "empty dir", args: []string{"home"}, env: []string{"KOGEN_CAPTURE_DIR="}, mustContain: "KOGEN_CAPTURE_DIR"},
				{name: "dir is file", args: []string{"home"}, env: []string{"KOGEN_CAPTURE_DIR=" + notADir}, mustContain: "KOGEN_CAPTURE_DIR"},
				{name: "missing screen", args: nil, env: []string{"KOGEN_CAPTURE_DIR=" + captureDir}},
				{name: "malformed screen", args: []string{"Home Page"}, env: []string{"KOGEN_CAPTURE_DIR=" + captureDir}},
				{name: "tool failure", args: []string{"home"}, env: []string{"KOGEN_CAPTURE_DIR=" + captureDir, "FAIL_TOOL=1"}},
			} {
				t.Run("reject "+bad.name, func(t *testing.T) {
					code, stderr, logged := runScript(bad.args, bad.env)
					if code == 0 {
						t.Fatalf("got exit=0 stderr=%q; want non-zero", stderr)
					}
					msg := strings.TrimSpace(stderr)
					if msg == "" || strings.Contains(msg, "\n") || !strings.HasSuffix(msg, ".") {
						t.Fatalf("stderr got %q; want one plain sentence", stderr)
					}
					if bad.mustContain != "" && !strings.Contains(msg, bad.mustContain) {
						t.Errorf("stderr got %q; want %q", msg, bad.mustContain)
					}
					if logged != "" {
						t.Errorf("tool invoked on invalid input: %q", logged)
					}
				})
			}
		})
	}
}
