package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestValidateCommandControls(t *testing.T) {
	cases := []struct{ role, command, label string }{
		{"setup", "set -e\nnpm ci", "setup entry 1"}, {"checks", "mix test\a", "check test"},
		{"checks", "mix test\r", "check test"}, {"fix", "mix format\r", "fix entry 1"}, {"setup", "npm ci\x7f", "setup entry 1"},
		{"setup", "\n", "setup entry 1"}, {"fix", "mix format\a", "fix entry 1"}, {"checks", "\r", "check test"},
	}
	for _, tc := range cases {
		t.Run(tc.label+tc.command, func(t *testing.T) {
			var value any = []any{tc.command}
			if tc.role == "checks" {
				value = initCheckList("test", tc.command)
			}
			_, problems := Validate(map[string]any{tc.role: value}, InitContext{})
			text := strings.Join(problems, " ")
			if !strings.Contains(text, tc.label) || !strings.Contains(text, "one command per entry") || !strings.Contains(text, `\`) {
				t.Fatalf("unsafe or missing diagnostic: %q", problems)
			}
		})
	}
	if _, p := Validate(map[string]any{"setup": []any{"set -e", "npm ci"}}, InitContext{}); len(p) != 0 {
		t.Fatal(p)
	}
}

func TestValidateCommandTabs(t *testing.T) {
	run := "printf 'a\tb\\n' | cut -f2"
	got, problems := Validate(map[string]any{"setup": []any{"mix\tdeps.get"}, "fix": []any{"mix\tformat"}, "checks": initCheckList("cols", run)}, InitContext{})
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	if got.Setup[0] != "mix\tdeps.get" || got.Fix[0] != "mix\tformat" || got.Checks[0].Run != run {
		t.Fatalf("changed: %+v", got)
	}
	for role, want := range map[string]string{"setup": "setup must be a list of non-empty commands", "fix": "fix must be a list of non-empty commands"} {
		for _, command := range []string{"\t", " \t "} {
			if _, p := Validate(map[string]any{role: []any{command}}, InitContext{}); len(p) != 1 || p[0] != want {
				t.Fatalf("%s %q: %q", role, command, p)
			}
		}
	}
	if _, p := Validate(map[string]any{"checks": initCheckList("test", "\t")}, InitContext{}); len(p) != 1 || p[0] != "check test has no command" {
		t.Fatal(p)
	}
}

func TestInitWritesTabCheckAndReadsItBack(t *testing.T) {
	run := "printf 'a\tb\\n' | cut -f2"
	f := initNewFx(t, true, initSubmit(map[string]any{"setup": []any{}, "fix": []any{}, "checks": initCheckList("cols", run), "protect": []any{}}))
	f.write("README.md", "notes\n")
	f.commitAll("notes")
	f.mustRun()
	if checks := f.config().Checks; len(checks) != 1 || checks[0].Name != "cols" || checks[0].Run != run {
		t.Fatalf("checks: %+v", checks)
	}
}

func TestWrittenConfigRoundTrip(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".kogen"), 0755); err != nil {
		t.Fatal(err)
	}
	want := &project.Config{Setup: []string{"echo 'it''s'", "mix deps.get"}, Fix: []string{"mix format"}, Checks: []project.Check{{Name: "test", Run: "mix test"}}, Protect: []string{"mix.exs"}, Acceptance: &project.Acceptance{Run: "mix test", StepsDir: "features/steps"}}
	if err := os.WriteFile(filepath.Join(root, project.ConfigPath), []byte(project.RenderConfig(want)), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := project.LoadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = initCompareConfig(want, got); err != nil {
		t.Fatal(err)
	}
}

func TestWrittenConfigDifferences(t *testing.T) {
	base := func() *project.Config {
		return &project.Config{Setup: []string{"mix deps.get", "npm ci"}, Fix: []string{"mix format"}, Checks: []project.Check{{Name: "test", Run: "mix test"}}, Protect: []string{"mix.exs"}, Acceptance: &project.Acceptance{Run: "mix test", StepsDir: "features/steps"}}
	}
	cases := []struct {
		label  string
		change func(*project.Config)
	}{
		{"setup", func(c *project.Config) { c.Setup[0], c.Setup[1] = c.Setup[1], c.Setup[0] }}, {"fix", func(c *project.Config) { c.Fix = nil }},
		{"test", func(c *project.Config) { c.Checks[0].Name = "other" }}, {"test", func(c *project.Config) { c.Checks[0].Run = "other" }},
		{"protect", func(c *project.Config) { c.Protect = append(c.Protect, "other") }}, {"acceptance", func(c *project.Config) { c.Acceptance = nil }},
		{"acceptance run", func(c *project.Config) { c.Acceptance.Run = "other" }}, {"acceptance steps", func(c *project.Config) { c.Acceptance.StepsDir = "other" }},
	}
	for _, tc := range cases {
		got := base()
		tc.change(got)
		err := initCompareConfig(base(), got)
		if err == nil || !strings.Contains(err.Error(), tc.label) {
			t.Fatalf("%s: %v", tc.label, err)
		}
	}
	if err := initCompareConfig(&project.Config{}, &project.Config{Setup: []string{}, Fix: []string{}, Checks: []project.Check{}, Protect: []string{}}); err != nil {
		t.Fatal(err)
	}
}

func TestIntegrityRestoreExistingFiles(t *testing.T) {
	root := t.TempDir()
	name := filepath.Join(root, ".gitignore")
	if err := os.WriteFile(name, []byte("original\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".kogen"), 0755); err != nil {
		t.Fatal(err)
	}
	models := filepath.Join(root, project.ModelsPath)
	if err := os.WriteFile(models, []byte(project.ModelsTemplate()), 0600); err != nil {
		t.Fatal(err)
	}
	saved, err := initSnapshot(root, []string{".gitignore", project.ModelsPath, "new"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "new"), []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(models, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := initRestore(root, saved); err != nil {
		t.Fatal(err)
	}
	team, err := os.ReadFile(models)
	if err != nil || string(team) != project.ModelsTemplate() {
		t.Fatalf("models: %q %v", team, err)
	}
	data, err := os.ReadFile(name)
	if err != nil || string(data) != "original\n" {
		t.Fatalf("%q %v", data, err)
	}
	st, err := os.Stat(name)
	if err != nil || st.Mode().Perm() != 0600 {
		t.Fatalf("%v %v", st, err)
	}
	if _, err := os.Stat(filepath.Join(root, "new")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestInitFailedWriteRemovesNewDirectories(t *testing.T) {
	for _, tc := range []struct {
		name   string
		preDir bool
	}{{"no .kogen before", false}, {"empty .kogen before", true}} {
		t.Run(tc.name, func(t *testing.T) {
			f := initNewFx(t, true, initNothing())
			f.write("README.md", "# fixture\n")
			f.commitAll("initial")
			f.write(".git/info/exclude", ".gitignore\n")
			// An empty directory at .gitignore makes writing it fail.
			if err := os.Mkdir(filepath.Join(f.repo, ".gitignore"), 0o755); err != nil {
				t.Fatal(err)
			}
			if tc.preDir {
				if err := os.Mkdir(filepath.Join(f.repo, ".kogen"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			head := f.head()
			exit, out, _, err := f.run("")
			if exit != 70 || err == nil || !strings.Contains(err.Error(), ".gitignore") || strings.Contains(err.Error(), "restoring files") {
				t.Fatalf("exit %d err %v", exit, err)
			}
			if strings.Contains(out, "Initialized Kogen") {
				t.Fatalf("output %q", out)
			}
			if f.exists(project.ConfigPath) || f.exists(project.ModelsPath) {
				t.Fatal("configuration left behind")
			}
			if tc.preDir && !f.exists(".kogen") {
				t.Fatal(".kogen removed, want kept")
			}
			if s := f.dirtyPaths(); s != "" {
				t.Fatalf("status %q", s)
			}
			if f.head() != head {
				t.Fatal("HEAD changed")
			}
		})
	}
}

func TestIntegrityRestoreNewDirectories(t *testing.T) {
	for _, keep := range []bool{false, true} {
		root := t.TempDir()
		saved, err := initSnapshot(root, []string{"features/steps/README.md"})
		if err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(root, "features", "steps")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if keep {
			if err := os.WriteFile(filepath.Join(root, "features", "other"), []byte("y"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := initRestore(root, saved); err != nil {
			t.Fatalf("keep %v: %v", keep, err)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("keep %v: features/steps remains: %v", keep, err)
		}
		if _, err := os.Stat(filepath.Join(root, "features")); keep != (err == nil) {
			t.Fatalf("keep %v: features: %v", keep, err)
		}
		_, err = os.Stat(filepath.Join(root, "features", "other"))
		if keep != (err == nil) {
			t.Fatalf("keep %v: other: %v", keep, err)
		}
		if err := initRestore(root, saved); err != nil {
			t.Fatalf("second restore: %v", err)
		}
	}
	// A dangling symlink in place of a directory existed before the snapshot and stays.
	root := t.TempDir()
	link := filepath.Join(root, ".kogen")
	if err := os.Symlink(filepath.Join(root, "missing"), link); err != nil {
		t.Fatal(err)
	}
	saved, err := initSnapshot(root, []string{project.ConfigPath})
	if err != nil {
		t.Fatal(err)
	}
	if err := initRestore(root, saved); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(link); err != nil {
		t.Fatalf("dangling .kogen symlink removed: %v", err)
	}
}

func TestInitRestoreEnforcesSavedFileMode(t *testing.T) {
	root := t.TempDir()
	name := filepath.Join(root, "restricted")
	if err := os.WriteFile(name, []byte("original\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	saved, err := initSnapshot(root, []string{"restricted"})
	if err != nil {
		t.Fatal(err)
	}
	// WriteFile keeps the mode of an existing file, so only an explicit chmod restores 0600.
	if err := os.Chmod(name, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := initRestore(root, saved); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(name); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v err %v", st, err)
	}
}

func TestInitRestoreFailureAfterWrittenConfigMismatch(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores file permissions")
	}
	f := initNewFx(t, true, initNothing())
	f.write("README.md", "# fixture\n")
	f.write(project.ModelsPath, project.ModelsTemplate())
	f.commitAll("initial")
	// The local checks file is untracked, so only reloading the written configuration sees it.
	f.write(project.LocalChecksPath, "checks: [x\n")
	models := filepath.Join(f.repo, project.ModelsPath)
	if err := os.Chmod(models, 0o400); err != nil {
		t.Fatal(err)
	}
	exit, _, _, err := f.run("")
	if exit != 3 || err == nil || !strings.Contains(err.Error(), "loading written configuration") || !strings.Contains(err.Error(), "restoring files") {
		t.Fatalf("exit %d err %v", exit, err)
	}
}

// initSymlinkOutside makes a file outside the repository and a symlink to it at path.
func initSymlinkOutside(t *testing.T, f *initFx, path, content string) (link, target string) {
	t.Helper()
	target = filepath.Join(filepath.Dir(f.repo), "outside-"+strings.ReplaceAll(path, "/", "-"))
	if content != "" {
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link = filepath.Join(f.repo, path)
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	return link, target
}

func initWantSymlinkRefusal(t *testing.T, f *initFx, link, target, content, path string, commits bool) {
	t.Helper()
	head, status := "", f.dirtyPaths()
	if commits {
		head = f.head()
	}
	e := f.wantError("environment", "symlink_target", 5)
	if !strings.Contains(e.Error(), path+" is a symbolic link") {
		t.Fatalf("error does not name %s: %v", path, e)
	}
	if got, err := os.Readlink(link); err != nil || got != target {
		t.Fatalf("symlink %q %v", got, err)
	}
	if b, err := os.ReadFile(target); content == "" && !os.IsNotExist(err) || content != "" && (err != nil || string(b) != content) {
		t.Fatalf("target %q %v", b, err)
	}
	if commits && f.head() != head || f.dirtyPaths() != status {
		t.Fatalf("repository changed: %q -> %q", status, f.dirtyPaths())
	}
	if f.exists(project.ConfigPath) && path != project.ConfigPath {
		t.Fatal("project.yaml was written")
	}
}

func TestInitRefusesSymlinkedGitignoreBeforeWriting(t *testing.T) {
	f := initNewFx(t, true, initNothing())
	link, target := initSymlinkOutside(t, f, ".gitignore", "outside")
	initWantSymlinkRefusal(t, f, link, target, "outside", ".gitignore", false)
	if f.exists(project.ModelsPath) {
		t.Fatal("models.yaml was written")
	}
	if len(f.requests()) != 0 {
		t.Fatal("a model request was made")
	}
}

func TestInitRefusesSymlinkAtOtherWriteTarget(t *testing.T) {
	// A tracked dangling symlink at models.yaml: init would write through it.
	f := initNewFx(t, true, initNothing())
	f.write("README.md", "# fixture\n")
	link, target := initSymlinkOutside(t, f, project.ModelsPath, "")
	f.commitAll("initial")
	initWantSymlinkRefusal(t, f, link, target, "", project.ModelsPath, true)
	if f.exists(project.ConfigPath) {
		t.Fatal("project.yaml was written")
	}

	// An untracked symlink at project.yaml, to a valid configuration.
	g := initNewFx(t, true, initNothing())
	g.write("README.md", "# fixture\n")
	g.commitAll("initial")
	link, target = initSymlinkOutside(t, g, project.ConfigPath, project.Template())
	initWantSymlinkRefusal(t, g, link, target, project.Template(), project.ConfigPath, true)

	// An existing models.yaml symlink to an existing file is only read and stays accepted.
	h := initNewFx(t, true, initNothing())
	h.write("README.md", "# fixture\n")
	link, target = initSymlinkOutside(t, h, project.ModelsPath, project.ModelsTemplate())
	h.commitAll("initial")
	h.mustRun()
	if got, err := os.Readlink(link); err != nil || got != target {
		t.Fatalf("symlink %q %v", got, err)
	}
	if !h.exists(project.ConfigPath) {
		t.Fatal("project.yaml not written")
	}
}

func TestInitRegularWriteTargetsStillCommitted(t *testing.T) {
	f := initNewFx(t, true)
	f.write(".gitignore", "node_modules/\n")
	f.mustRun()
	files := strings.Join(f.commitFiles(), " ")
	for _, want := range []string{".gitignore", project.ConfigPath, project.ModelsPath} {
		if !strings.Contains(files, want) {
			t.Fatalf("commit files %q lack %s", files, want)
		}
	}
	if !strings.Contains(f.read(".gitignore"), "node_modules/") {
		t.Fatal("gitignore line lost")
	}
}

func TestInitRefusesSymlinkedParentDirectory(t *testing.T) {
	// Untracked .kogen symlink to an empty outside directory: no write target exists there.
	f := initNewFx(t, true, initNothing())
	f.write("README.md", "# fixture\n")
	f.commitAll("initial")
	outside := filepath.Join(filepath.Dir(f.repo), "outside-kogen-empty")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(f.repo, ".kogen")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	head, status := f.head(), f.dirtyPaths()
	e := f.wantError("environment", "symlink_target", 5)
	if !strings.Contains(e.Error(), ".kogen is a symbolic link") {
		t.Fatalf("error does not name .kogen: %v", e)
	}
	if got, err := os.Readlink(link); err != nil || got != outside {
		t.Fatalf("symlink %q %v", got, err)
	}
	if entries, err := os.ReadDir(outside); err != nil || len(entries) != 0 {
		t.Fatalf("outside directory changed: %v %v", entries, err)
	}
	if f.head() != head || f.dirtyPaths() != status {
		t.Fatalf("repository changed: %q -> %q", status, f.dirtyPaths())
	}
	if f.exists(".gitignore") || len(f.requests()) != 0 {
		t.Fatal("init wrote or requested after refusal")
	}

	// Tracked .kogen symlink to a non-empty outside directory.
	g := initNewFx(t, true, initNothing())
	outside = filepath.Join(filepath.Dir(g.repo), "outside-kogen-full")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "keep.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	link = filepath.Join(g.repo, ".kogen")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	g.commitAll("initial")
	head, status = g.head(), g.dirtyPaths()
	e = g.wantError("environment", "symlink_target", 5)
	if !strings.Contains(e.Error(), ".kogen is a symbolic link") {
		t.Fatalf("error does not name .kogen: %v", e)
	}
	if got, err := os.Readlink(link); err != nil || got != outside {
		t.Fatalf("symlink %q %v", got, err)
	}
	if entries, err := os.ReadDir(outside); err != nil || len(entries) != 1 || entries[0].Name() != "keep.txt" {
		t.Fatalf("outside directory changed: %v %v", entries, err)
	}
	if g.head() != head || g.dirtyPaths() != status {
		t.Fatalf("repository changed: %q -> %q", status, g.dirtyPaths())
	}
}
