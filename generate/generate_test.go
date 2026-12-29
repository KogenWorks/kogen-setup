package generate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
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
		{"leading_dot", "elixir-phoenix-liveview", ".app", false, true},
		{"trailing_dot", "elixir-phoenix-liveview", "app.", false, true},
		{"double_dot", "elixir-phoenix-liveview", "a..b", false, true},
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
				for _, want := range []string{"ASCII letters", "digits", "underscores", "hyphens", "dots"} {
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
		{"dotted_domain", "astro-content", "supercoding.org"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, log := fixture(t)
			addStubSpecTools(t, s)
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
			if tc.stack == "elixir-phoenix-liveview" {
				want += "test spec/app_spec_test.exs\n"
			}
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
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com")
	s := sys.NewWith(env, root)
	s.Stdout, s.Stderr = io.Discard, io.Discard
	return s, log
}

func addStubSpecTools(t *testing.T, s *sys.Session) {
	t.Helper()
	bin := filepath.Join(s.Cwd, "bin")
	for _, name := range []string{"go", "gofmt", "cargo", "uv", "node", "xcodebuild", "php"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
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

func passGoSpecCheck(t *testing.T, bin string) {
	t.Helper()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\ncase \"$*\" in *\"-tags spec\"*) exit 0;; esac\nexec " + shellQuote(goBin) + " \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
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
			addStubSpecTools(t, s)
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
			if _, err := os.Stat(filepath.Join(path, "Makefile")); !os.IsNotExist(err) {
				t.Errorf("unexpected Makefile: %v", err)
			}
			if _, err := os.Stat(filepath.Join(path, ".git")); err != nil {
				t.Errorf("missing .git: %v", err)
			}
			if _, err := os.Stat(filepath.Join(path, ".gitignore")); err != nil {
				t.Errorf("missing .gitignore: %v", err)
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
			addStubSpecTools(t, s)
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
			addStubSpecTools(t, s)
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
				screenCmd := filepath.Join(appDir, "scripts", "screen")
				screenInfo, err := os.Stat(screenCmd)
				if err != nil {
					t.Fatalf("scripts/screen missing: %v", err)
				}
				if !screenInfo.Mode().IsRegular() || screenInfo.Mode()&0o111 == 0 {
					t.Fatalf("scripts/screen mode %o is not executable regular file", screenInfo.Mode())
				}
				if !strings.Contains(string(repoReadme), "scripts/screen") {
					t.Errorf("repo README missing scripts/screen")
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
				if _, err := os.Stat(filepath.Join(scriptsDir, "screen")); !os.IsNotExist(err) {
					t.Fatalf("non-iOS scripts/screen: got err=%v; want not exist", err)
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

func writeTestPNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func solidPNG(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func TestIOSScreenCommand(t *testing.T) {
	nodePath := os.Getenv("KOGEN_NODE")
	if nodePath == "" {
		var err error
		nodePath, err = exec.LookPath("node")
		if err != nil {
			t.Fatalf("node not found: %v", err)
		}
	}

	s, _ := fixture(t)
	addStubSpecTools(t, s)
	prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"starting_points": []any{
				map[string]any{"commands": []string{"mkdir -p {{app}}", "cd {{app}}", "true"}},
			},
		})
	})
	exit, appDir, err := Generate(s, "swift-swiftui-ios", "probe", "target", prefix)
	if exit != 0 || err != nil {
		t.Fatalf("Generate: got exit=%d err=%v; want 0 nil", exit, err)
	}
	scriptPath := filepath.Join(appDir, "scripts", "screen")

	fixtures := t.TempDir()
	picPath := filepath.Join(fixtures, "approved.png")
	writeTestPNG(t, picPath, solidPNG(2, 4, color.RGBA{255, 0, 0, 255}))

	jpegPicPath := filepath.Join(fixtures, "approved.jpg")
	var jpegBytes bytes.Buffer
	if err := jpeg.Encode(&jpegBytes, solidPNG(2, 4, color.RGBA{255, 0, 0, 255}), &jpeg.Options{Quality: 100}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(jpegPicPath, jpegBytes.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	goodShot := filepath.Join(fixtures, "good.png")
	writeTestPNG(t, goodShot, solidPNG(4, 8, color.RGBA{0, 255, 0, 255}))

	blackShot := filepath.Join(fixtures, "black.png")
	writeTestPNG(t, blackShot, solidPNG(4, 8, color.RGBA{0, 0, 0, 255}))

	onePixel := solidPNG(4, 8, color.RGBA{0, 0, 0, 255})
	onePixel.SetRGBA(0, 0, color.RGBA{1, 0, 0, 255})
	onePixelShot := filepath.Join(fixtures, "onepixel.png")
	writeTestPNG(t, onePixelShot, onePixel)

	badPic := filepath.Join(fixtures, "bad.png")
	if err := os.WriteFile(badPic, []byte("not a png"), 0o644); err != nil {
		t.Fatal(err)
	}
	whole, err := os.ReadFile(goodShot)
	if err != nil {
		t.Fatal(err)
	}
	truncatedPic := filepath.Join(fixtures, "truncated.png")
	if err := os.WriteFile(truncatedPic, whole[:len(whole)-12], 0o644); err != nil {
		t.Fatal(err)
	}

	toolBin := t.TempDir()
	if filepath.Base(nodePath) != "node" {
		if err := os.Symlink(nodePath, filepath.Join(toolBin, "node")); err != nil {
			t.Fatal(err)
		}
	}

	xcodegenShim := "#!/bin/sh\nprintf 'xcodegen %s\\n' \"$*\" >> \"$TOOL_LOG\"\n"
	plutilShim := "#!/bin/sh\nprintf 'plutil %s\\n' \"$*\" >> \"$TOOL_LOG\"\nprintf 'com.example.probe\\n'\n"
	runnerJS := filepath.Join(toolBin, "runner.js")
	runnerSrc := `const fs = require('node:fs');
const http = require('node:http');
const base = process.env.TEST_RUNNER_SCREEN_CONTROL_URL;
const log = process.env.TOOL_LOG;
const failSnap = process.env.FAIL_SNAPSHOT === '1';
function req(p, body) {
  return new Promise((resolve, reject) => {
    const r = http.request(base + p, { method: body === undefined ? 'GET' : 'POST' }, (res) => {
      let data = '';
      res.setEncoding('utf8');
      res.on('data', (c) => { data += c; });
      res.on('end', () => resolve({ status: res.statusCode, data }));
    });
    r.on('error', reject);
    if (body !== undefined) r.write(body);
    r.end();
  });
}
(async () => {
  for (;;) {
    const res = await req('/next');
    if (res.status === 204) {
      if (process.env.POLLS_FILE) fs.writeFileSync(process.env.POLLS_FILE, '');
      await new Promise((r) => setTimeout(r, 20));
      continue;
    }
    const cmd = JSON.parse(res.data);
    fs.appendFileSync(log, 'runner ' + cmd.action + (cmd.screen ? ' ' + cmd.screen : '') + '\n');
    if (cmd.action === 'quit') process.exit(0);
    if (cmd.action === 'launch') {
      await req('/result', JSON.stringify({ id: cmd.id, elements: [] }));
    } else if (failSnap) {
      await req('/result', JSON.stringify({ id: cmd.id, error: 'Application com.example.probe is not running' }));
    } else {
      await req('/result', JSON.stringify({ id: cmd.id, elements: [{ parent: -1, id: '', label: '', value: '', x: 0, y: 0, width: 393, height: 852 }] }));
    }
  }
})().catch((e) => { process.stderr.write(e.message + '\n'); process.exit(1); });
`
	if err := os.WriteFile(runnerJS, []byte(runnerSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	xcodebuildShim := `#!/bin/sh
set -eu
printf 'xcodebuild %s\n' "$*" >> "$TOOL_LOG"
case "${1:-}" in
  build)
    if [ -n "${BUILD_WAITS:-}" ]; then
      : > "$BUILD_WAITS"
      while [ -f "$BUILD_WAITS" ]; do sleep 0.1; done
    fi
    if [ "${FAIL_BUILD:-}" = "1" ]; then
      printf "Sources/App.swift:7:5: error: cannot find 'missing' in scope\n" >&2
      awk -v n="${MORE_ERRORS:-0}" 'BEGIN { for (i = 1; i <= n; i++) print "Sources/More.swift:" i ":1: error: more" }' >&2
      exit 65
    fi
    mkdir -p build/Build/Products/Debug-iphonesimulator/probe.app
    printf 'plist\n' > build/Build/Products/Debug-iphonesimulator/probe.app/Info.plist
    ;;
  build-for-testing)
    mkdir -p build/screen-driver/derived/Build/Products
    printf 'run\n' > build/screen-driver/derived/Build/Products/ScreenDriver.xctestrun
    ;;
  test-without-building)
    exec "$TEST_NODE" "$RUNNER_JS"
    ;;
esac
`
	xcrunShim := `#!/bin/sh
set -eu
printf 'xcrun %s\n' "$*" >> "$TOOL_LOG"
if [ "${1:-}" = "swift" ]; then
  if [ -n "${POLLS_FILE:-}" ] && [ "$#" = 5 ]; then
    rm -f "$POLLS_FILE"
    i=0
    while [ ! -f "$POLLS_FILE" ]; do
      i=$((i + 1))
      if [ "$i" -gt 300 ]; then
        echo "the driver stopped answering its runner" >&2
        exit 1
      fi
      sleep 0.1
    done
  fi
  if [ -x /usr/bin/xcrun ]; then
    exec /usr/bin/xcrun "$@"
  fi
  if [ "$#" = 3 ]; then
    case "$3" in *bad.png|*truncated.png) exit 1 ;; esac
  elif cmp -s "$4" "$SHOT_BLACK"; then
    echo "The screen is black: $4" >&2
    exit 2
  else
    cp "$4" "$5"
  fi
  exit 0
fi
if [ "${1:-}" = "simctl" ] && [ "${2:-}" = "launch" ]; then
  if [ "${APP_QUITS:-}" = "1" ]; then
    sh -c 'echo com.example.probe: $$'
  else
    echo "com.example.probe: $PPID"
  fi
  exit 0
fi
if [ "${1:-}" = "simctl" ] && [ "${2:-}" = "list" ]; then
  printf '{"devices":{"com.apple.CoreSimulator.SimRuntime.iOS-17-2":[{"name":"iPhone 17","udid":"OLD-UDID"}],"com.apple.CoreSimulator.SimRuntime.iOS-17-10":[{"name":"iPhone 17","udid":"NEW-UDID"}]}}\n'
  exit 0
fi
if [ "${1:-}" = "simctl" ] && [ "${2:-}" = "io" ]; then
  count=0
  if [ -f "$SHOT_COUNT_FILE" ]; then
    count=$(cat "$SHOT_COUNT_FILE")
  fi
  count=$((count + 1))
  printf '%s' "$count" > "$SHOT_COUNT_FILE"
  out=""
  for a in "$@"; do out="$a"; done
  if [ "$count" -le "${BLACK_COUNT:-0}" ]; then
    cp "$SHOT_BLACK" "$out"
  else
    cp "$SHOT_GOOD" "$out"
  fi
fi
`
	for name, body := range map[string]string{
		"xcodegen":   xcodegenShim,
		"plutil":     plutilShim,
		"xcodebuild": xcodebuildShim,
		"xcrun":      xcrunShim,
	} {
		if err := os.WriteFile(filepath.Join(toolBin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	home := t.TempDir()
	udid := fmt.Sprintf("FIXED-%d", time.Now().UnixNano())

	runScreen := func(args []string, extraEnv []string) (int, string, string) {
		t.Helper()
		toolLog := filepath.Join(t.TempDir(), "calls")
		countFile := filepath.Join(t.TempDir(), "count")
		cmd := exec.Command(scriptPath, args...)
		cmd.Env = append([]string{
			"PATH=" + toolBin + ":" + filepath.Dir(nodePath) + ":/usr/bin:/bin",
			"TOOL_LOG=" + toolLog,
			"TEST_NODE=" + nodePath,
			"RUNNER_JS=" + runnerJS,
			"SHOT_COUNT_FILE=" + countFile,
			"SHOT_GOOD=" + goodShot,
			"SHOT_BLACK=" + blackShot,
			"HOME=" + home,
		}, extraEnv...)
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

	t.Run("happy path with chosen simulator", func(t *testing.T) {
		outDir := filepath.Join(t.TempDir(), "shots")
		code, stderr, logged := runScreen([]string{"taskDetail", picPath, outDir}, []string{"KOGEN_SIMULATOR_UDID=" + udid})
		if code != 0 {
			t.Fatalf("exit=%d stderr=%q log=%q", code, stderr, logged)
		}
		if _, err := os.Stat(filepath.Join(outDir, "taskDetail.png")); err != nil {
			t.Fatalf("capture missing: %v", err)
		}
		sideFile, err := os.Open(filepath.Join(outDir, "taskDetail-side.png"))
		if err != nil {
			t.Fatalf("side-by-side missing: %v", err)
		}
		defer sideFile.Close()
		for _, want := range []string{
			"xcodegen generate --quiet",
			"xcodebuild build -project probe.xcodeproj -scheme probe -destination platform=iOS Simulator,id=" + udid + " -derivedDataPath " + filepath.Join(appDir, "build"),
			"xcrun simctl bootstatus " + udid + " -b",
			"xcrun simctl install " + udid,
			"runner launch taskDetail",
			"runner quit",
		} {
			if !strings.Contains(logged, want) {
				t.Errorf("log missing %q:\n%s", want, logged)
			}
		}
		if _, err := os.Stat("/usr/bin/xcrun"); err != nil {
			for _, want := range []string{"features/screen/image.swift " + picPath + "\n", "features/screen/image.swift " + picPath + " " + filepath.Join(outDir, "taskDetail.png") + " " + sideFile.Name()} {
				if !strings.Contains(logged, want) {
					t.Errorf("log missing %q:\n%s", want, logged)
				}
			}
			return
		}
		img, err := png.Decode(sideFile)
		if err != nil {
			t.Fatalf("decode side-by-side: %v", err)
		}
		if img.Bounds().Dx() != 24 || img.Bounds().Dy() != 8 {
			t.Fatalf("side-by-side size %dx%d; want 24x8", img.Bounds().Dx(), img.Bounds().Dy())
		}
		for _, check := range []struct {
			name string
			x, y int
			want color.RGBA
		}{
			{"left picture", 0, 0, color.RGBA{255, 0, 0, 255}},
			{"grey gap", 4, 0, color.RGBA{128, 128, 128, 255}},
			{"right capture", 20, 0, color.RGBA{0, 255, 0, 255}},
		} {
			got := color.RGBAModel.Convert(img.At(check.x, check.y)).(color.RGBA)
			if got != check.want {
				t.Errorf("%s pixel (%d,%d): got %v; want %v", check.name, check.x, check.y, got, check.want)
			}
		}
	})

	t.Run("newest iOS runtime selected numerically and JPEG picture", func(t *testing.T) {
		outDir := filepath.Join(t.TempDir(), "shots")
		var (
			code           int
			stderr, logged string
		)
		// The hold is the real per-user one, so another run on this host may have it for a while.
		for {
			code, stderr, logged = runScreen([]string{"home", jpegPicPath, outDir}, nil)
			if !strings.Contains(stderr, "Another scripts/screen run is using simulator ") {
				break
			}
			time.Sleep(500 * time.Millisecond)
		}
		if code != 0 {
			t.Fatalf("exit=%d stderr=%q log=%q", code, stderr, logged)
		}
		if !strings.Contains(logged, "NEW-UDID") || strings.Contains(logged, "OLD-UDID") {
			t.Fatalf("expected NEW-UDID only in log:\n%s", logged)
		}
		if _, err := os.Stat(filepath.Join(outDir, "home-side.png")); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("driver answers its runner while the side-by-side is drawn", func(t *testing.T) {
		code, stderr, _ := runScreen(
			[]string{"taskDetail", picPath, t.TempDir()},
			[]string{"KOGEN_SIMULATOR_UDID=" + udid, "POLLS_FILE=" + filepath.Join(t.TempDir(), "polled")},
		)
		if code != 0 {
			t.Fatalf("exit=%d stderr=%q", code, stderr)
		}
	})

	t.Run("black first capture retries and one lit pixel passes", func(t *testing.T) {
		outDir := filepath.Join(t.TempDir(), "shots")
		code, stderr, logged := runScreen(
			[]string{"taskDetail", picPath, outDir},
			[]string{"KOGEN_SIMULATOR_UDID=" + udid, "BLACK_COUNT=1", "SHOT_GOOD=" + onePixelShot, "KOGEN_SCREEN_WAIT_MS=2000"},
		)
		if code != 0 {
			t.Fatalf("exit=%d stderr=%q", code, stderr)
		}
		if strings.Count(logged, "xcrun simctl io "+udid+" screenshot") != 2 {
			t.Errorf("expected 2 screenshots after black retry:\n%s", logged)
		}
		if _, err := os.Stat(filepath.Join(outDir, "taskDetail-side.png")); err != nil {
			t.Fatalf("side-by-side missing: %v", err)
		}
	})

	t.Run("capture staying all black fails without side-by-side", func(t *testing.T) {
		outDir := t.TempDir()
		stale := filepath.Join(outDir, "taskDetail-side.png")
		if err := os.WriteFile(stale, []byte("stale"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, stderr, _ := runScreen(
			[]string{"taskDetail", picPath, outDir},
			[]string{"KOGEN_SIMULATOR_UDID=" + udid, "BLACK_COUNT=99", "KOGEN_SCREEN_WAIT_MS=50"},
		)
		if code == 0 {
			t.Fatalf("expected non-zero exit for all-black capture")
		}
		if !strings.Contains(strings.ToLower(stderr), "black") {
			t.Errorf("stderr %q does not mention black", stderr)
		}
		if _, err := os.Stat(stale); !os.IsNotExist(err) {
			t.Errorf("stale side-by-side still exists: %v", err)
		}
	})

	t.Run("build failure removes a stale side-by-side", func(t *testing.T) {
		outDir := t.TempDir()
		stale := filepath.Join(outDir, "taskDetail-side.png")
		if err := os.WriteFile(stale, []byte("stale"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, _, _ := runScreen(
			[]string{"taskDetail", picPath, outDir},
			[]string{"KOGEN_SIMULATOR_UDID=" + udid, "FAIL_BUILD=1"},
		)
		if code == 0 {
			t.Fatalf("expected non-zero exit on build failure")
		}
		if _, err := os.Stat(stale); !os.IsNotExist(err) {
			t.Errorf("stale side-by-side still exists: %v", err)
		}
	})

	t.Run("app quitting on start fails in seconds", func(t *testing.T) {
		started := time.Now()
		code, stderr, logged := runScreen(
			[]string{"nope", picPath, filepath.Join(t.TempDir(), "shots")},
			[]string{"KOGEN_SIMULATOR_UDID=" + udid, "APP_QUITS=1"},
		)
		if code == 0 || !strings.Contains(stderr, "The app quit when started with -screen nope.") {
			t.Fatalf("exit=%d stderr=%q", code, stderr)
		}
		if strings.Contains(logged, "runner launch") {
			t.Errorf("runner launched an app that quits:\n%s", logged)
		}
		if elapsed := time.Since(started); elapsed > 30*time.Second {
			t.Errorf("took %s", elapsed)
		}
	})

	t.Run("second run refuses while the first holds the lock", func(t *testing.T) {
		first := make(chan int, 1)
		firstOut := filepath.Join(t.TempDir(), "first")
		slow := filepath.Join(t.TempDir(), "building")
		go func() {
			code, _, _ := runScreen([]string{"home", picPath, firstOut}, []string{"KOGEN_SIMULATOR_UDID=" + udid, "BUILD_WAITS=" + slow})
			first <- code
		}()
		for i := 0; ; i++ {
			if _, err := os.Stat(slow); err == nil {
				break
			}
			if i > 3000 {
				t.Fatal("first run never reached the build")
			}
			time.Sleep(20 * time.Millisecond)
		}
		code, stderr, logged := runScreen([]string{"detail", picPath, t.TempDir()}, []string{"KOGEN_SIMULATOR_UDID=" + udid})
		if code == 0 || !strings.Contains(stderr, "Another scripts/screen run is using simulator "+udid) {
			t.Errorf("exit=%d stderr=%q", code, stderr)
		}
		if strings.Contains(logged, "xcodebuild") {
			t.Errorf("second run built:\n%s", logged)
		}
		// The same repository spelled in another letter case, where the file system allows it.
		otherCase := filepath.Join(filepath.Dir(appDir), "PROBE", "scripts", "screen")
		if _, err := os.Stat(otherCase); err == nil {
			toolLog := filepath.Join(t.TempDir(), "calls")
			cmd := exec.Command(otherCase, "detail", picPath, t.TempDir())
			cmd.Env = []string{
				"PATH=" + toolBin + ":" + filepath.Dir(nodePath) + ":/usr/bin:/bin",
				"TOOL_LOG=" + toolLog,
				"HOME=" + home,
				"KOGEN_SIMULATOR_UDID=" + udid + "-other",
			}
			output, runErr := cmd.CombinedOutput()
			if runErr == nil || !strings.Contains(string(output), "Another scripts/screen run is using repository ") {
				t.Errorf("got err=%v output=%q; want a refusal naming the repository", runErr, output)
			}
		}
		if err := os.Remove(slow); err != nil {
			t.Fatal(err)
		}
		if code := <-first; code != 0 {
			t.Errorf("first run exit=%d", code)
		}
	})

	t.Run("picture that is also an output is kept", func(t *testing.T) {
		outDir := t.TempDir()
		own := filepath.Join(outDir, "home-side.png")
		writeTestPNG(t, own, solidPNG(2, 4, color.RGBA{255, 0, 0, 255}))
		code, stderr, logged := runScreen([]string{"home", own, outDir}, nil)
		if code == 0 || !strings.Contains(stderr, "also an output file") || strings.Contains(logged, "xcodebuild") {
			t.Errorf("exit=%d stderr=%q log=%q", code, stderr, logged)
		}
		if _, err := os.Stat(own); err != nil {
			t.Errorf("approved picture was removed: %v", err)
		}
	})

	t.Run("picture that is an output in another letter case is kept", func(t *testing.T) {
		outDir := t.TempDir()
		own := filepath.Join(outDir, "home-side.png")
		writeTestPNG(t, own, solidPNG(2, 4, color.RGBA{255, 0, 0, 255}))
		other := filepath.Join(outDir, "Home-side.png")
		if _, err := os.Stat(other); os.IsNotExist(err) {
			t.Skip("the file system tells the two names apart")
		}
		code, stderr, logged := runScreen([]string{"home", other, outDir}, nil)
		if code == 0 || !strings.Contains(stderr, "also an output file") || strings.Contains(logged, "xcodebuild") {
			t.Errorf("exit=%d stderr=%q log=%q", code, stderr, logged)
		}
		if _, err := os.Stat(own); err != nil {
			t.Errorf("approved picture was removed: %v", err)
		}
	})

	t.Run("unset simulator is held per user whatever HOME is", func(t *testing.T) {
		slow := filepath.Join(t.TempDir(), "building")
		firstOut := filepath.Join(t.TempDir(), "first")
		var first struct {
			code   int
			stderr string
		}
		done := make(chan struct{})
		// The hold is the real per-user one, so another run on this host may have it for a while.
		go func() {
			defer close(done)
			for {
				first.code, first.stderr, _ = runScreen([]string{"home", picPath, firstOut}, []string{"BUILD_WAITS=" + slow})
				if !strings.Contains(first.stderr, "Another scripts/screen run is using simulator ") {
					return
				}
				time.Sleep(500 * time.Millisecond)
			}
		}()
		for {
			if _, err := os.Stat(slow); err == nil {
				break
			}
			select {
			case <-done:
				t.Fatalf("first run never reached the build: exit=%d stderr=%q", first.code, first.stderr)
			case <-time.After(20 * time.Millisecond):
			}
		}
		// A second repository, so that only the simulator hold can refuse it.
		exit, otherApp, err := Generate(s, "swift-swiftui-ios", "probe", "other", prefix)
		if exit != 0 || err != nil {
			t.Fatalf("Generate: got exit=%d err=%v; want 0 nil", exit, err)
		}
		toolLog := filepath.Join(t.TempDir(), "calls")
		cmd := exec.Command(filepath.Join(otherApp, "scripts", "screen"), "home", picPath, t.TempDir())
		cmd.Env = []string{
			"PATH=" + toolBin + ":" + filepath.Dir(nodePath) + ":/usr/bin:/bin",
			"TOOL_LOG=" + toolLog,
			"HOME=" + t.TempDir(),
		}
		output, runErr := cmd.CombinedOutput()
		if runErr == nil || !strings.Contains(string(output), "Another scripts/screen run is using simulator ") {
			t.Errorf("got err=%v output=%q; want a refusal naming the simulator", runErr, output)
		}
		if logged, _ := os.ReadFile(toolLog); strings.Contains(string(logged), "xcodebuild") {
			t.Errorf("second run built:\n%s", logged)
		}
		if err := os.Remove(slow); err != nil {
			t.Fatal(err)
		}
		<-done
		if first.code != 0 {
			t.Errorf("first run: got exit=%d stderr=%q; want 0", first.code, first.stderr)
		}
	})

	t.Run("build failure prints compiler error and writes no files", func(t *testing.T) {
		outDir := filepath.Join(t.TempDir(), "shots")
		code, stderr, _ := runScreen(
			[]string{"taskDetail", picPath, outDir},
			[]string{"KOGEN_SIMULATOR_UDID=" + udid, "FAIL_BUILD=1"},
		)
		if code == 0 {
			t.Fatalf("expected non-zero exit on build failure")
		}
		if !strings.Contains(stderr, "Sources/App.swift:7:5: error: cannot find 'missing' in scope") {
			t.Errorf("stderr missing compiler error: %q", stderr)
		}
		if _, err := os.Stat(outDir); !os.IsNotExist(err) {
			t.Errorf("output folder should not be created on build failure: %v", err)
		}
	})

	t.Run("long build failure is printed whole", func(t *testing.T) {
		code, stderr, _ := runScreen(
			[]string{"taskDetail", picPath, t.TempDir()},
			[]string{"KOGEN_SIMULATOR_UDID=" + udid, "FAIL_BUILD=1", "MORE_ERRORS=5000"},
		)
		if code == 0 {
			t.Fatalf("expected non-zero exit on build failure")
		}
		if got := strings.Count(stderr, ": error: more"); got != 5000 {
			t.Errorf("got %d compiler error lines; want 5000", got)
		}
	})

	t.Run("app not running fails without writing capture or side-by-side", func(t *testing.T) {
		outDir := filepath.Join(t.TempDir(), "shots")
		code, stderr, _ := runScreen(
			[]string{"unknownScreen", picPath, outDir},
			[]string{"KOGEN_SIMULATOR_UDID=" + udid, "FAIL_SNAPSHOT=1"},
		)
		if code == 0 {
			t.Fatalf("expected non-zero exit when app is not running")
		}
		if !strings.Contains(stderr, "not running") {
			t.Errorf("stderr missing not running error: %q", stderr)
		}
		for _, name := range []string{"unknownScreen.png", "unknownScreen-side.png"} {
			if _, err := os.Stat(filepath.Join(outDir, name)); !os.IsNotExist(err) {
				t.Errorf("%s should not exist: %v", name, err)
			}
		}
	})

	notADir := filepath.Join(fixtures, "file-not-dir")
	if err := os.WriteFile(notADir, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []struct {
		name string
		args []string
		env  []string
	}{
		{"wrong arg count", []string{"home", picPath}, nil},
		{"escaping screen id", []string{"../escape", picPath, t.TempDir()}, nil},
		{"missing picture", []string{"home", filepath.Join(fixtures, "missing.png"), t.TempDir()}, nil},
		{"corrupt picture", []string{"home", badPic, t.TempDir()}, nil},
		{"truncated picture", []string{"home", truncatedPic, t.TempDir()}, nil},
		{"output dir is file", []string{"home", picPath, notADir}, nil},
		{"invalid wait", []string{"home", picPath, t.TempDir()}, []string{"KOGEN_SCREEN_WAIT_MS=abc"}},
	} {
		t.Run("reject "+bad.name, func(t *testing.T) {
			code, stderr, logged := runScreen(bad.args, bad.env)
			if code == 0 {
				t.Fatalf("expected non-zero exit; stderr=%q", stderr)
			}
			if strings.TrimSpace(stderr) == "" {
				t.Errorf("expected error message on stderr")
			}
			if strings.Contains(logged, "xcodebuild") || strings.Contains(logged, "simctl") {
				t.Errorf("tools should not run on invalid input:\n%s", logged)
			}
		})
	}
}

func TestAllStackNamingAndReadinessHelpers(t *testing.T) {
	t.Run("derived names for dotted app", func(t *testing.T) {
		if got := goModuleName("supercoding.org"); got != "supercoding.org" {
			t.Errorf("goModuleName = %q", got)
		}
		if got := goModuleName("fulfillment"); got != "fulfillment" {
			t.Errorf("goModuleName = %q", got)
		}
		if got := goModuleName("My_App.Org"); got != "my-app.org" {
			t.Errorf("goModuleName = %q", got)
		}
		if got := cargoPackageName("supercoding.org"); got != "supercoding-org" {
			t.Errorf("cargoPackageName = %q", got)
		}
		if got := cargoPackageName("my_app"); got != "my_app" {
			t.Errorf("cargoPackageName = %q", got)
		}
		if got := elixirAppName("supercoding.org"); got != "supercoding_org" {
			t.Errorf("elixirAppName = %q", got)
		}
		if got := npmPackageName("Supercoding.Org"); got != "supercoding.org" {
			t.Errorf("npmPackageName = %q", got)
		}
		if got := pythonPackageName("supercoding.org"); got != "supercoding-org" {
			t.Errorf("pythonPackageName = %q", got)
		}
		if got := swiftIdentifier("supercoding.org"); got != "SupercodingOrg" {
			t.Errorf("swiftIdentifier = %q", got)
		}
		if got := swiftIdentifier("ProbeApp"); got != "ProbeApp" {
			t.Errorf("swiftIdentifier = %q", got)
		}
		if got := expoSlug("supercoding.org"); got != "supercoding-org" {
			t.Errorf("expoSlug = %q", got)
		}
		if got := expoSlug("my-app_1"); got != "my-app_1" {
			t.Errorf("expoSlug = %q", got)
		}
	})

	t.Run("expo normalizes dotted slug in app.json before subsequent commands", func(t *testing.T) {
		s, _ := fixture(t)
		addStubSpecTools(t, s)
		createCmd := `mkdir -p {{app}} && printf '{"name":"{{app}}"}\n' > {{app}}/package.json && printf '{"expo":{"name":"{{app}}","slug":"{{app}}"}}\n' > {{app}}/app.json`
		checkCmd := `(cd {{app}} && grep -q '"slug": "supercoding-org"' app.json)`
		prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{
				"commands": []string{createCmd, checkCmd},
			}}})
		})
		exit, appDir, err := Generate(s, "expo-react-native", "supercoding.org", "target", prefix)
		if exit != 0 || err != nil {
			t.Fatalf("Generate expo-react-native: exit=%d err=%v", exit, err)
		}
		raw, err := os.ReadFile(filepath.Join(appDir, "app.json"))
		if err != nil || !strings.Contains(string(raw), `"slug": "supercoding-org"`) {
			t.Fatalf("app.json = %q err=%v", string(raw), err)
		}
	})

	t.Run("go-service replaces example.com/project, adds test, cleans stray binary and commits", func(t *testing.T) {
		s, _ := fixture(t)
		passGoSpecCheck(t, filepath.Join(s.Cwd, "bin"))
		createCmd := `mkdir {{app}} && (cd {{app}} && go mod init example.com/project && printf 'package main\n\nimport (\n\t"log"\n\t"net/http"\n)\n\nfunc main() {\n\thttp.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })\n\tlog.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))\n}\n' > main.go && printf '#!/bin/sh\nexit 0\n' > project && chmod +x project)`
		prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{
				"commands": []string{createCmd, "(cd {{app}} && go build ./...)", "(cd {{app}} && go test ./...)"},
			}}})
		})
		exit, appDir, err := Generate(s, "go-service", "supercoding.org", "target", prefix)
		if exit != 0 || err != nil {
			t.Fatalf("Generate go-service: exit=%d err=%v", exit, err)
		}
		goMod, err := os.ReadFile(filepath.Join(appDir, "go.mod"))
		if err != nil || !strings.Contains(string(goMod), "module supercoding.org\n") || strings.Contains(string(goMod), "example.com/project") {
			t.Fatalf("go.mod = %q err=%v", string(goMod), err)
		}
		if _, err := os.Stat(filepath.Join(appDir, "project")); !os.IsNotExist(err) {
			t.Fatalf("stray project binary left in tree: %v", err)
		}
		if _, err := os.Stat(filepath.Join(appDir, "main_test.go")); err != nil {
			t.Fatalf("missing main_test.go: %v", err)
		}
		if _, err := os.Stat(filepath.Join(appDir, ".gitignore")); err != nil {
			t.Fatalf("missing .gitignore: %v", err)
		}
		countOut, err := exec.Command("git", "-C", appDir, "rev-list", "--count", "HEAD").CombinedOutput()
		if err != nil || strings.TrimSpace(string(countOut)) != "1" {
			t.Fatalf("commits = %q (%v)", string(countOut), err)
		}
		statusOut, err := exec.Command("git", "-C", appDir, "status", "--porcelain").CombinedOutput()
		if err != nil || strings.TrimSpace(string(statusOut)) != "" {
			t.Fatalf("dirty working tree: %q (%v)", string(statusOut), err)
		}
	})

	t.Run("failing non-phoenix check stops before git init", func(t *testing.T) {
		s, _ := fixture(t)
		bin := filepath.Join(s.Cwd, "bin")
		if err := os.WriteFile(filepath.Join(bin, "cargo"), []byte("#!/bin/sh\nif [ \"$1\" = test ]; then exit 1; fi\nmkdir -p \"$2\"\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
			json.NewEncoder(w).Encode(map[string]any{"starting_points": []any{map[string]any{
				"commands": []string{"cargo new {{app}} --bin"},
			}}})
		})
		exit, appDir, err := Generate(s, "rust-cli", "broken", "target", prefix)
		if exit != 1 || appDir != "" || err == nil {
			t.Fatalf("got exit=%d path=%q err=%v; want failure", exit, appDir, err)
		}
		if _, statErr := os.Stat(filepath.Join(s.Cwd, "target", "broken", ".git")); !os.IsNotExist(statErr) {
			t.Fatalf("failed check initialized git: %v", statErr)
		}
	})
}

func TestGeneratedIOSAppRefusesUnknownScreenID(t *testing.T) {
	cases := []struct {
		name   string
		app    string
		target string
	}{
		{name: "plain", app: "probe", target: "probe"},
		{name: "hyphenated", app: "my-app", target: "MyApp"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := fixture(t)
			addStubSpecTools(t, s)
			prefix := menu(t, func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(map[string]any{
					"starting_points": []any{
						map[string]any{
							"commands": []string{
								"mkdir -p {{app}}/Sources",
								"cd {{app}}",
								"printf 'import SwiftUI\\n@main\\nstruct {{app}}App: App { var body: some Scene { WindowGroup { Text(\"Hello, world!\") } } }\\n' > Sources/{{app}}App.swift",
							},
						},
					},
				})
			})
			exit, appDir, err := Generate(s, "swift-swiftui-ios", tc.app, "target", prefix)
			if exit != 0 || err != nil {
				t.Fatalf("Generate: got exit=%d err=%v; want 0 nil", exit, err)
			}
			appPath := filepath.Join(appDir, "Sources", tc.target+"App.swift")
			raw, err := os.ReadFile(appPath)
			if err != nil {
				t.Fatalf("ReadFile %s: %v", appPath, err)
			}
			got := string(raw)
			for _, want := range []string{
				"import Darwin",
				"import Foundation",
				"import SwiftUI",
				"@main",
				"struct " + tc.target + "App: App",
				`UserDefaults.standard.string(forKey: "screen")`,
				`case nil, "", "home":`,
				`Text("Hello, world!")`,
				"exit(1)",
			} {
				if !strings.Contains(got, want) {
					t.Errorf("%s missing %q; got:\n%s", appPath, want, got)
				}
			}
		})
	}

	t.Run("missing app entry returns nil", func(t *testing.T) {
		root := t.TempDir()
		if err := fixupGeneratedProject("swift-swiftui-ios", "probe", root); err != nil {
			t.Fatalf("fixupGeneratedProject: got %v; want nil", err)
		}
		if _, err := os.Stat(filepath.Join(root, "Sources", "probeApp.swift")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("stat Sources/probeApp.swift: got %v; want ErrNotExist", err)
		}
	})
}
