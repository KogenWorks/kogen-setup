package setup

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor/claudecode"
	"github.com/KogenAI/kogen-loop/sys"
)

func TestCheckoutIdentityAndChangedTo(t *testing.T) {
	parallel(t)

	tests := []struct {
		name   string
		setup  func(t *testing.T, f *initFx)
		mutate func(t *testing.T, f *initFx)
		want   []string
	}{
		{
			name:   "unchanged with preexisting edit and untracked",
			setup:  func(t *testing.T, f *initFx) { f.write("README.md", "dirty\n"); f.write("pre.txt", "keep\n") },
			mutate: func(t *testing.T, f *initFx) {},
			want:   nil,
		},
		{
			name:   "tracked content edit",
			mutate: func(t *testing.T, f *initFx) { f.write("README.md", "edited\n") },
			want:   []string{"README.md"},
		},
		{
			name: "tracked mode change",
			mutate: func(t *testing.T, f *initFx) {
				if err := os.Chmod(filepath.Join(f.repo, "README.md"), 0755); err != nil {
					t.Fatal(err)
				}
			},
			want: []string{"README.md"},
		},
		{
			name: "symlink target change",
			setup: func(t *testing.T, f *initFx) {
				if err := os.Symlink("target-a", filepath.Join(f.repo, "link")); err != nil {
					t.Fatal(err)
				}
				f.commitAll("add symlink")
			},
			mutate: func(t *testing.T, f *initFx) {
				p := filepath.Join(f.repo, "link")
				if err := os.Remove(p); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink("target-b", p); err != nil {
					t.Fatal(err)
				}
			},
			want: []string{"link"},
		},
		{
			name: "symlink replaced by regular file with same text",
			setup: func(t *testing.T, f *initFx) {
				if err := os.Symlink("same-text", filepath.Join(f.repo, "link")); err != nil {
					t.Fatal(err)
				}
				f.commitAll("add symlink")
			},
			mutate: func(t *testing.T, f *initFx) {
				p := filepath.Join(f.repo, "link")
				if err := os.Remove(p); err != nil {
					t.Fatal(err)
				}
				f.write("link", "same-text")
			},
			want: []string{"link"},
		},
		{
			name:   "index only change via git add",
			setup:  func(t *testing.T, f *initFx) { f.write("README.md", "dirty\n") },
			mutate: func(t *testing.T, f *initFx) { f.git("add", "README.md") },
			want:   []string{"index"},
		},
		{
			name: "HEAD moved by commit",
			mutate: func(t *testing.T, f *initFx) {
				f.write("committed.txt", "c\n")
				f.commitAll("new commit")
			},
			want: []string{"HEAD", "index", "committed.txt"},
		},
		{
			name: "kogen local paths excluded",
			mutate: func(t *testing.T, f *initFx) {
				f.write(".kogen/local/note.txt", "scratch\n")
				f.write(".kogen/local/sub/deep.txt", "deep\n")
			},
			want: nil,
		},
		{
			name: "deleted tracked file",
			mutate: func(t *testing.T, f *initFx) {
				if err := os.Remove(filepath.Join(f.repo, "README.md")); err != nil {
					t.Fatal(err)
				}
			},
			want: []string{"README.md"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := initNewFx(t, false)
			f.write("README.md", "# Fixture\n")
			f.commitAll("seed")
			if tc.setup != nil {
				tc.setup(t, f)
			}
			repo, err := git.OpenReadOnly(f.repo, f.env)
			if err != nil {
				t.Fatal(err)
			}
			base, err := checkoutIdentity(repo)
			if err != nil {
				t.Fatal(err)
			}
			tc.mutate(t, f)
			after, err := checkoutIdentity(repo)
			if err != nil {
				t.Fatal(err)
			}
			got := base.changedTo(after)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("changedTo() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCheckoutRemoveNewUntrackedAndUnremovable(t *testing.T) {
	parallel(t)

	t.Run("removes new untracked and preserves preexisting", func(t *testing.T) {
		f := initNewFx(t, false)
		f.write("README.md", "# Fixture\n")
		f.commitAll("seed")
		f.write("preexisting.txt", "keep\n")

		guard, err := newCheckoutGuard(f.repo, f.env)
		if err != nil {
			t.Fatal(err)
		}
		f.write("scratch.txt", "temp\n")
		f.write("nested/dir/temp.txt", "temp\n")
		f.write(".kogen/local/note.txt", "local\n")

		if err := guard.check(); err != nil {
			t.Fatalf("check() = %v, want nil", err)
		}
		if f.exists("scratch.txt") {
			t.Error("scratch.txt still exists, want removed")
		}
		if f.exists("nested/dir/temp.txt") {
			t.Error("nested/dir/temp.txt still exists, want removed")
		}
		if !f.exists("preexisting.txt") {
			t.Error("preexisting.txt missing, want preserved")
		}
		if !f.exists(".kogen/local/note.txt") {
			t.Error(".kogen/local/note.txt missing, want preserved")
		}
	})

	t.Run("unremovable untracked fails with baseline_changed naming path", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root bypasses directory write permissions")
		}
		f := initNewFx(t, false)
		f.write("README.md", "# Fixture\n")
		f.commitAll("seed")

		guard, err := newCheckoutGuard(f.repo, f.env)
		if err != nil {
			t.Fatal(err)
		}
		lockedDir := filepath.Join(f.repo, "locked")
		f.write("locked/stuck.txt", "cannot remove\n")
		if err := os.Chmod(lockedDir, 0500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(lockedDir, 0700) })

		err = guard.check()
		se, ok := sys.AsError(err)
		if !ok {
			t.Fatalf("check() error = %v, want *sys.Error", err)
		}
		if se.Class != "candidate" || se.Reason != "baseline_changed" || se.Exit != 1 {
			t.Fatalf("got %s/%s exit=%d, want candidate/baseline_changed exit=1", se.Class, se.Reason, se.Exit)
		}
		rendered := se.Render()
		if !strings.Contains(rendered, "changed: locked/stuck.txt") {
			t.Fatalf("rendered = %q, want locked/stuck.txt", rendered)
		}
	})
}

func TestFormatChangedLinesAndSanitizePinChanges(t *testing.T) {
	parallel(t)

	t.Run("formatChangedLines bounds to 20 with remaining count", func(t *testing.T) {
		makeItems := func(n int) []string {
			out := make([]string, n)
			for i := 0; i < n; i++ {
				out[i] = fmt.Sprintf("f%02d.txt", i+1)
			}
			return out
		}
		tests := []struct {
			name      string
			count     int
			wantLen   int
			wantLast  string
			wantFirst string
		}{
			{"empty", 0, 0, "", ""},
			{"one", 1, 1, "changed: f01.txt", "changed: f01.txt"},
			{"exact boundary 20", 20, 20, "changed: f20.txt", "changed: f01.txt"},
			{"21 items", 21, 21, "... and 1 more", "changed: f01.txt"},
			{"25 items", 25, 21, "... and 5 more", "changed: f01.txt"},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				got := formatChangedLines(makeItems(tc.count))
				if len(got) != tc.wantLen {
					t.Fatalf("len(formatChangedLines(%d)) = %d, want %d: %v", tc.count, len(got), tc.wantLen, got)
				}
				if tc.wantLen > 0 {
					if got[0] != tc.wantFirst {
						t.Errorf("first = %q, want %q", got[0], tc.wantFirst)
					}
					if got[len(got)-1] != tc.wantLast {
						t.Errorf("last = %q, want %q", got[len(got)-1], tc.wantLast)
					}
				}
			})
		}
	})

	t.Run("sanitizePinChanges strips hooks directory value", func(t *testing.T) {
		tests := []struct {
			name string
			in   []string
			want []string
		}{
			{
				name: "strips path from hooks directory entry",
				in:   []string{"core.hooksPath", "hooks directory /secret/hooks/sentinel-value"},
				want: []string{"core.hooksPath", "hooks directory"},
			},
			{
				name: "deduplicates repeated hooks directory entries",
				in:   []string{"hooks directory /a/b", "hooks directory /c/d", ".git/hooks/pre-commit"},
				want: []string{"hooks directory", ".git/hooks/pre-commit"},
			},
			{
				name: "preserves hook paths and config keys",
				in:   []string{".git/hooks/pre-commit", "core.fsmonitor"},
				want: []string{".git/hooks/pre-commit", "core.fsmonitor"},
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				got := sanitizePinChanges(tc.in)
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("sanitizePinChanges(%v) = %v, want %v", tc.in, got, tc.want)
				}
			})
		}
	})
}

func installInitCheckoutClaudeStub(t *testing.T, home string) {
	t.Helper()
	size, ok := claudecode.RuntimeSize()
	if !ok {
		t.Skip("Claude Code runtime is unavailable on this platform")
	}
	t.Setenv(claudecode.SeamEnv, "http://127.0.0.1:1")
	p := claudecode.RuntimePath(home)
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	stub := `#!/bin/sh
case "$1" in
  --version) echo '` + claudecode.Version + ` (Claude Code)'; exit 0;;
  auth) echo '{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty"}'; exit 0;;
  -p) ;;
  *) exit 64;;
esac
while [ "$#" -gt 0 ]; do
  if [ "$1" = --session-id ]; then sid="$2"; break; fi
  shift
done
test -n "$sid" || exit 64
case "$INIT_CHECKOUT_ACTION" in
  edit-tracked-and-untracked)
    printf 'agent edit\n' >> README.md
    printf 'temp\n' > scratch.txt
    ;;
  untracked-only)
    printf 'temp\n' > scratch.txt
    ;;
  index-only)
    git add README.md
    ;;
  commit)
    printf 'committed\n' > committed.txt
    git add committed.txt
    git commit -qm agent-commit
    ;;
  edit-hook)
    mkdir -p .git/hooks
    printf '#!/bin/sh\nexit 0\n' > .git/hooks/pre-commit
    chmod 755 .git/hooks/pre-commit
    ;;
  set-hooks-path)
    git config core.hooksPath /secret/hooks/sentinel-value
    ;;
  kogen-local)
    mkdir -p .kogen/local
    printf 'local\n' > .kogen/local/note.txt
    ;;
  edit-tracked-and-error)
    printf 'agent edit\n' >> README.md
    echo 'simulated round error' >&2
    exit 1
    ;;
esac
printf '{"type":"system","subtype":"init","cwd":"%s","session_id":"%s","model":"claude-sonnet-5-5","permissionMode":"bypassPermissions","apiKeySource":"none","mcp_servers":[],"claude_code_version":"` + claudecode.Version + `","uuid":"00000000-0000-4000-8000-000000000001"}\n' "$PWD" "$sid"
printf '{"type":"result","subtype":"success","is_error":false,"num_turns":1,"session_id":"%s","result":"fixture","terminal_reason":"completed","stop_reason":"end_turn","permission_denials":[],"structured_output":{"setup":[],"fix":[],"checks":[],"protect":[]}}\n' "$sid"
`
	if err := os.WriteFile(p, []byte(stub), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(p, size); err != nil {
		t.Fatal(err)
	}
}

func TestInitExternalDiscoveryKeepsCheckout(t *testing.T) {
	tests := []struct {
		name        string
		preexisting bool
		action      string
		wantExit    int
		wantReason  string
		wantMention string
		wantExclude string
		check       func(t *testing.T, f *initFx, headBefore string)
	}{
		{
			name:        "clean run preserves preexisting changes",
			preexisting: true,
			action:      "none",
			wantExit:    0,
			check: func(t *testing.T, f *initFx, headBefore string) {
				if got := f.read("README.md"); got != "# Fixture\npreexisting edit\n" {
					t.Errorf("README.md = %q, want preexisting edit intact", got)
				}
				if got := f.read("preexisting.txt"); got != "keep me\n" {
					t.Errorf("preexisting.txt = %q, want intact", got)
				}
			},
		},
		{
			name:        "tracked edit plus untracked deletes scratch and stops",
			action:      "edit-tracked-and-untracked",
			wantExit:    1,
			wantReason:  "baseline_changed",
			wantMention: "README.md",
			check: func(t *testing.T, f *initFx, headBefore string) {
				if f.exists("scratch.txt") {
					t.Error("scratch.txt still exists, want removed")
				}
				if !strings.Contains(f.read("README.md"), "agent edit\n") {
					t.Error("README.md edit did not remain in place")
				}
				if f.exists(project.ConfigPath) || f.exists(project.ModelsPath) || f.head() != headBefore {
					t.Error("init wrote configuration or moved HEAD")
				}
			},
		},
		{
			name:     "untracked only deletes scratch and completes",
			action:   "untracked-only",
			wantExit: 0,
			check: func(t *testing.T, f *initFx, headBefore string) {
				if f.exists("scratch.txt") {
					t.Error("scratch.txt still exists, want removed")
				}
			},
		},
		{
			name:        "index only git add stops",
			preexisting: true,
			action:      "index-only",
			wantExit:    1,
			wantReason:  "baseline_changed",
			wantMention: "index",
			check: func(t *testing.T, f *initFx, headBefore string) {
				if f.exists(project.ConfigPath) || f.exists(project.ModelsPath) || f.head() != headBefore {
					t.Error("init wrote configuration or moved HEAD")
				}
			},
		},
		{
			name:        "commit moving HEAD stops with head_moved",
			action:      "commit",
			wantExit:    1,
			wantReason:  "head_moved",
			wantMention: "HEAD",
			check: func(t *testing.T, f *initFx, headBefore string) {
				if f.exists(project.ConfigPath) || f.exists(project.ModelsPath) {
					t.Error("init wrote configuration")
				}
			},
		},
		{
			name:        "hook edit stops with execution_state_changed",
			action:      "edit-hook",
			wantExit:    1,
			wantReason:  "execution_state_changed",
			wantMention: ".git/hooks/pre-commit",
			check: func(t *testing.T, f *initFx, headBefore string) {
				if f.exists(project.ConfigPath) || f.exists(project.ModelsPath) || f.head() != headBefore {
					t.Error("init wrote configuration or moved HEAD")
				}
			},
		},
		{
			name:        "core.hooksPath stops without leaking value",
			action:      "set-hooks-path",
			wantExit:    1,
			wantReason:  "execution_state_changed",
			wantMention: "core.hooksPath",
			wantExclude: "/secret/hooks/sentinel-value",
			check: func(t *testing.T, f *initFx, headBefore string) {
				if f.exists(project.ConfigPath) || f.exists(project.ModelsPath) || f.head() != headBefore {
					t.Error("init wrote configuration or moved HEAD")
				}
			},
		},
		{
			name:     "kogen local file ignored and completes",
			action:   "kogen-local",
			wantExit: 0,
			check: func(t *testing.T, f *initFx, headBefore string) {
				if !f.exists(".kogen/local/note.txt") {
					t.Error(".kogen/local/note.txt was removed, want kept")
				}
			},
		},
		{
			name:        "erroring round that edited tracked file reports baseline_changed",
			action:      "edit-tracked-and-error",
			wantExit:    1,
			wantReason:  "baseline_changed",
			wantMention: "README.md",
			check: func(t *testing.T, f *initFx, headBefore string) {
				if !strings.Contains(f.read("README.md"), "agent edit\n") {
					t.Error("README.md edit did not remain in place")
				}
				if f.exists(project.ConfigPath) || f.exists(project.ModelsPath) || f.head() != headBefore {
					t.Error("init wrote configuration or moved HEAD")
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := initNewFx(t, false)
			creds := filepath.Join(f.home, ".kogen", "credentials")
			if err := os.MkdirAll(creds, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(creds, "claude-code.json"), []byte(`{"provider":"claude-code","api_key":"fixture"}`), 0600); err != nil {
				t.Fatal(err)
			}
			f.write("README.md", "# Fixture\n")
			f.commitAll("seed")
			if tc.action == "edit-hook" {
				f.git("config", "--unset", "core.hooksPath")
			}
			headBefore := f.head()
			if tc.preexisting {
				f.write("README.md", "# Fixture\npreexisting edit\n")
				f.write("preexisting.txt", "keep me\n")
			}

			installInitCheckoutClaudeStub(t, f.home)
			f.env = append(f.env, "KOGEN_INIT_ROUTE=claude-code", "INIT_CHECKOUT_ACTION="+tc.action)

			code, out, diag, err := f.run("")
			if code != tc.wantExit {
				t.Fatalf("exit = %d, want %d (err=%v)\nstdout: %s\nstderr: %s", code, tc.wantExit, err, out, diag)
			}
			if tc.wantExit == 0 {
				if err != nil {
					t.Fatalf("err = %v, want nil", err)
				}
				if strings.Contains(diag, "candidate/") {
					t.Errorf("unexpected candidate output in stderr: %s", diag)
				}
			} else {
				se, ok := sys.AsError(err)
				if !ok {
					t.Fatalf("err = %v, want *sys.Error", err)
				}
				if se.Class != "candidate" || se.Reason != tc.wantReason || se.Exit != 1 {
					t.Fatalf("got %s/%s exit=%d, want candidate/%s exit=1", se.Class, se.Reason, se.Exit, tc.wantReason)
				}
				rendered := se.Render()
				if !strings.Contains(rendered, tc.wantMention) {
					t.Errorf("rendered = %q, want mention %q", rendered, tc.wantMention)
				}
				if !strings.Contains(rendered, "left in place") || !strings.Contains(rendered, "wrote nothing") {
					t.Errorf("rendered = %q, want left in place and wrote nothing", rendered)
				}
				if tc.wantExclude != "" && (strings.Contains(rendered, tc.wantExclude) || strings.Contains(diag, tc.wantExclude) || strings.Contains(out, tc.wantExclude)) {
					t.Errorf("output leaked %q\nrendered: %s\nstderr: %s\nstdout: %s", tc.wantExclude, rendered, diag, out)
				}
			}
			if tc.check != nil {
				tc.check(t, f, headBefore)
			}
		})
	}
}
