package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
)

func TestInitAntigravityOptIn(t *testing.T) {
	f := initNewFx(t, true)
	t.Setenv("PATH", f.bin)
	s := sys.NewWith(append(f.env, "KOGEN_INIT_ROUTE=antigravity"), f.repo)
	if _, err := initSelectRoute(s, f.home); err == nil || !strings.Contains(err.Error(), "agy on PATH") {
		t.Fatalf("missing agy should stop without fallback: %v", err)
	}
	f.program("agy", `echo called > "$0.called"; exit 1`)
	marker := filepath.Join(f.bin, "agy.called")
	for _, tc := range []struct{ env, want string }{{"", "chatgpt"}, {"antigravity", "antigravity"}} {
		s := sys.NewWith(append(f.env, "KOGEN_INIT_ROUTE="+tc.env), f.repo)
		s.Stdout, s.Stderr = f.out, f.err
		route, err := initSelectRoute(s, f.home)
		if err != nil || route.name != tc.want {
			t.Fatalf("requested %q got %+v, %v", tc.env, route, err)
		}
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("route selection launched agy: %v", err)
	}
}

func TestInitAntigravityDiscovery(t *testing.T) {
	f := initNewFx(t, false)
	f.write("README.md", "discovery-fixture\n")
	f.commitAll("first")
	f.env = append(f.env, "KOGEN_INIT_ROUTE=antigravity")
	f.program("agy", `
set -eu
[ "$1" != --version ] || { echo 1.5.30; exit 0; }
[ ! -e .git ] && [ ! -e README.md ] || exit 61
case "$*" in
  *"--model gemini-4-neon-xhigh --effort high"*"--dangerously-skip-permissions --settings"*) ;;
  *) exit 62;;
esac
IFS= read -r prompt
case "$*" in
  *"--conversation init-test"*)
    case "$prompt" in *"invalid:"*"one-time machine prerequisite"*) ;; *) exit 63;; esac
    echo '{"event":"result","result":{"status":"SUCCESS","conversation_id":"init-test","structured_output":{"setup":[],"fix":[],"checks":[],"protect":[]},"usage":{"input_tokens":190,"cache_read_tokens":60,"output_tokens":14,"thinking_tokens":5}}}'
    ;;
  *)
    case "$prompt" in *"discovery-fixture"*) ;; *) exit 64;; esac
    echo '{"event":"result","result":{"status":"SUCCESS","conversation_id":"init-test","structured_output":{"setup":["mix local.hex"],"fix":[],"checks":[],"protect":[]},"usage":{"input_tokens":120,"cache_read_tokens":20,"output_tokens":8,"thinking_tokens":3}}}'
    ;;
esac`)
	t.Setenv("PATH", f.bin+":"+os.Getenv("PATH"))
	_, diag := f.mustRun()
	if !strings.Contains(diag, "input=190 cached=60 output=14 reasoning=5") || len(f.requests()) != 0 {
		t.Fatal(diag)
	}
	lineup, err := project.LoadModels(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range project.ModelRoles {
		effort := "high"
		if name == "build" {
			effort = "medium"
		}
		want := project.Role{Executor: project.ExecutorAntigravity, Model: "gemini-4-neon-xhigh", Effort: effort}
		if got := lineup.Roles[name]; got != want {
			t.Errorf("%s: got %+v want %+v", name, got, want)
		}
	}
	if f.git("show", "HEAD:"+project.ModelsPath) != f.read(project.ModelsPath) {
		t.Fatal("models not committed")
	}
}

func TestInitAntigravityFailureKeepsUsage(t *testing.T) {
	f := initNewFx(t, true)
	f.write("README.md", "fixture\n")
	f.commitAll("first")
	before := f.git("rev-parse", "HEAD")
	f.env = append(f.env, "KOGEN_INIT_ROUTE=antigravity")
	f.program("agy", `
[ "$1" != --version ] || { echo 1.5.30; exit 0; }
IFS= read -r prompt
echo '{"event":"result","result":{"status":"FAILED","usage":{"input_tokens":120,"cache_read_tokens":20,"output_tokens":8,"thinking_tokens":3}}}'`)
	t.Setenv("PATH", f.bin+":"+os.Getenv("PATH"))
	f.wantError("provider", "executor_failed", 4)
	if !strings.Contains(f.err.String(), "input=120 cached=20 output=8 reasoning=3") {
		t.Fatal(f.err.String())
	}
	if len(f.requests()) != 0 || f.git("rev-parse", "HEAD") != before || f.git("status", "--porcelain") != "" {
		t.Fatal("unexpected fallback or checkout changes")
	}
}
