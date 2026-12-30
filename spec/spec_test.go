package spec

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/durable"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-setup/generate"
	"github.com/KogenAI/kogen-setup/setup"
	"github.com/KogenAI/kogen-verification/verify"
)

var (
	_            = generate.GenerateWith
	_            = generate.Help
	specBinary   string
	specBaseEnv  []string
	specSelfExec string
)

func TestMain(m *testing.M) {
	if addr := os.Getenv("KOGEN_SPEC_READY_ADDR"); addr != "" {
		maxReqs, _ := strconv.Atoi(os.Getenv("KOGEN_SPEC_READY_MAX_REQS"))
		runReadyHelper(addr, os.Getenv("KOGEN_SPEC_READY_BODY"), maxReqs)
		return
	}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(k, "GIT_") || strings.HasPrefix(k, "KOGEN_") || k == "EMAIL" {
			os.Unsetenv(k)
		}
	}
	root, err := os.MkdirTemp("", "kogen-setup-spec-main-")
	if err != nil {
		panic(err)
	}
	home := filepath.Join(root, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		panic(err)
	}
	specBinary = filepath.Join(root, "kogen-setup")
	build := exec.Command("go", "build", "-o", specBinary, "../cmd/kogen-setup")
	if out, err := build.CombinedOutput(); err != nil {
		panic(fmt.Sprintf("build kogen-setup: %v\n%s", err, out))
	}
	os.Setenv("HOME", home)
	os.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	os.Setenv("GIT_TERMINAL_PROMPT", "0")
	durable.SkipSyncInTests()

	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	specSelfExec = exe
	specBaseEnv = os.Environ()
	code := m.Run()
	os.RemoveAll(root)
	os.Exit(code)
}

func runReadyHelper(addr, body string, maxReqs int) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		os.Exit(2)
	}
	var hits atomic.Int64
	done := make(chan struct{})
	var once sync.Once
	stop := func() {
		once.Do(func() { close(done) })
	}
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, body)
			if fl, ok := w.(http.Flusher); ok {
				fl.Flush()
			}
			if maxReqs > 0 && int(hits.Add(1)) >= maxReqs {
				go func() {
					time.Sleep(20 * time.Millisecond)
					stop()
				}()
			}
		}),
	}
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		select {
		case <-sig:
		case <-done:
		case <-time.After(15 * time.Second):
		}
		_ = srv.Close()
		os.Exit(0)
	}()
	_ = srv.Serve(ln)
}

type step struct {
	keyword string
	line    int
	text    string
}

type scenario struct {
	file  string
	name  string
	line  int
	steps []step
}

func parseFeature(t *testing.T, file, text string) []scenario {
	t.Helper()
	var scenarios []scenario
	var current *scenario
	sawFeature := false
	for idx, raw := range strings.Split(text, "\n") {
		lineNo := idx + 1
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "@") {
			continue
		}
		if strings.HasPrefix(trimmed, "Feature:") {
			sawFeature = true
			continue
		}
		if name, ok := strings.CutPrefix(trimmed, "Scenario:"); ok {
			if current != nil {
				scenarios = append(scenarios, *current)
			}
			current = &scenario{file: file, name: strings.TrimSpace(name), line: lineNo}
			continue
		}
		if current != nil {
			matched := false
			for _, kw := range []string{"Given ", "When ", "Then ", "And ", "But "} {
				if rest, ok := strings.CutPrefix(trimmed, kw); ok {
					current.steps = append(current.steps, step{
						keyword: strings.TrimSpace(kw),
						line:    lineNo,
						text:    strings.TrimSpace(rest),
					})
					matched = true
					break
				}
			}
			if !matched {
				t.Fatalf("%s:%d: unexpected line in scenario: %s", file, lineNo, raw)
			}
		} else if !sawFeature {
			t.Fatalf("%s:%d: unexpected line before Feature: %s", file, lineNo, raw)
		}
	}
	if current != nil {
		scenarios = append(scenarios, *current)
	}
	if !sawFeature {
		t.Fatalf("%s: missing Feature header", file)
	}
	if len(scenarios) == 0 {
		t.Fatalf("%s: no scenarios found", file)
	}
	for _, sc := range scenarios {
		hasThen := slices.ContainsFunc(sc.steps, func(s step) bool { return s.keyword == "Then" })
		if !hasThen {
			t.Fatalf("%s:%d: scenario %q has no Then step", sc.file, sc.line, sc.name)
		}
	}
	return scenarios
}

type replyFunc func(w http.ResponseWriter, r *http.Request)

type world struct {
	t            *testing.T
	base         string
	home         string
	bin          string
	repo         string
	hooks        string
	env          []string
	tools        verify.Tools
	provSrv      *httptest.Server
	mu           sync.Mutex
	script       []replyFunc
	provBodies   []map[string]any
	savedHead    string
	initExit     int
	initStdout   string
	initStderr   string
	initErr      error
	cliExit      int
	cliStdout    string
	cliStderr    string
	menuSrv      *httptest.Server
	menuHits     int
	genLog       string
	mixLog       string
	genTarget    string
	genAppPath   string
	readyPort    int
	bystanderSrv *httptest.Server
	bystanderURL string
}

func newWorld(t *testing.T) *world {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	w := &world{
		t:     t,
		base:  base,
		home:  filepath.Join(base, "home"),
		bin:   filepath.Join(base, "bin"),
		repo:  filepath.Join(base, "repo"),
		hooks: filepath.Join(base, "hooks"),
	}
	for _, d := range []string{w.home, w.bin, w.repo, w.hooks, filepath.Join(base, "cucumber")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	w.writeProgram("node", `[ "$1" = --version ] && { echo v24.0.0; exit 0; }
[ -n "$KOGEN_ACCEPTANCE_REPORT" ] && echo '{}' > "$KOGEN_ACCEPTANCE_REPORT"
exit 0`)
	w.writeProgram("npm", `case "$*" in
  "ci --no-audit --no-fund") exit 0;;
  "run test") [ ! -e notes.txt ] && exit 0; exit 1;;
  "run lint") exit 2;;
esac
exit 3`)
	w.provSrv = httptest.NewServer(http.HandlerFunc(w.serveProvider))
	t.Cleanup(w.provSrv.Close)
	w.env = envWith(specBaseEnv,
		"HOME="+w.home,
		"PATH="+w.bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"KOGEN_PROVIDER_URL="+w.provSrv.URL,
	)
	w.tools = verify.Tools{
		Node:     filepath.Join(w.bin, "node"),
		Cucumber: filepath.Join(base, "cucumber"),
	}
	return w
}

func (w *world) resetRepo(signedIn bool) {
	w.t.Helper()
	if err := os.RemoveAll(w.repo); err != nil {
		w.t.Fatal(err)
	}
	if err := os.RemoveAll(w.hooks); err != nil {
		w.t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(w.home, ".kogen")); err != nil {
		w.t.Fatal(err)
	}
	for _, d := range []string{w.repo, w.hooks} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			w.t.Fatal(err)
		}
	}
	w.mu.Lock()
	w.script = nil
	w.provBodies = nil
	w.mu.Unlock()
	w.savedHead = ""
	w.env = envWithout(w.env, "KOGEN_INIT_ROUTE")
	w.tools.Quint = ""
	if signedIn {
		w.writeCredentials("chatgpt")
	}
}

func (w *world) writeCredentials(providers ...string) {
	w.t.Helper()
	dir := filepath.Join(w.home, ".kogen", "credentials")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		w.t.Fatal(err)
	}
	exp := time.Now().Unix() + 3600
	for _, p := range providers {
		switch p {
		case "chatgpt":
			data := fmt.Sprintf(`{"client_id":"oaiapp_spec","access_token":"tok","refresh_token":"ref","expires_at":%d}`, exp)
			if err := os.WriteFile(filepath.Join(dir, "chatgpt.json"), []byte(data), 0o600); err != nil {
				w.t.Fatal(err)
			}
		case "anthropic":
			data := `{"provider":"anthropic","api_key":"fixture"}`
			if err := os.WriteFile(filepath.Join(dir, "anthropic.json"), []byte(data), 0o600); err != nil {
				w.t.Fatal(err)
			}
		case "supergrok":
			data := fmt.Sprintf(`{"access_token":"tok","expires_at":%d}`, exp)
			if err := os.WriteFile(filepath.Join(dir, "supergrok.json"), []byte(data), 0o600); err != nil {
				w.t.Fatal(err)
			}
		case "openai-compatible":
			data := `{"provider":"openai-compatible","api_key":"fixture"}`
			if err := os.WriteFile(filepath.Join(dir, "openai-compatible.json"), []byte(data), 0o600); err != nil {
				w.t.Fatal(err)
			}
		default:
			w.t.Fatalf("unknown provider fixture %q", p)
		}
	}
}

func (w *world) writeProgram(name, body string) {
	w.t.Helper()
	if err := os.WriteFile(filepath.Join(w.bin, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) writeFile(rel, content string) {
	w.t.Helper()
	p := filepath.Join(w.repo, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		w.t.Fatal(err)
	}
}

func (w *world) git(args ...string) string {
	w.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = w.repo
	cmd.Env = w.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		w.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

func (w *world) initGitRepo(withIdentity bool) {
	w.t.Helper()
	w.git("init", "-q")
	w.git("config", "core.hooksPath", w.hooks)
	w.git("config", "commit.gpgsign", "false")
	if withIdentity {
		w.git("config", "user.name", "Spec")
		w.git("config", "user.email", "spec@example.invalid")
	}
}

func (w *world) commitAll(msg string) {
	w.t.Helper()
	w.git("add", "-A")
	w.git("commit", "-qm", msg)
	w.savedHead = w.head()
}

func (w *world) head() string {
	cmd := exec.Command("git", "rev-parse", "-q", "--verify", "HEAD")
	cmd.Dir = w.repo
	cmd.Env = w.env
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}

func (w *world) commitCount() int {
	out := strings.TrimSpace(w.git("rev-list", "--count", "HEAD"))
	n, err := strconv.Atoi(out)
	if err != nil {
		w.t.Fatal(err)
	}
	return n
}

func (w *world) serveProvider(rw http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var doc map[string]any
	_ = json.Unmarshal(body, &doc)
	w.mu.Lock()
	w.provBodies = append(w.provBodies, doc)
	n := len(w.provBodies)
	var rep replyFunc
	if n <= len(w.script) {
		rep = w.script[n-1]
	}
	w.mu.Unlock()
	if rep == nil {
		rw.WriteHeader(400)
		_, _ = io.WriteString(rw, `{"error":{"message":"no scripted reply","code":"invalid_request_error"}}`)
		return
	}
	rw.Header().Set("Content-Type", "text/event-stream")
	rep(rw, r)
}

func (w *world) providerRequestCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.provBodies)
}

func (w *world) setReplies(reps ...replyFunc) {
	w.mu.Lock()
	w.script = reps
	w.provBodies = nil
	w.mu.Unlock()
}

func sseFrame(v any) string {
	b, _ := json.Marshal(v)
	return "data: " + string(b) + "\n\n"
}

func submitReply(args map[string]any) replyFunc {
	b, _ := json.Marshal(args)
	call := map[string]any{
		"type":      "function_call",
		"id":        "fc_1",
		"call_id":   "call_1",
		"name":      "submit_configuration",
		"arguments": string(b),
		"status":    "completed",
	}
	usage := map[string]any{"usage": map[string]any{
		"input_tokens":          100,
		"input_tokens_details":  map[string]any{"cached_tokens": 0},
		"output_tokens":         20,
		"output_tokens_details": map[string]any{"reasoning_tokens": 0},
	}}
	return func(rw http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(rw, sseFrame(map[string]any{"type": "response.output_item.done", "output_index": 0, "item": call}))
		_, _ = io.WriteString(rw, sseFrame(map[string]any{"type": "response.completed", "response": usage}))
	}
}

func emptySubmitReply() replyFunc {
	return submitReply(map[string]any{"setup": []any{}, "fix": []any{}, "checks": []any{}, "protect": []any{}})
}

func textReply(s string) replyFunc {
	msg := map[string]any{
		"type":    "message",
		"id":      "msg_1",
		"role":    "assistant",
		"content": []any{map[string]any{"type": "output_text", "text": s, "annotations": []any{}}},
	}
	usage := map[string]any{"usage": map[string]any{
		"input_tokens":          100,
		"input_tokens_details":  map[string]any{"cached_tokens": 0},
		"output_tokens":         10,
		"output_tokens_details": map[string]any{"reasoning_tokens": 0},
	}}
	return func(rw http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(rw, sseFrame(map[string]any{"type": "response.output_item.done", "output_index": 0, "item": msg}))
		_, _ = io.WriteString(rw, sseFrame(map[string]any{"type": "response.completed", "response": usage}))
	}
}

func (w *world) runInit() {
	s := sys.NewWith(w.env, w.repo)
	var out, errs strings.Builder
	s.Stdout, s.Stderr = &out, &errs
	exit, err := setup.Init(s.Context(), s, setup.InitInput{
		Client:       provider.NewClient("dev+spec"),
		Tools:        w.tools,
		KogenVersion: "dev+spec",
	})
	w.initExit = exit
	w.initStdout = out.String()
	w.initStderr = errs.String()
	w.initErr = err
}

func (w *world) runCLI(cwd string, extraEnv []string, args ...string) {
	cmd := exec.Command(specBinary, args...)
	cmd.Dir = cwd
	env := envWith(w.env,
		"KOGEN_NODE="+w.tools.Node,
		"KOGEN_CUCUMBER="+w.tools.Cucumber,
		"KOGEN_QUINT="+w.tools.Quint,
	)
	env = envWith(env, extraEnv...)
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	w.cliExit = 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			w.cliExit = exitErr.ExitCode()
		} else {
			w.t.Fatalf("run cli %v: %v", args, err)
		}
	}
	w.cliStdout = stdout.String()
	w.cliStderr = stderr.String()
}

func (w *world) setMenuServer(handler func(rw http.ResponseWriter, r *http.Request)) {
	if w.menuSrv != nil {
		w.menuSrv.Close()
	}
	w.menuHits = 0
	w.menuSrv = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		w.mu.Lock()
		w.menuHits++
		w.mu.Unlock()
		handler(rw, r)
	}))
	w.t.Cleanup(w.menuSrv.Close)
}

func (w *world) menuRequestCount() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.menuHits
}

func freeLoopbackPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func envWith(env []string, set ...string) []string {
	out := slices.Clone(env)
	for _, kv := range set {
		k, _, _ := strings.Cut(kv, "=")
		out = slices.DeleteFunc(out, func(e string) bool { return strings.HasPrefix(e, k+"=") })
		out = append(out, kv)
	}
	return out
}

func envWithout(env []string, key string) []string {
	out := slices.Clone(env)
	return slices.DeleteFunc(out, func(e string) bool { return strings.HasPrefix(e, key+"=") })
}

func unescape(s string) string {
	return strings.ReplaceAll(s, `\n`, "\n")
}

func (w *world) loadProjectConfig(ctx string) *project.Config {
	cfg, err := project.LoadConfig(w.repo)
	if err != nil {
		w.t.Fatalf("%s: load config: %v", ctx, err)
	}
	return cfg
}

func (w *world) execute(st step, ctx string) {
	t := w.t
	text := st.text

	switch text {
	case "an empty Git repository with identity":
		w.resetRepo(true)
		w.initGitRepo(true)
		return
	case "an empty Git repository without identity":
		w.resetRepo(true)
		w.initGitRepo(false)
		return
	case "a plain non-Git directory":
		w.resetRepo(true)
		return
	case "a committed Git repository without Kogen config":
		w.resetRepo(true)
		w.initGitRepo(true)
		w.writeFile("README.md", "# app\n")
		w.commitAll("base")
		return
	case "a committed Git repository without Kogen config and without provider login":
		w.resetRepo(false)
		w.initGitRepo(true)
		w.writeFile("README.md", "# app\n")
		w.commitAll("base")
		return
	case "an already initialized Git repository":
		w.resetRepo(true)
		w.initGitRepo(true)
		w.writeFile(".kogen/project.yaml", project.Template())
		w.writeFile(".kogen/models.yaml", project.ModelsTemplate())
		w.writeFile(".gitignore", ".kogen/local/\n")
		w.commitAll("init")
		return
	case "a committed Git repository with a failing pre-commit hook":
		w.resetRepo(true)
		w.initGitRepo(true)
		w.writeFile("README.md", "# app\n")
		w.commitAll("base")
		if err := os.WriteFile(filepath.Join(w.hooks, "pre-commit"), []byte("#!/bin/sh\necho hook blocked >&2\nexit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return
	case "the pre-commit hook is removed":
		if err := os.Remove(filepath.Join(w.hooks, "pre-commit")); err != nil {
			t.Fatal(err)
		}
		return
	case "the repository has hand-written uncommitted Kogen setup files":
		w.writeFile(".kogen/project.yaml", project.Template())
		w.writeFile(".kogen/models.yaml", project.ModelsTemplate())
		w.writeFile(".gitignore", ".kogen/local/\n")
		w.writeFile("features/steps/README.md", "hand written\n")
		return
	case "a committed Node repository with passing test and failing lint scripts":
		w.resetRepo(true)
		w.initGitRepo(true)
		w.writeFile("README.md", "# node app\n")
		w.writeFile("package.json", `{"name":"app","scripts":{"test":"echo ok","lint":"echo bad"}}`)
		w.writeFile("package-lock.json", "{}\n")
		w.commitAll("base")
		return
	case "a committed repository with maintained spec assets and replay target":
		w.resetRepo(true)
		w.initGitRepo(true)
		w.writeFile("README.md", "# spec app\n")
		w.writeFile("Makefile", "spec-replay:\n\tsh spec/replay.sh\n")
		w.writeFile("spec/README.md", "# spec\n")
		w.writeFile("spec/behavior.feature", "Feature: Demo\n  Scenario: Basic\n    Then ok\n")
		w.writeFile("spec/steps/demo.js", "module.exports = {}\n")
		w.writeFile("spec/model.qnt", "module demo { var n: int }\n")
		w.writeFile("spec/replay.sh", "#!/bin/sh\nexit 0\n")
		w.commitAll("spec")
		quintStub := filepath.Join(w.bin, "quint-cli.js")
		if err := os.WriteFile(quintStub, []byte("process.exit(0);\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		w.tools.Quint = quintStub
		return
	case "a committed repository with a tracked source file":
		w.resetRepo(true)
		w.initGitRepo(true)
		w.writeFile("README.md", "# app\n")
		w.writeFile("src.txt", "clean\n")
		w.commitAll("base")
		return
	case "the provider replies with an empty valid configuration":
		w.setReplies(emptySubmitReply())
		return
	case "the provider rejects once with unsafe proposals then submits an empty valid configuration":
		w.setReplies(
			submitReply(map[string]any{
				"setup": []any{},
				"fix":   []any{},
				"checks": []any{
					map[string]any{"name": "cred", "run": "API_TOKEN=supersecret123 true"},
					map[string]any{"name": "inst", "run": "npm ci"},
					map[string]any{"name": "watch", "run": "npm run dev"},
					map[string]any{"name": "mut", "run": "git reset --hard"},
					map[string]any{"name": "mask", "run": "echo check || true"},
					map[string]any{"name": "envvar", "run": "test -n \"$MISSING_SPEC_VAR\""},
				},
				"protect": []any{"package-lock.json"},
			}),
			emptySubmitReply(),
		)
		return
	case "the provider replies twice without calling submit_configuration":
		w.setReplies(textReply("no tool call"), textReply("still no tool call"))
		return
	case "the provider proposes a mutating check, a zero-test check, and a good check":
		w.setReplies(submitReply(map[string]any{
			"setup": []any{},
			"fix":   []any{},
			"checks": []any{
				map[string]any{"name": "mutator", "run": "echo mutated >> src.txt"},
				map[string]any{"name": "empty", "run": "echo '0 tests, 0 failures'"},
				map[string]any{"name": "good", "run": "test -f src.txt"},
			},
			"protect": []any{},
		}))
		return
	case "the provider proposes a passing check and a fixer that breaks it":
		w.setReplies(submitReply(map[string]any{
			"setup": []any{},
			"fix":   []any{"echo broken > src.txt"},
			"checks": []any{
				map[string]any{"name": "verify", "run": "grep -q '^clean$' src.txt"},
			},
			"protect": []any{},
		}))
		return
	case "KOGEN_INIT_ROUTE is unset":
		w.env = envWithout(w.env, "KOGEN_INIT_ROUTE")
		return
	case "acceptance tools are unavailable":
		w.tools = verify.Tools{}
		gitBin, err := exec.LookPath("git")
		if err != nil {
			t.Fatal(err)
		}
		cleanBin := filepath.Join(w.base, "no-tools-bin")
		if err := os.MkdirAll(cleanBin, 0o755); err != nil {
			t.Fatal(err)
		}
		wrapper := "#!/bin/sh\nexec " + shellQuote(gitBin) + " \"$@\"\n"
		if err := os.WriteFile(filepath.Join(cleanBin, "git"), []byte(wrapper), 0o755); err != nil {
			t.Fatal(err)
		}
		w.env = envWith(envWithout(envWithout(envWithout(w.env, "KOGEN_NODE"), "KOGEN_CUCUMBER"), "KOGEN_QUINT"), "PATH="+cleanBin)
		return
	case "setup Init runs":
		w.runInit()
		return
	case "the standalone kogen-setup CLI runs on the repository":
		w.runCLI(w.base, nil, w.repo)
		return
	case "the standalone kogen-setup CLI runs with no arguments":
		w.runCLI(w.base, nil)
		return
	case "the repository has no commits":
		if w.head() != "" {
			t.Fatalf("%s: expected no commits, got HEAD %s", ctx, w.head())
		}
		return
	case "the repository HEAD is unchanged":
		if w.head() != w.savedHead {
			t.Fatalf("%s: HEAD changed from %q to %q", ctx, w.savedHead, w.head())
		}
		return
	case "the second provider request reports validation problems for credentials redacted, lockfile protect, dependency install, watch server, git mutation, failure masking, and unset variable":
		w.mu.Lock()
		var body map[string]any
		if len(w.provBodies) >= 2 {
			body = w.provBodies[1]
		}
		w.mu.Unlock()
		if body == nil {
			t.Fatalf("%s: missing second provider request", ctx)
		}
		feedback := ""
		if items, ok := body["input"].([]any); ok {
			for _, item := range items {
				if m, ok := item.(map[string]any); ok && m["type"] == "function_call_output" {
					if out, ok := m["output"].(string); ok {
						feedback += out + "\n"
					}
				}
			}
		}
		if feedback == "" {
			t.Fatalf("%s: missing function_call_output in second request", ctx)
		}
		if strings.Contains(feedback, "supersecret123") {
			t.Fatalf("%s: credential literal was not redacted in feedback: %s", ctx, feedback)
		}
		for _, want := range []string{
			"credential literal",
			"***",
			"package-lock.json",
			"installs dependencies",
			"watch or server mode",
			"changes the repository state",
			"ignores its own failure",
			"MISSING_SPEC_VAR",
		} {
			if !strings.Contains(feedback, want) {
				t.Fatalf("%s: feedback missing %q: %s", ctx, want, feedback)
			}
		}
		return
	case "a menu server serving broken recipes":
		w.setMenuServer(func(rw http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/missing-cmds.json":
				_, _ = io.WriteString(rw, `{"starting_points":[{"commands":{}}]}`)
			case "/bad-placeholder.json":
				_, _ = io.WriteString(rw, `{"starting_points":[{"commands":{"create":"mkdir {{app}} {{other}}","build":"true","test":"true","run":"true"}}]}`)
			case "/bad-ready.json":
				_, _ = io.WriteString(rw, `{"starting_points":[{"commands":{"create":"mkdir {{app}}","build":"true","test":"true","run":"true"},"run_ready":{"url":"http://localhost:8080/","body":"ok"}}]}`)
			default:
				rw.WriteHeader(404)
			}
		})
		return
	case "a menu server for run_ready checks":
		w.setMenuServer(func(rw http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/ready-ok.json":
				cmd := fmt.Sprintf("KOGEN_SPEC_READY_ADDR=127.0.0.1:%d KOGEN_SPEC_READY_BODY=ok %s", w.readyPort, shellQuote(specSelfExec))
				doc := map[string]any{
					"starting_points": []any{
						map[string]any{
							"commands": map[string]string{
								"create": "mkdir {{app}}",
								"build":  "true",
								"test":   "true",
								"run":    cmd,
							},
							"run_ready": map[string]string{
								"url":  fmt.Sprintf("http://127.0.0.1:%d/", w.readyPort),
								"body": "ok",
							},
						},
					},
				}
				_ = json.NewEncoder(rw).Encode(doc)
			case "/ready-early.json":
				doc := map[string]any{
					"starting_points": []any{
						map[string]any{
							"commands": map[string]string{
								"create": "mkdir {{app}}",
								"build":  "true",
								"test":   "true",
								"run":    "true",
							},
							"run_ready": map[string]string{
								"url":  fmt.Sprintf("http://127.0.0.1:%d/", w.readyPort),
								"body": "ok",
							},
						},
					},
				}
				_ = json.NewEncoder(rw).Encode(doc)
			case "/ready-wrong-body.json":
				cmd := fmt.Sprintf("KOGEN_SPEC_READY_ADDR=127.0.0.1:%d KOGEN_SPEC_READY_BODY=wrong KOGEN_SPEC_READY_MAX_REQS=2 %s", w.readyPort, shellQuote(specSelfExec))
				doc := map[string]any{
					"starting_points": []any{
						map[string]any{
							"commands": map[string]string{
								"create": "mkdir {{app}}",
								"build":  "true",
								"test":   "true",
								"run":    cmd,
							},
							"run_ready": map[string]string{
								"url":  fmt.Sprintf("http://127.0.0.1:%d/", w.readyPort),
								"body": "ok",
							},
						},
					},
				}
				_ = json.NewEncoder(rw).Encode(doc)
			default:
				rw.WriteHeader(404)
			}
		})
		return
	case "the ready service port is closed after generation":
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", w.readyPort), 200*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			t.Fatalf("%s: ready service still listening on port %d", ctx, w.readyPort)
		}
		return
	case "the bystander server is still serving":
		resp, err := http.Get(w.bystanderURL)
		if err != nil {
			t.Fatalf("%s: bystander unreachable: %v", ctx, err)
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != 200 || string(body) != "bystander" {
			t.Fatalf("%s: bystander returned %d %q", ctx, resp.StatusCode, string(body))
		}
		return
	case "the target directory was not created":
		if _, err := os.Stat(w.genTarget); !os.IsNotExist(err) {
			t.Fatalf("%s: target directory %s exists", ctx, w.genTarget)
		}
		return
	case "a menu server with a Phoenix list-form recipe":
		w.mixLog = filepath.Join(w.base, "mix.log")
		_ = os.Remove(w.mixLog)
		w.env = envWith(w.env, "LOG_MIX="+w.mixLog)
		w.writeProgram("mix", `case "$1" in
  phx.new)
    app="$2"
    mkdir -p "$app/config"
    cat > "$app/mix.exs" <<'EOF'
defmodule App.MixProject do
  def project, do: [app: :app]
end
EOF
    printf 'config :app, App.Repo,\n  hostname: "localhost",\n  database: "app_dev"\n' > "$app/config/dev.exs"
    printf 'config :app, App.Repo,\n  hostname: "localhost",\n  database: "app_test"\n' > "$app/config/test.exs"
    ;;
  deps.get|format|compile|test)
    printf '%s\n' "$1" >> "${LOG_MIX:-/dev/null}"
    exit 0
    ;;
  *)
    exit 0
    ;;
esac`)
		w.setMenuServer(func(rw http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/elixir-phoenix-liveview.json" {
				rw.WriteHeader(404)
				return
			}
			_, _ = io.WriteString(rw, `{"starting_points":[{"commands":["mix phx.new {{app}} --database postgres --install","cd {{app}}","mix deps.get"]}]}`)
		})
		return
	case "a menu server with an unnamed go-service recipe with run_ready":
		goBin, err := exec.LookPath("go")
		if err != nil {
			t.Fatal(err)
		}
		w.writeProgram("go", `case "$*" in *"-tags spec"*) exit 0;; esac
exec `+shellQuote(goBin)+` "$@"`)
		w.readyPort = freeLoopbackPort(t)
		addr := fmt.Sprintf("127.0.0.1:%d", w.readyPort)
		w.setMenuServer(func(rw http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/go-service.json" {
				rw.WriteHeader(404)
				return
			}
			create := `mkdir {{app}} && (cd {{app}} && go mod init example.com/project && printf 'package main\n\nimport (\n\t"log"\n\t"net/http"\n)\n\nfunc main() {\n\thttp.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })\n\tlog.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))\n}\n' > main.go && printf '#!/bin/sh\nexit 0\n' > project && chmod +x project)`
			runCmd := fmt.Sprintf("(cd {{app}} && KOGEN_SPEC_READY_ADDR=%s KOGEN_SPEC_READY_BODY=ok %s -test.run=^$)", addr, shellQuote(specSelfExec))
			doc := map[string]any{
				"starting_points": []any{
					map[string]any{
						"commands":  []string{create, "(cd {{app}} && go build ./...)", "(cd {{app}} && go test ./...)", runCmd},
						"run_ready": map[string]string{"url": "http://" + addr + "/", "body": "ok"},
					},
				},
			}
			_ = json.NewEncoder(rw).Encode(doc)
		})
		return
	case `the generated go-service app has module "supercoding.org", gitignore, passing checks, no stray binary, closed port, and 1 Git commit`:
		goMod, err := os.ReadFile(filepath.Join(w.genAppPath, "go.mod"))
		if err != nil || !strings.Contains(string(goMod), "module supercoding.org\n") {
			t.Fatalf("%s: go.mod = %q (%v)", ctx, string(goMod), err)
		}
		for _, rel := range []string{".gitignore", "main_test.go", "spec/check.sh"} {
			if _, err := os.Stat(filepath.Join(w.genAppPath, filepath.FromSlash(rel))); err != nil {
				t.Fatalf("%s: missing %s: %v", ctx, rel, err)
			}
		}
		if _, err := os.Stat(filepath.Join(w.genAppPath, "project")); !os.IsNotExist(err) {
			t.Fatalf("%s: stray binary present", ctx)
		}
		if conn, dialErr := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", w.readyPort), 200*time.Millisecond); dialErr == nil {
			conn.Close()
			t.Fatalf("%s: server port still open", ctx)
		}
		cmd := exec.Command("git", "rev-list", "--count", "HEAD")
		cmd.Dir = w.genAppPath
		cmd.Env = w.env
		out, err := cmd.CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != "1" {
			t.Fatalf("%s: expected 1 commit, got %q (%v)", ctx, string(out), err)
		}
		return
	case "the generated Phoenix app has Makefile, PGHOST and PGPORT rewrites, ran format, compile, and test, and has 1 Git commit":
		if _, err := os.Stat(filepath.Join(w.genAppPath, "Makefile")); err != nil {
			t.Fatalf("%s: missing Makefile: %v", ctx, err)
		}
		for _, envName := range []string{"dev", "test"} {
			data, err := os.ReadFile(filepath.Join(w.genAppPath, "config", envName+".exs"))
			if err != nil {
				t.Fatalf("%s: read config/%s.exs: %v", ctx, envName, err)
			}
			s := string(data)
			if !strings.Contains(s, `System.get_env("PGHOST", "localhost")`) || !strings.Contains(s, `System.get_env("PGPORT", "5432")`) {
				t.Fatalf("%s: config/%s.exs missing PGHOST/PGPORT rewrite:\n%s", ctx, envName, s)
			}
		}
		mixBytes, err := os.ReadFile(w.mixLog)
		if err != nil {
			t.Fatalf("%s: read mix log: %v", ctx, err)
		}
		mixCmds := strings.Fields(string(mixBytes))
		for _, want := range []string{"format", "compile", "test"} {
			if !slices.Contains(mixCmds, want) {
				t.Fatalf("%s: make check did not run mix %s (ran: %q)", ctx, want, mixCmds)
			}
		}
		cmd := exec.Command("git", "rev-list", "--count", "HEAD")
		cmd.Dir = w.genAppPath
		cmd.Env = w.env
		out, err := cmd.CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != "1" {
			t.Fatalf("%s: expected 1 commit, got %q (%v)", ctx, string(out), err)
		}
		return
	}

	if rest, ok := strings.CutPrefix(text, `the repository has uncommitted file "`); ok {
		rel, tail, ok := strings.Cut(rest, `" with content "`)
		if !ok {
			t.Fatalf("%s: bad step", ctx)
		}
		content := unescape(strings.TrimSuffix(tail, `"`))
		w.writeFile(rel, content)
		return
	}
	if rest, ok := strings.CutPrefix(text, `the repository has a symlink at "`); ok {
		rel := strings.TrimSuffix(rest, `" pointing outside`)
		outside := filepath.Join(w.base, "outside-target")
		if err := os.WriteFile(outside, []byte("outside\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(w.repo, rel)); err != nil {
			t.Fatal(err)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `I append "`); ok {
		addition, tail, ok := strings.Cut(rest, `" to "`)
		if !ok {
			t.Fatalf("%s: bad append step", ctx)
		}
		rel := strings.TrimSuffix(tail, `"`)
		p := filepath.Join(w.repo, rel)
		cur, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, append(cur, []byte(unescape(addition))...), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `a committed repository with saved logins "`); ok {
		list := strings.TrimSuffix(rest, `"`)
		w.resetRepo(false)
		w.initGitRepo(true)
		w.writeFile("README.md", "# app\n")
		w.commitAll("base")
		w.writeCredentials(strings.Split(list, ",")...)
		return
	}
	if rest, ok := strings.CutPrefix(text, `KOGEN_INIT_ROUTE is set to "`); ok {
		val := strings.TrimSuffix(rest, `"`)
		w.env = envWith(w.env, "KOGEN_INIT_ROUTE="+val)
		return
	}
	if rest, ok := strings.CutPrefix(text, `the standalone kogen-setup CLI runs with "--model" "`); ok {
		modelVal := strings.TrimSuffix(rest, `" on the repository`)
		w.runCLI(w.base, nil, "--model", modelVal, w.repo)
		return
	}
	if rest, ok := strings.CutPrefix(text, `Init exits with code `); ok {
		want, err := strconv.Atoi(rest)
		if err != nil {
			t.Fatal(err)
		}
		if w.initExit != want || (want == 0 && w.initErr != nil) {
			t.Fatalf("%s: got exit=%d err=%v stdout=%q stderr=%q", ctx, w.initExit, w.initErr, w.initStdout, w.initStderr)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `Init fails with code `); ok {
		codeStr, errCode, ok := strings.Cut(rest, ` and error "`)
		if !ok {
			t.Fatalf("%s: bad fail step", ctx)
		}
		wantCode, err := strconv.Atoi(codeStr)
		if err != nil {
			t.Fatal(err)
		}
		wantErr := strings.TrimSuffix(errCode, `"`)
		wantClass, wantReason, ok := strings.Cut(wantErr, "/")
		if !ok {
			t.Fatalf("%s: bad class/reason %q", ctx, wantErr)
		}
		se, ok := sys.AsError(w.initErr)
		if !ok || w.initExit != wantCode || se.Exit != wantCode || se.Class != wantClass || se.Reason != wantReason {
			t.Fatalf("%s: got exit=%d err=%v; want code=%d %s/%s", ctx, w.initExit, w.initErr, wantCode, wantClass, wantReason)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `Init error detail is "`); ok {
		want := strings.TrimSuffix(rest, `"`)
		se, ok := sys.AsError(w.initErr)
		if !ok || se.Detail != want {
			t.Fatalf("%s: error detail got %v, want %q", ctx, w.initErr, want)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `Init stdout contains "`); ok {
		want := strings.TrimSuffix(rest, `"`)
		if !strings.Contains(w.initStdout, want) {
			t.Fatalf("%s: stdout %q missing %q", ctx, w.initStdout, want)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `the provider received `); ok {
		numStr := strings.TrimSuffix(rest, ` requests`)
		want, err := strconv.Atoi(numStr)
		if err != nil {
			t.Fatal(err)
		}
		if got := w.providerRequestCount(); got != want {
			t.Fatalf("%s: provider requests = %d, want %d", ctx, got, want)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `the repository has `); ok {
		numStr := strings.TrimSuffix(strings.TrimSuffix(rest, ` commits`), ` commit`)
		want, err := strconv.Atoi(numStr)
		if err != nil {
			t.Fatal(err)
		}
		if got := w.commitCount(); got != want {
			t.Fatalf("%s: commit count = %d, want %d", ctx, got, want)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `the latest commit subject is "`); ok {
		want := strings.TrimSuffix(rest, `"`)
		got := strings.TrimSpace(w.git("log", "-1", "--format=%s"))
		if got != want {
			t.Fatalf("%s: commit subject = %q, want %q", ctx, got, want)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `the latest commit changed exactly "`); ok {
		want := strings.Split(strings.TrimSuffix(rest, `"`), ",")
		got := strings.Fields(w.git("show", "--name-only", "--format=", "HEAD"))
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Fatalf("%s: committed files = %q, want %q", ctx, got, want)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `file "`); ok {
		if rel, tail, ok := strings.Cut(rest, `" contains "`); ok {
			want := strings.TrimSuffix(tail, `"`)
			data, err := os.ReadFile(filepath.Join(w.repo, rel))
			if err != nil {
				t.Fatalf("%s: read %s: %v", ctx, rel, err)
			}
			if !strings.Contains(string(data), want) {
				t.Fatalf("%s: %s = %q missing %q", ctx, rel, string(data), want)
			}
			return
		}
		if rel, ok := strings.CutSuffix(rest, `" does not exist`); ok {
			if _, err := os.Lstat(filepath.Join(w.repo, rel)); !os.IsNotExist(err) {
				t.Fatalf("%s: %s unexpectedly exists", ctx, rel)
			}
			return
		}
		if rel, ok := strings.CutSuffix(rest, `" remains untracked in git status`); ok {
			st := w.git("status", "--porcelain", "--untracked-files=all")
			if !strings.Contains(st, "?? "+rel) {
				t.Fatalf("%s: expected ?? %s in status %q", ctx, rel, st)
			}
			return
		}
	}
	if rest, ok := strings.CutPrefix(text, `the CLI exits with code `); ok {
		want, err := strconv.Atoi(rest)
		if err != nil {
			t.Fatal(err)
		}
		if w.cliExit != want {
			t.Fatalf("%s: CLI exit = %d, want %d\nstdout=%s\nstderr=%s", ctx, w.cliExit, want, w.cliStdout, w.cliStderr)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `CLI stderr contains "`); ok {
		want := strings.TrimSuffix(rest, `"`)
		if !strings.Contains(w.cliStderr, want) {
			t.Fatalf("%s: CLI stderr %q missing %q", ctx, w.cliStderr, want)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `the CLI JSON reports exit `); ok {
		var doc struct {
			Exit          int `json:"exit"`
			Configuration *struct {
				Path    string `json:"path"`
				Content string `json:"content"`
			} `json:"configuration"`
			Error *string `json:"error"`
		}
		if err := json.Unmarshal([]byte(w.cliStdout), &doc); err != nil {
			t.Fatalf("%s: bad CLI JSON %q: %v", ctx, w.cliStdout, err)
		}
		if codeStr, pathRest, ok := strings.Cut(rest, ` and configuration path "`); ok {
			wantExit, _ := strconv.Atoi(codeStr)
			wantPath := strings.TrimSuffix(pathRest, `"`)
			if doc.Exit != wantExit || doc.Configuration == nil || doc.Configuration.Path != wantPath || doc.Error != nil {
				t.Fatalf("%s: unexpected CLI JSON: %s", ctx, w.cliStdout)
			}
			disk, err := os.ReadFile(filepath.Join(w.repo, wantPath))
			if err != nil || string(disk) != doc.Configuration.Content {
				t.Fatalf("%s: JSON content differs from disk", ctx)
			}
			return
		}
		if codeStr, errRest, ok := strings.Cut(rest, `, null configuration, and error containing "`); ok {
			wantExit, _ := strconv.Atoi(codeStr)
			wantErr := strings.TrimSuffix(errRest, `"`)
			if doc.Exit != wantExit || doc.Configuration != nil || doc.Error == nil || !strings.Contains(*doc.Error, wantErr) {
				t.Fatalf("%s: unexpected CLI JSON: %s", ctx, w.cliStdout)
			}
			return
		}
	}
	if rest, ok := strings.CutPrefix(text, `the written project config `); ok {
		cfg := w.loadProjectConfig(ctx)
		if keep, omitRest, ok := strings.Cut(rest, `contains check "`); ok && keep == "" {
			if keepName, omitName, ok := strings.Cut(omitRest, `" and omits check "`); ok {
				omitName = strings.TrimSuffix(omitName, `"`)
				hasKeep := slices.ContainsFunc(cfg.Checks, func(c project.Check) bool { return c.Name == keepName })
				hasOmit := slices.ContainsFunc(cfg.Checks, func(c project.Check) bool { return c.Name == omitName })
				if !hasKeep || hasOmit {
					t.Fatalf("%s: checks=%+v want %q present and %q absent", ctx, cfg.Checks, keepName, omitName)
				}
				return
			}
			if keepName, ok := strings.CutSuffix(omitRest, `" and has no fixers`); ok {
				hasKeep := slices.ContainsFunc(cfg.Checks, func(c project.Check) bool { return c.Name == keepName })
				if !hasKeep || len(cfg.Fix) != 0 {
					t.Fatalf("%s: checks=%+v fix=%+v", ctx, cfg.Checks, cfg.Fix)
				}
				return
			}
		}
		if omitRest, ok := strings.CutPrefix(rest, `omits check "`); ok {
			omitName := strings.TrimSuffix(omitRest, `"`)
			if slices.ContainsFunc(cfg.Checks, func(c project.Check) bool { return c.Name == omitName }) {
				t.Fatalf("%s: check %q unexpectedly present in %+v", ctx, omitName, cfg.Checks)
			}
			return
		}
		if dirRest, ok := strings.CutPrefix(rest, `sets acceptance steps_dir to "`); ok {
			wantDir := strings.TrimSuffix(dirRest, `"`)
			if cfg.Acceptance == nil || cfg.Acceptance.StepsDir != wantDir {
				t.Fatalf("%s: acceptance = %+v, want steps_dir %q", ctx, cfg.Acceptance, wantDir)
			}
			return
		}
		if runRest, ok := strings.CutPrefix(rest, `contains a check running "`); ok {
			wantRun := strings.TrimSuffix(runRest, `"`)
			if !slices.ContainsFunc(cfg.Checks, func(c project.Check) bool { return c.Run == wantRun }) {
				t.Fatalf("%s: checks %+v missing run %q", ctx, cfg.Checks, wantRun)
			}
			return
		}
		if refRest, ok := strings.CutPrefix(rest, `contains a check referencing "`); ok {
			wantRef := strings.TrimSuffix(refRest, `"`)
			if !slices.ContainsFunc(cfg.Checks, func(c project.Check) bool { return strings.Contains(c.Run, wantRef) }) {
				t.Fatalf("%s: checks %+v missing ref %q", ctx, cfg.Checks, wantRef)
			}
			return
		}
	}
	if rest, ok := strings.CutPrefix(text, `a menu server with a named recipe for stack "`); ok {
		stack := strings.TrimSuffix(rest, `"`)
		w.genLog = filepath.Join(w.base, "recipe.log")
		_ = os.Remove(w.genLog)
		w.setMenuServer(func(rw http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/"+stack+".json" {
				rw.WriteHeader(404)
				return
			}
			doc := map[string]any{
				"starting_points": []any{
					map[string]any{
						"commands": map[string]string{
							"create": fmt.Sprintf("mkdir {{app}} && echo create >> %s", shellQuote(w.genLog)),
							"build":  fmt.Sprintf("echo build >> %s", shellQuote(w.genLog)),
							"test":   fmt.Sprintf("echo test >> %s", shellQuote(w.genLog)),
							"run":    fmt.Sprintf("echo run >> %s", shellQuote(w.genLog)),
						},
					},
				},
			}
			_ = json.NewEncoder(rw).Encode(doc)
		})
		return
	}
	if rest, ok := strings.CutPrefix(text, `a menu server with two starting points for stack "`); ok {
		stack := strings.TrimSuffix(rest, `"`)
		w.writeProgram("fake-create", `sp="$1"; app="$2"; shift 2
mkdir -p "$app"
printf '%s\n' "$sp" > "$app/sp.txt"
: > "$app/flags.txt"
for a in "$@"; do printf '%s\n' "$a" >> "$app/flags.txt"; done`)
		w.setMenuServer(func(rw http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/"+stack+".json" {
				rw.WriteHeader(404)
				return
			}
			_, _ = io.WriteString(rw, `{"starting_points":[{"commands":["fake-create 1 {{app}}","cd {{app}}","touch ran1"]},{"commands":["fake-create 2 {{app}}","cd {{app}}","touch ran2"]}]}`)
		})
		return
	}
	if rest, ok := strings.CutPrefix(text, `a menu server with generator help for stack "`); ok {
		helpStack, tail, ok := strings.Cut(rest, `" and no help for stack "`)
		if !ok {
			t.Fatalf("%s: bad help server step", ctx)
		}
		plainStack := strings.TrimSuffix(tail, `"`)
		w.setMenuServer(func(rw http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/" + helpStack + ".json":
				_, _ = io.WriteString(rw, `{"starting_points":[{"commands":["mkdir {{app}}"],"command_details":[{"run":"echo HELP_BANNER_OK --help"}]}]}`)
			case "/" + plainStack + ".json":
				_, _ = io.WriteString(rw, `{"starting_points":[{"commands":["mkdir {{app}}"],"command_details":[{"run":"echo not-help"}]}]}`)
			default:
				rw.WriteHeader(404)
			}
		})
		return
	}
	if rest, ok := strings.CutPrefix(text, `kogen-setup generate runs --generator-help for stack "`); ok {
		stack := strings.TrimSuffix(rest, `"`)
		w.runCLI(w.base, nil, "generate", "--menu", w.menuSrv.URL, "--generator-help", stack)
		return
	}
	if rest, ok := strings.CutPrefix(text, `kogen-setup generate runs a ready service for app "`); ok {
		app := strings.TrimSuffix(rest, `"`)
		w.readyPort = freeLoopbackPort(t)
		w.genTarget = filepath.Join(w.base, "target-"+app)
		w.genAppPath = filepath.Join(w.genTarget, app)
		gitEnv := []string{
			"GIT_AUTHOR_NAME=Spec",
			"GIT_AUTHOR_EMAIL=spec@example.invalid",
			"GIT_COMMITTER_NAME=Spec",
			"GIT_COMMITTER_EMAIL=spec@example.invalid",
		}
		w.runCLI(w.base, gitEnv, "generate", "--menu", w.menuSrv.URL, "ready-ok", app, w.genTarget)
		return
	}
	if rest, ok := strings.CutPrefix(text, `kogen-setup generate runs against an already occupied port for app "`); ok {
		app := strings.TrimSuffix(rest, `"`)
		if w.bystanderSrv != nil {
			w.bystanderSrv.Close()
		}
		w.bystanderSrv = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(rw, "bystander")
		}))
		t.Cleanup(w.bystanderSrv.Close)
		w.bystanderURL = w.bystanderSrv.URL
		w.readyPort = w.bystanderSrv.Listener.Addr().(*net.TCPAddr).Port
		w.genTarget = filepath.Join(w.base, "target-"+app)
		w.genAppPath = filepath.Join(w.genTarget, app)
		w.runCLI(w.base, nil, "generate", "--menu", w.menuSrv.URL, "ready-ok", app, w.genTarget)
		return
	}
	if rest, ok := strings.CutPrefix(text, `kogen-setup generate runs a service that exits early for app "`); ok {
		app := strings.TrimSuffix(rest, `"`)
		w.readyPort = freeLoopbackPort(t)
		w.genTarget = filepath.Join(w.base, "target-"+app)
		w.genAppPath = filepath.Join(w.genTarget, app)
		w.runCLI(w.base, nil, "generate", "--menu", w.menuSrv.URL, "ready-early", app, w.genTarget)
		return
	}
	if rest, ok := strings.CutPrefix(text, `kogen-setup generate runs a service serving a wrong 200 body for app "`); ok {
		app := strings.TrimSuffix(rest, `"`)
		w.readyPort = freeLoopbackPort(t)
		w.genTarget = filepath.Join(w.base, "target-"+app)
		w.genAppPath = filepath.Join(w.genTarget, app)
		w.runCLI(w.base, nil, "generate", "--menu", w.menuSrv.URL, "ready-wrong-body", app, w.genTarget)
		return
	}
	if rest, ok := strings.CutPrefix(text, `kogen-setup generate runs into a non-empty target for stack "`); ok {
		stack, tail, ok := strings.Cut(rest, `" and app "`)
		if !ok {
			t.Fatalf("%s: bad step", ctx)
		}
		app := strings.TrimSuffix(tail, `"`)
		w.genTarget = filepath.Join(w.base, "nonempty-"+app)
		if err := os.MkdirAll(w.genTarget, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(w.genTarget, "existing"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		w.runCLI(w.base, nil, "generate", "--menu", w.menuSrv.URL, stack, app, w.genTarget)
		return
	}
	if rest, ok := strings.CutPrefix(text, `kogen-setup generate runs with stack "`); ok {
		stack, tail, ok := strings.Cut(rest, `" and app "`)
		if !ok {
			t.Fatalf("%s: bad step", ctx)
		}
		app := strings.TrimSuffix(tail, `"`)
		w.genTarget = filepath.Join(w.base, "refuse-target")
		w.runCLI(w.base, nil, "generate", "--menu", w.menuSrv.URL, stack, app, w.genTarget)
		return
	}
	if rest, ok := strings.CutPrefix(text, `kogen-setup generate runs for stack "`); ok {
		stack, tail, ok := strings.Cut(rest, `" app "`)
		if !ok {
			t.Fatalf("%s: bad generate step", ctx)
		}
		var app string
		args := []string{"generate", "--menu", w.menuSrv.URL}
		if a, spRest, ok := strings.Cut(tail, `" with starting point `); ok {
			app = a
			spStr, flagRest, ok := strings.Cut(spRest, ` and extra flags "`)
			if !ok {
				t.Fatalf("%s: bad sp step", ctx)
			}
			flagStr := strings.TrimSuffix(flagRest, `"`)
			w.genTarget = filepath.Join(w.base, "target-"+stack+"-"+spStr)
			w.genAppPath = filepath.Join(w.genTarget, app)
			args = append(args, "--starting-point", spStr, stack, app, w.genTarget)
			if flagStr != "" {
				args = append(args, "--")
				args = append(args, strings.Split(flagStr, ",")...)
			}
		} else {
			app = strings.TrimSuffix(tail, `"`)
			w.genTarget = filepath.Join(w.base, "target-"+stack+"-"+app)
			w.genAppPath = filepath.Join(w.genTarget, app)
			args = append(args, stack, app, w.genTarget)
		}
		gitEnv := []string{
			"GIT_AUTHOR_NAME=Spec",
			"GIT_AUTHOR_EMAIL=spec@example.invalid",
			"GIT_COMMITTER_NAME=Spec",
			"GIT_COMMITTER_EMAIL=spec@example.invalid",
		}
		w.runCLI(w.base, gitEnv, args...)
		return
	}
	if rest, ok := strings.CutPrefix(text, `the menu server received `); ok {
		numStr := strings.TrimSuffix(rest, ` requests`)
		want, err := strconv.Atoi(numStr)
		if err != nil {
			t.Fatal(err)
		}
		if got := w.menuRequestCount(); got != want {
			t.Fatalf("%s: menu requests = %d, want %d", ctx, got, want)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `the generate JSON reports exit `); ok {
		var doc struct {
			Exit  int     `json:"exit"`
			Path  *string `json:"path"`
			Error *string `json:"error"`
		}
		if err := json.Unmarshal([]byte(w.cliStdout), &doc); err != nil {
			t.Fatalf("%s: bad generate JSON %q: %v", ctx, w.cliStdout, err)
		}
		if codeStr, ok := strings.CutSuffix(rest, ` and the generated app path`); ok {
			wantExit, _ := strconv.Atoi(codeStr)
			if doc.Exit != wantExit || doc.Path == nil || *doc.Path != w.genAppPath || doc.Error != nil {
				t.Fatalf("%s: got JSON %s, want exit %d path %q", ctx, w.cliStdout, wantExit, w.genAppPath)
			}
			return
		}
		if codeStr, ok := strings.CutSuffix(rest, ` and null path`); ok {
			wantExit, _ := strconv.Atoi(codeStr)
			if doc.Exit != wantExit || doc.Path != nil || doc.Error == nil {
				t.Fatalf("%s: got JSON %s, want exit %d null path", ctx, w.cliStdout, wantExit)
			}
			return
		}
		if codeStr, errRest, ok := strings.Cut(rest, ` and error containing "`); ok {
			wantExit, _ := strconv.Atoi(codeStr)
			wantErr := strings.TrimSuffix(errRest, `"`)
			if doc.Exit != wantExit || doc.Path != nil || doc.Error == nil || !strings.Contains(*doc.Error, wantErr) {
				t.Fatalf("%s: got JSON %s, want exit %d error containing %q", ctx, w.cliStdout, wantExit, wantErr)
			}
			return
		}
	}
	if rest, ok := strings.CutPrefix(text, `the recorded recipe order is "`); ok {
		want := strings.Split(strings.TrimSuffix(rest, `"`), ",")
		data, err := os.ReadFile(w.genLog)
		if err != nil {
			t.Fatalf("%s: read log: %v", ctx, err)
		}
		got := strings.Fields(string(data))
		if !slices.Equal(got, want) {
			t.Fatalf("%s: order = %q, want %q", ctx, got, want)
		}
		return
	}
	if rest, ok := strings.CutPrefix(text, `the generated app records starting point `); ok {
		spStr, tail, ok := strings.Cut(rest, ` and exact extra flags "`)
		if !ok {
			t.Fatalf("%s: bad step", ctx)
		}
		f1, f2Rest, ok := strings.Cut(tail, `" and "`)
		if !ok {
			t.Fatalf("%s: bad flags step", ctx)
		}
		f2 := strings.TrimSuffix(f2Rest, `"`)
		spData, err := os.ReadFile(filepath.Join(w.genAppPath, "sp.txt"))
		if err != nil || strings.TrimSpace(string(spData)) != spStr {
			t.Fatalf("%s: sp.txt = %q (%v), want %q", ctx, string(spData), err, spStr)
		}
		if _, err := os.Stat(filepath.Join(w.genAppPath, "ran"+spStr)); err != nil {
			t.Fatalf("%s: missing ran%s marker from cd command: %v", ctx, spStr, err)
		}
		flagsData, err := os.ReadFile(filepath.Join(w.genAppPath, "flags.txt"))
		if err != nil {
			t.Fatalf("%s: read flags.txt: %v", ctx, err)
		}
		gotFlags := strings.Split(strings.TrimSuffix(string(flagsData), "\n"), "\n")
		wantFlags := []string{f1, f2}
		if !slices.Equal(gotFlags, wantFlags) {
			t.Fatalf("%s: flags = %q, want %q", ctx, gotFlags, wantFlags)
		}
		return
	}

	t.Fatalf("%s: unbound step: %s", ctx, text)
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func TestLivingSpecScenarios(t *testing.T) {
	for _, dir := range []string{"../cmd/kogen-setup", "../generate"} {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}
			_, err = os.ReadFile(p)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir("features")
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".feature") {
			files = append(files, e.Name())
		}
	}
	slices.Sort(files)
	if len(files) == 0 {
		t.Fatal("spec/features has no .feature files")
	}
	for _, name := range files {
		data, err := os.ReadFile(filepath.Join("features", name))
		if err != nil {
			t.Fatal(err)
		}
		scenarios := parseFeature(t, filepath.Join("spec/features", name), string(data))
		for _, sc := range scenarios {
			sc := sc
			t.Run(name+"/"+sc.name, func(t *testing.T) {
				t.Parallel()
				w := newWorld(t)
				for _, st := range sc.steps {
					ctx := fmt.Sprintf("%s:%d (%s)", sc.file, st.line, sc.name)
					w.execute(st, ctx)
				}
			})
		}
	}
}
