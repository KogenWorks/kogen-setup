package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const usageLine = "usage: kogen-setup [--model <model>] <checkout>\n"

var commandPath string

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

// run builds the real command once so every test runs it as a subprocess.
func run(m *testing.M) int {
	dir, err := os.MkdirTemp("", "kogen-setup-cmd-")
	if err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		return 1
	}
	defer os.RemoveAll(dir)
	commandPath = filepath.Join(dir, "kogen-setup")
	if out, err := exec.Command("go", "build", "-o", commandPath, ".").CombinedOutput(); err != nil {
		os.Stderr.WriteString("building the command: " + err.Error() + "\n" + string(out))
		return 1
	}
	return m.Run()
}

type output struct {
	exit   int
	stdout string
	stderr string
}

// runCommand runs the built command with separately captured streams. The home
// is a fresh empty directory, so no provider login is needed or reachable.
func runCommand(t *testing.T, ceiling string, args ...string) output {
	t.Helper()
	cmd := exec.Command(commandPath, args...)
	cmd.Env = append(os.Environ(), "HOME="+t.TempDir(), "GIT_CEILING_DIRECTORIES="+ceiling)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	exit := 0
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("running the command: %v", err)
		}
		exit = ee.ExitCode()
	}
	return output{exit: exit, stdout: stdout.String(), stderr: stderr.String()}
}

type report struct {
	Exit          *int `json:"exit"`
	Configuration *struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	} `json:"configuration"`
	Error *string `json:"error"`
	keys  map[string]json.RawMessage
}

// decodeOne requires stdout to be exactly one JSON object with the three
// documented fields and nothing else.
func decodeOne(t *testing.T, stdout string) report {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(stdout))
	var keys map[string]json.RawMessage
	if err := dec.Decode(&keys); err != nil || keys == nil {
		t.Fatalf("stdout is not a JSON object: %v\nstdout: %q", err, stdout)
	}
	if _, err := dec.Token(); err != io.EOF {
		t.Fatalf("stdout holds more than one JSON object or trailing text\nstdout: %q", stdout)
	}
	for _, name := range []string{"exit", "configuration", "error"} {
		if _, ok := keys[name]; !ok {
			t.Fatalf("JSON object lacks %q\nstdout: %q", name, stdout)
		}
	}
	if len(keys) != 3 {
		t.Fatalf("JSON object has unexpected fields\nstdout: %q", stdout)
	}
	var r report
	if err := json.Unmarshal([]byte(stdout), &r); err != nil {
		t.Fatalf("decoding stdout: %v\nstdout: %q", err, stdout)
	}
	if r.Exit == nil {
		t.Fatalf("JSON exit is not an integer\nstdout: %q", stdout)
	}
	r.keys = keys
	return r
}

func isNull(raw json.RawMessage) bool { return string(bytes.TrimSpace(raw)) == "null" }

func TestUsageWithoutExactlyOneCheckout(t *testing.T) {
	for name, args := range map[string][]string{
		"no argument":   nil,
		"two arguments": {t.TempDir(), t.TempDir()},
	} {
		t.Run(name, func(t *testing.T) {
			got := runCommand(t, t.TempDir(), args...)
			if got.exit != 2 {
				t.Errorf("exit = %d, want 2\nstderr: %q", got.exit, got.stderr)
			}
			if got.stderr != usageLine {
				t.Errorf("stderr = %q, want %q", got.stderr, usageLine)
			}
			want := `{"exit":2,"configuration":null,"error":"usage: kogen-setup [--model <model>] <checkout>"}` + "\n"
			if got.stdout != want {
				t.Errorf("stdout = %q, want %q", got.stdout, want)
			}
		})
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func runCommandWithEnv(t *testing.T, env []string, args ...string) output {
	t.Helper()
	cmd := exec.Command(commandPath, args...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	exit := 0
	if err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatalf("running the command: %v", err)
		}
		exit = ee.ExitCode()
	}
	return output{exit: exit, stdout: stdout.String(), stderr: stderr.String()}
}

func isolatedEnv(t *testing.T, home, ceiling, pathValue string, extra ...string) []string {
	t.Helper()
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(k, "KOGEN_") || strings.HasPrefix(k, "GIT_") || k == "HOME" || k == "PATH" {
			continue
		}
		env = append(env, kv)
	}
	env = append(env,
		"HOME="+home,
		"PATH="+pathValue,
		"GIT_CEILING_DIRECTORIES="+ceiling,
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
	)
	return append(env, extra...)
}

func minimalBinDir(t *testing.T) string {
	t.Helper()
	binDir := t.TempDir()
	for _, name := range []string{"git", "sh", "tar", "cp", "rm", "mkdir", "cat", "echo", "test", "env"} {
		target, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		quoted := "'" + strings.ReplaceAll(target, "'", `'\''`) + "'"
		script := "#!/bin/sh\nexec " + quoted + " \"$@\"\n"
		if err := os.WriteFile(filepath.Join(binDir, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return binDir
}

func installFakeKogen(t *testing.T, root string) {
	t.Helper()
	binDir := filepath.Join(root, "bin")
	cucumberBin := filepath.Join(root, "lib", "cucumber", "node_modules", "@cucumber", "cucumber", "bin")
	for _, d := range []string{binDir, cucumberBin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	nodePath := filepath.Join(binDir, "fake-node")
	nodeScript := "#!/bin/sh\n[ \"$1\" = --version ] && { echo v24.0.0; exit 0; }\n[ -n \"$KOGEN_CUCUMBER\" ] || exit 1\n[ -f \"$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js\" ] || exit 1\n[ -n \"$KOGEN_ACCEPTANCE_REPORT\" ] && echo '{}' > \"$KOGEN_ACCEPTANCE_REPORT\"\nexit 0\n"
	if err := os.WriteFile(nodePath, []byte(nodeScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "node-path"), []byte(nodePath+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cucumberBin, "cucumber.js"), []byte("process.exit(0);\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "kogen"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestEmptyGitRepositoryInitializes(t *testing.T) {
	parent := t.TempDir()
	home := t.TempDir()
	installFakeKogen(t, filepath.Join(home, ".local", "lib", "kogen"))
	repo := filepath.Join(parent, "repo")
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "config", "user.name", "Test")
	runGit(t, repo, "config", "user.email", "test@example.com")

	got := runCommandWithEnv(t, isolatedEnv(t, home, parent, minimalBinDir(t)), repo)
	if got.exit != 0 {
		t.Fatalf("exit = %d, want 0\nstdout: %q\nstderr: %q", got.exit, got.stdout, got.stderr)
	}
	r := decodeOne(t, got.stdout)
	if *r.Exit != 0 {
		t.Errorf("JSON exit = %d, want 0", *r.Exit)
	}
	if !isNull(r.keys["error"]) {
		t.Errorf("JSON error = %s, want null", r.keys["error"])
	}
	if r.Configuration == nil {
		t.Fatalf("JSON configuration is null\nstdout: %q", got.stdout)
	}
	if r.Configuration.Path != ".kogen/project.yaml" {
		t.Errorf("configuration path = %q, want .kogen/project.yaml", r.Configuration.Path)
	}
	written, err := os.ReadFile(filepath.Join(repo, ".kogen", "project.yaml"))
	if err != nil {
		t.Fatalf("Init wrote no configuration: %v", err)
	}
	if r.Configuration.Content != string(written) {
		t.Errorf("configuration content differs from the written file\nJSON: %q\nfile: %q", r.Configuration.Content, written)
	}
	if !strings.Contains(string(written), "KOGEN_CUCUMBER") || !strings.Contains(string(written), "steps_dir: 'features/steps'") || strings.Contains(string(written), "run: null") {
		t.Errorf("configuration lacks working acceptance runner:\n%s", written)
	}
	if _, err := os.Stat(filepath.Join(repo, "features", "steps", "README.md")); err != nil {
		t.Errorf("missing features/steps/README.md: %v", err)
	}
	if strings.TrimSpace(got.stderr) == "" {
		t.Error("stderr is empty, want Init's human-readable output")
	}
}

func TestEmptyGitRepositoryRefusesWithoutAcceptanceRunner(t *testing.T) {
	parent := t.TempDir()
	home := t.TempDir()
	repo := filepath.Join(parent, "repo")
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "config", "user.name", "Test")
	runGit(t, repo, "config", "user.email", "test@example.com")

	got := runCommandWithEnv(t, isolatedEnv(t, home, parent, minimalBinDir(t)), repo)
	if got.exit != 3 {
		t.Fatalf("exit = %d, want 3\nstdout: %q\nstderr: %q", got.exit, got.stdout, got.stderr)
	}
	r := decodeOne(t, got.stdout)
	if *r.Exit != 3 || !isNull(r.keys["configuration"]) || r.Error == nil || !strings.Contains(*r.Error, "acceptance_unavailable") {
		t.Fatalf("unexpected JSON: %s", got.stdout)
	}
	if _, err := os.Stat(filepath.Join(repo, ".kogen", "project.yaml")); !os.IsNotExist(err) {
		t.Fatalf("wrote .kogen/project.yaml on refusal: %v", err)
	}
}

func TestCommittedAstroRepoResolvesInstalledKogenAndRefusesWithoutIt(t *testing.T) {
	var modelCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		modelCalls.Add(1)
		w.Header().Set("Content-Type", "text/event-stream")
		args, _ := json.Marshal(map[string]any{"setup": []any{}, "fix": []any{}, "checks": []any{}, "protect": []any{}})
		call := map[string]any{"type": "function_call", "id": "fc_1", "call_id": "call_1", "name": "submit_configuration", "arguments": string(args), "status": "completed"}
		b1, _ := json.Marshal(map[string]any{"type": "response.output_item.done", "output_index": 0, "item": call})
		b2, _ := json.Marshal(map[string]any{"type": "response.completed", "response": map[string]any{"usage": map[string]any{
			"input_tokens": 10, "input_tokens_details": map[string]any{"cached_tokens": 0},
			"output_tokens": 5, "output_tokens_details": map[string]any{"reasoning_tokens": 0},
		}}})
		_, _ = io.WriteString(w, "data: "+string(b1)+"\n\ndata: "+string(b2)+"\n\n")
	}))
	t.Cleanup(srv.Close)

	makeAstro := func(t *testing.T) (string, string, string) {
		t.Helper()
		parent := t.TempDir()
		home := t.TempDir()
		credsDir := filepath.Join(home, ".kogen", "credentials")
		if err := os.MkdirAll(credsDir, 0o700); err != nil {
			t.Fatal(err)
		}
		creds := fmt.Sprintf(`{"client_id":"oaiapp_fixture","access_token":"tok","refresh_token":"ref","expires_at":%d}`, time.Now().Unix()+3600)
		if err := os.WriteFile(filepath.Join(credsDir, "chatgpt.json"), []byte(creds), 0o600); err != nil {
			t.Fatal(err)
		}
		repo := filepath.Join(parent, "astro")
		if err := os.Mkdir(repo, 0o755); err != nil {
			t.Fatal(err)
		}
		runGit(t, repo, "init", "-q")
		runGit(t, repo, "config", "user.name", "Test")
		runGit(t, repo, "config", "user.email", "test@example.com")
		runGit(t, repo, "config", "commit.gpgsign", "false")
		if err := os.WriteFile(filepath.Join(repo, "package.json"), []byte(`{"name":"site","scripts":{"build":"echo built"}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(repo, "spec"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, "spec", "check.sh"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		runGit(t, repo, "add", "-A")
		runGit(t, repo, "commit", "-qm", "Initial Astro scaffold")
		return parent, home, repo
	}

	t.Run("discovers qualified kogen install without env vars", func(t *testing.T) {
		parent, home, repo := makeAstro(t)
		installFakeKogen(t, filepath.Join(home, ".local", "share", "kogen", "qualified", "current", "lib", "kogen"))
		got := runCommandWithEnv(t, isolatedEnv(t, home, parent, minimalBinDir(t), "KOGEN_PROVIDER_URL="+srv.URL), repo)
		if got.exit != 0 {
			t.Fatalf("exit = %d, want 0\nstdout: %q\nstderr: %q", got.exit, got.stdout, got.stderr)
		}
		r := decodeOne(t, got.stdout)
		if r.Configuration == nil || !strings.Contains(r.Configuration.Content, "KOGEN_CUCUMBER") || strings.Contains(r.Configuration.Content, "run: null") {
			t.Fatalf("unexpected configuration:\n%s", got.stdout)
		}
	})

	t.Run("refuses without kogen install and without env vars", func(t *testing.T) {
		parent, home, repo := makeAstro(t)
		binDir := minimalBinDir(t)
		if err := os.WriteFile(filepath.Join(binDir, "node"), []byte("#!/bin/sh\n[ \"$1\" = --version ] && { echo v24.0.0; exit 0; }\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		excludePath := filepath.Join(repo, ".git", "info", "exclude")
		beforeExclude, beforeErr := os.ReadFile(excludePath)
		beforeCalls := modelCalls.Load()
		got := runCommandWithEnv(t, isolatedEnv(t, home, parent, binDir, "KOGEN_PROVIDER_URL="+srv.URL), repo)
		if got.exit != 3 {
			t.Fatalf("exit = %d, want 3\nstdout: %q\nstderr: %q", got.exit, got.stdout, got.stderr)
		}
		if modelCalls.Load() != beforeCalls {
			t.Fatalf("model calls = %d, want 0", modelCalls.Load()-beforeCalls)
		}
		r := decodeOne(t, got.stdout)
		if *r.Exit != 3 || !isNull(r.keys["configuration"]) || r.Error == nil || !strings.Contains(*r.Error, "KOGEN_CUCUMBER") {
			t.Fatalf("unexpected JSON: %s", got.stdout)
		}
		if _, err := os.Stat(filepath.Join(repo, ".kogen")); !os.IsNotExist(err) {
			t.Fatalf("created .kogen on refusal: %v", err)
		}
		afterExclude, afterErr := os.ReadFile(excludePath)
		if (beforeErr == nil) != (afterErr == nil) || string(beforeExclude) != string(afterExclude) {
			t.Fatalf("modified .git/info/exclude on refusal")
		}
	})

	t.Run("refuses stale KOGEN_NODE and Node below 22 without writing exclude or records", func(t *testing.T) {
		for _, tc := range []struct {
			name       string
			nodeVal    func(t *testing.T) string
			wantSubstr string
			forbidSub  string
		}{
			{
				name:       "stale node-path",
				nodeVal:    func(t *testing.T) string { return filepath.Join(t.TempDir(), "missing-node") },
				wantSubstr: "reinstall Kogen",
				forbidSub:  "PATH",
			},
			{
				name: "node 20",
				nodeVal: func(t *testing.T) string {
					p := filepath.Join(t.TempDir(), "node20")
					if err := os.WriteFile(p, []byte("#!/bin/sh\n[ \"$1\" = --version ] && { echo v20.18.0; exit 0; }\nexit 0\n"), 0o755); err != nil {
						t.Fatal(err)
					}
					return p
				},
				wantSubstr: "Node 22 or later, found v20.18.0",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				parent, home, repo := makeAstro(t)
				excludePath := filepath.Join(repo, ".git", "info", "exclude")
				beforeExclude, beforeErr := os.ReadFile(excludePath)
				beforeCalls := modelCalls.Load()
				got := runCommandWithEnv(t, isolatedEnv(t, home, parent, minimalBinDir(t),
					"KOGEN_PROVIDER_URL="+srv.URL,
					"KOGEN_NODE="+tc.nodeVal(t),
					"KOGEN_CUCUMBER="+t.TempDir()), repo)
				if got.exit != 3 {
					t.Fatalf("exit = %d, want 3\nstdout: %q\nstderr: %q", got.exit, got.stdout, got.stderr)
				}
				if modelCalls.Load() != beforeCalls {
					t.Fatalf("model calls = %d, want 0", modelCalls.Load()-beforeCalls)
				}
				r := decodeOne(t, got.stdout)
				if *r.Exit != 3 || !isNull(r.keys["configuration"]) || r.Error == nil || !strings.Contains(*r.Error, tc.wantSubstr) {
					t.Fatalf("unexpected JSON: %s", got.stdout)
				}
				if tc.forbidSub != "" && strings.Contains(*r.Error, tc.forbidSub) {
					t.Fatalf("error %q unexpectedly contains %q", *r.Error, tc.forbidSub)
				}
				if _, err := os.Stat(filepath.Join(repo, ".kogen")); !os.IsNotExist(err) {
					t.Fatalf("created .kogen on refusal: %v", err)
				}
				afterExclude, afterErr := os.ReadFile(excludePath)
				if (beforeErr == nil) != (afterErr == nil) || string(beforeExclude) != string(afterExclude) {
					t.Fatalf("modified .git/info/exclude on refusal")
				}
			})
		}
	})
}

func TestNotAGitRepositoryFails(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "plain")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	got := runCommand(t, parent, dir)
	if got.exit == 0 {
		t.Fatalf("exit = 0, want nonzero\nstdout: %q\nstderr: %q", got.stdout, got.stderr)
	}
	r := decodeOne(t, got.stdout)
	if *r.Exit == 0 {
		t.Error("JSON exit = 0, want nonzero")
	}
	if *r.Exit != got.exit {
		t.Errorf("JSON exit = %d, process exit = %d, want equal", *r.Exit, got.exit)
	}
	if !isNull(r.keys["configuration"]) {
		t.Errorf("JSON configuration = %s, want null", r.keys["configuration"])
	}
	if r.Error == nil || *r.Error == "" {
		t.Fatalf("JSON error is null or empty, want the error string\nstdout: %q", got.stdout)
	}
	if !strings.Contains(got.stderr, *r.Error) {
		t.Errorf("stderr lacks the diagnostic %q\nstderr: %q", *r.Error, got.stderr)
	}
}

func TestGenerateUsage(t *testing.T) {
	want := `{"exit":2,"path":null,"error":"usage: kogen-setup generate [--menu <prefix>] [--starting-point <n>] [--generator-help] <stack> [<app> <dir> [-- <generator-flag>...]]"}` + "\n"
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"no args", []string{"generate"}},
		{"missing target", []string{"generate", "elixir-phoenix-liveview", "app"}},
		{"extra positional without separator", []string{"generate", "elixir-phoenix-liveview", "app", "target", "extra"}},
		{"non-numeric starting point", []string{"generate", "--starting-point", "abc", "elixir-phoenix-liveview", "app", "target"}},
		{"generator help without stack", []string{"generate", "--generator-help"}},
		{"generator help with extra args", []string{"generate", "--generator-help", "elixir-phoenix-liveview", "app"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := runCommand(t, t.TempDir(), tc.args...)
			if got.exit != 2 || got.stdout != want {
				t.Errorf("args %q: exit %d stdout %q stderr %q; want exit 2 stdout %q", tc.args, got.exit, got.stdout, got.stderr, want)
			}
		})
	}
}

func TestGenerateHelpCLI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/generators/demo-stack.json":
			json.NewEncoder(w).Encode(map[string]any{
				"starting_points": []any{
					map[string]any{
						"command_details": []any{
							map[string]string{"run": "echo demo-help-output --help"},
						},
					},
				},
			})
		case "/generators/plain-stack.json":
			json.NewEncoder(w).Encode(map[string]any{
				"starting_points": []any{
					map[string]any{
						"command_details": []any{
							map[string]string{"run": "echo not-a-help-cmd"},
						},
					},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	menu := server.URL + "/generators/"

	for _, tc := range []struct {
		name       string
		stack      string
		wantStderr string
	}{
		{"prints listed help command output", "demo-stack", "demo-help-output --help"},
		{"reports when no help commands listed", "plain-stack", "no generator help commands listed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := runCommand(t, t.TempDir(), "generate", "--menu", menu, "--starting-point", "1", "--generator-help", tc.stack)
			wantStdout := `{"exit":0,"path":null,"error":null}` + "\n"
			if got.exit != 0 || got.stdout != wantStdout {
				t.Fatalf("got exit=%d stdout=%q stderr=%q; want exit=0 stdout=%q", got.exit, got.stdout, got.stderr, wantStdout)
			}
			if !strings.Contains(got.stderr, tc.wantStderr) {
				t.Errorf("stderr got %q, want substring %q", got.stderr, tc.wantStderr)
			}
		})
	}
}

func TestGenerateInvalidStartingPoint(t *testing.T) {
	target := filepath.Join(t.TempDir(), "target")
	got := runCommand(t, t.TempDir(), "generate", "--starting-point", "0", "demo", "my_app", target)
	if got.exit != 2 {
		t.Fatalf("exit = %d, want 2\nstdout: %q\nstderr: %q", got.exit, got.stdout, got.stderr)
	}
	var r struct {
		Exit  int     `json:"exit"`
		Path  *string `json:"path"`
		Error *string `json:"error"`
	}
	if err := json.Unmarshal([]byte(got.stdout), &r); err != nil {
		t.Fatalf("decode stdout: %v\nstdout: %q", err, got.stdout)
	}
	if r.Exit != 2 || r.Path != nil || r.Error == nil || *r.Error == "" {
		t.Errorf("got %+v, want exit 2, nil path, non-empty error", r)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Errorf("target created: %v", err)
	}
}

func TestInitModelFlagCLI(t *testing.T) {
	parent := t.TempDir()
	home := t.TempDir()
	installFakeKogen(t, filepath.Join(home, ".local", "lib", "kogen"))
	binDir := minimalBinDir(t)
	agyStub := "#!/bin/sh\n[ \"$1\" = --version ] && echo 1.6.4 && exit 0\ncase \"$*\" in *\"--model gemini-4-neon-high\"*) ;; *) exit 62;; esac\nIFS= read -r _ || true\nprintf '{\"event\":\"result\",\"result\":{\"status\":\"SUCCESS\",\"conversation_id\":\"c\",\"structured_output\":{\"setup\":[],\"fix\":[],\"checks\":[],\"protect\":[]}}}\\n'\n"
	if err := os.WriteFile(filepath.Join(binDir, "agy"), []byte(agyStub), 0o755); err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(parent, "repo")
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "config", "user.name", "Test")
	runGit(t, repo, "config", "user.email", "test@example.com")
	runGit(t, repo, "config", "commit.gpgsign", "false")
	if err := os.WriteFile(filepath.Join(repo, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-qm", "seed")

	t.Run("empty model flag fails exit 2 with one sentence", func(t *testing.T) {
		got := runCommandWithEnv(t, isolatedEnv(t, home, parent, binDir), "--model", "", repo)
		if got.exit != 2 {
			t.Fatalf("exit=%d want 2 stderr=%q", got.exit, got.stderr)
		}
		if lines := strings.Split(strings.TrimSpace(got.stderr), "\n"); len(lines) != 1 {
			t.Fatalf("stderr not one line: %q", got.stderr)
		}
		r := decodeOne(t, got.stdout)
		if *r.Exit != 2 || !isNull(r.keys["configuration"]) || r.Error == nil {
			t.Fatalf("unexpected JSON: %s", got.stdout)
		}
	})

	t.Run("unknown flag fails exit 2 with one sentence", func(t *testing.T) {
		got := runCommandWithEnv(t, isolatedEnv(t, home, parent, binDir), "--unknown", repo)
		if got.exit != 2 {
			t.Fatalf("exit=%d want 2 stderr=%q", got.exit, got.stderr)
		}
		if lines := strings.Split(strings.TrimSpace(got.stderr), "\n"); len(lines) != 1 {
			t.Fatalf("stderr not one line: %q", got.stderr)
		}
		r := decodeOne(t, got.stdout)
		if *r.Exit != 2 || !isNull(r.keys["configuration"]) || r.Error == nil {
			t.Fatalf("unexpected JSON: %s", got.stdout)
		}
	})

	t.Run("explicit model flag writes chosen model and refuses repeat", func(t *testing.T) {
		env := isolatedEnv(t, home, parent, binDir, "KOGEN_INIT_ROUTE=antigravity")
		got := runCommandWithEnv(t, env, "--model", "gemini-4-neon-high", repo)
		if got.exit != 0 {
			t.Fatalf("exit=%d want 0 stdout=%q stderr=%q", got.exit, got.stdout, got.stderr)
		}
		models, err := os.ReadFile(filepath.Join(repo, ".kogen", "models.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(models), "executor: antigravity\n    model: gemini-4-neon-high\n") {
			t.Fatalf("models.yaml:\n%s", models)
		}
		repeat := runCommandWithEnv(t, env, "--model", "gemini-4-neon-high", repo)
		if repeat.exit != 3 {
			t.Fatalf("repeat exit=%d want 3 stderr=%q", repeat.exit, repeat.stderr)
		}
		if lines := strings.Split(strings.TrimSpace(repeat.stderr), "\n"); len(lines) != 1 {
			t.Fatalf("repeat stderr not one line: %q", repeat.stderr)
		}
	})
}
