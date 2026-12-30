package setup

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-coordinator/record"
	"github.com/KogenAI/kogen-executor/agent"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-loop/tools"
	"github.com/KogenAI/kogen-verification/verify"
)

// ---- Init: `kogen init` (SET-1..5, SET-10..13) ----

const (
	initCommandTimeout  = 10 * time.Minute
	initVerifyBudget    = 30 * time.Minute
	initIgnore          = ".kogen/local/"
	initRunsIgnore      = ".kogen/runs/"
	initStepsReadmePath = "features/steps/README.md"
	initStepsReadme     = "Cucumber step definitions for Kogen acceptance scenarios.\n"
	initNextAcceptance  = "Next: set commands.acceptance in .kogen/project.yaml"
	initNextChecks      = "Next: add the project's checks to commands.checks in .kogen/project.yaml"
	initNpmPlaceholder  = `echo "Error: no test specified" && exit 1`
	initMaxSetup        = 20
	initMaxFix          = 10
	initMaxChecks       = 20
	initMaxProtect      = 50
	initMaxCommand      = 2000
)

// A check name is at most initCheckNameMax characters; a refusal shows its
// first initCheckNameShown.
const (
	initCheckNameMax   = 64
	initCheckNameShown = 20
)

// initCommandShown is how many characters of an over-long command a refusal shows.
const initCommandShown = 40

var (
	initExecTimeout        = initCommandTimeout
	initVerifyLimit        = initVerifyBudget
	initInstructionFiles   = []string{"AGENTS.md", "CLAUDE.md", "GEMINI.md", ".cursorrules", ".cursor/rules", ".github/copilot-instructions.md"}
	initSources            = []string{"README.md", "mix.exs", "package.json", "Makefile", ".tool-versions", ".gitlab-ci.yml"}
	initManifestNames      = []string{"mix.exs", "package.json", "mix.lock", "package-lock.json", "npm-shrinkwrap.json", "go.mod", "go.sum"}
	initWorkflowRE         = regexp.MustCompile(`^\.github/workflows/[^/]+\.ya?ml$`)
	initCheckNameRE        = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	initSetupPartsRE       = regexp.MustCompile(`;|&&|\|\||\n`)
	initCommandPartsRE     = regexp.MustCompile(`;|&&|\|\||\||\n`)
	initNpmScriptRE        = regexp.MustCompile(`\bnpm\s+(?:run\s+)?([a-zA-Z0-9:_-]+)\b`)
	initTerminatedRE       = regexp.MustCompile(`Terminated(?:: 15)?$`)
	initPermissionDeniedRE = regexp.MustCompile(`(\S+): Permission denied\s*$`)
	initNotFoundRE         = regexp.MustCompile(`(\S+): (?:command )?not found\s*$`)
	initNoTestsRE          = regexp.MustCompile(`(?m)(?:^\?[\t ]+\S+[\t ]+\[no test files\][\t ]*$|\b0 tests, 0 failures\b|\bRan 0 tests\b|\bNo tests found\b|\b0 passing\b|\b0 runs, 0 assertions\b|\b0 examples, 0 failures\b|\brunning 0 tests\b|^ok[\t ]+\S.*\[no tests to run\][\t ]*$)`)
	initPositiveTestsRE    = regexp.MustCompile(`(?m)(?:\b0*[1-9][0-9]* (?:tests?|examples?|runs?)\b|\b0*[1-9][0-9]* passing\b|^PASS(?:[\t ]|$))`)
	initGoOkLineRE         = regexp.MustCompile(`^ok[\t ]+\S`)
	initGoNoTestsToRunRE   = regexp.MustCompile(`\[no tests to run\][\t ]*$`)
	initMixTaskRE          = regexp.MustCompile(`\bmix\s+([a-z][a-z0-9_.-]*)\b`)
)

// InitInput is what Init needs besides the session.
type InitInput struct {
	// Client sends the one setup request to the shaping model.
	Client *provider.Client
	// Tools are Kogen's own Node, Quint and Cucumber, given to every command Init runs
	// (KOGEN_NODE, KOGEN_QUINT, KOGEN_CUCUMBER).
	Tools verify.Tools
	// Home is the home directory holding ~/.kogen/credentials; "" means $HOME of the session.
	Home string
	// KogenVersion is written to run_start.kogen_version in the run record.
	KogenVersion string
	Model        string
}

// Init is `kogen init` in the Git repository containing the session's working directory
// (SET-1..5, SET-10..13): detect the project's commands, ask the shaping model once, keep
// what passes on a copy of the committed tree, add the Cucumber bridge when there is no
// runner, and commit the configuration. It prints the result lines to s.Stdout and progress
// lines to s.Stderr. exit is 0, or the exit code of err (a *sys.Error's Exit, an
// *sys.Interrupted's signal code, 70 for an internal failure); the caller prints err.
func Init(ctx context.Context, s *sys.Session, in InitInput) (exit int, err error) {
	if err := initRun(ctx, s, in); err != nil {
		return initExit(err), err
	}
	return 0, nil
}

func initExit(err error) int {
	var interrupted *sys.Interrupted
	if errors.As(err, &interrupted) {
		return interrupted.ExitCode()
	}
	if e, ok := sys.AsError(err); ok {
		return e.Exit
	}
	return 70
}

func initRun(ctx context.Context, s *sys.Session, in InitInput) error {
	if err := initValidateModel(in.Model); err != nil {
		return err
	}
	repo, err := git.Open(s.Cwd, s.Env)
	if err != nil {
		return err
	}
	root := repo.Dir
	if _, err := repo.RequireIdentity(); err != nil {
		return err
	}
	in.Tools = initResolveTools(s, in)
	head := repo.Head()
	if head != "" {
		if _, ok := repo.Show(head, project.ConfigPath); ok {
			if in.Model != "" {
				return sys.Fail("environment", "already_initialized", "Kogen is already initialized in "+root+"; edit "+project.ModelsPath+" to change the model.", 3)
			}
			cfg, err := project.LoadConfig(root)
			if err != nil {
				return err
			}
			s.Puts("Kogen is already initialized in " + root)
			if err := initAcceptedNotes(s, repo, cfg, in.Tools); err != nil {
				return err
			}
			initNextLines(s, cfg)
			return nil
		}
	}
	// Check a pending recovery before parsing or recreating any of its output.
	// In particular, a deleted config must not turn a retry into a fresh Init.
	if _, err := os.Lstat(filepath.Join(root, initRecoveryPath)); err == nil {
		paths := []string{project.ConfigPath, project.ModelsPath, ".gitignore", initStepsReadmePath}
		dirty, err := repo.ChangedPaths(paths...)
		if err != nil {
			return err
		}
		if err := initRequireRecovery(root, dirty); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	modelsExist := false
	if _, err := os.Stat(filepath.Join(root, project.ModelsPath)); err == nil {
		modelsExist = true
		if _, err := project.LoadModels(root); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if _, err := os.Stat(filepath.Join(root, project.ConfigPath)); err == nil {
		if _, err := project.LoadConfig(root); err != nil {
			return err
		}
	}
	if modelsExist && in.Model != "" {
		return sys.Fail("environment", "already_initialized", "--model cannot change the existing "+project.ModelsPath+"; edit that file or rerun kogen init without --model.", 3)
	}
	writes := []string{project.ConfigPath, ".gitignore"}
	if !modelsExist {
		writes = append(writes, project.ModelsPath)
	}
	if err := initRefuseSymlinks(root, writes); err != nil {
		return err
	}
	paths := []string{project.ConfigPath, project.ModelsPath, ".gitignore", initStepsReadmePath}
	dirty, err := repo.ChangedPaths(paths...)
	if err != nil {
		return err
	}
	var uncommitted []string
	if head == "" {
		all, err := repo.ChangedPaths()
		if err != nil {
			return err
		}
		if i := slices.Index(all, ".gitignore"); i >= 0 {
			all = slices.Delete(all, i, i+1)
		}
		uncommitted = all
	}
	configDirty := slices.Contains(dirty, project.ConfigPath)
	if configDirty {
		if st, err := os.Stat(filepath.Join(root, project.ConfigPath)); err == nil && st.Mode().IsRegular() {
			if err := initRequireRecovery(root, dirty); err != nil {
				return err
			}
			return initCommitLeftover(s, repo, root, head, dirty, in.Tools)
		}
	}
	if head != "" {
		var named []string
		for _, p := range paths {
			if slices.Contains(dirty, p) {
				named = append(named, p)
			}
		}
		if len(named) > 0 {
			verb := "has"
			if len(named) > 1 {
				verb = "have"
			}
			return sys.Fail("environment", "dirty_tree", strings.Join(named, ", ")+" "+verb+" uncommitted changes; commit, stash or discard them first", 5)
		}
	}
	switch {
	case head == "" && len(uncommitted) > 0:
		return sys.Fail("environment", "no_commits",
			fmt.Sprintf("%d file(s) are not committed yet (%s); commit them first (git add -A && git commit -m \"Initial commit\"), then run kogen init", len(uncommitted), initPathList(uncommitted)), 3)
	case head == "":
		modelsContent := project.ModelsTemplate()
		if in.Model != "" || s.Getenv("KOGEN_INIT_ROUTE") != "" {
			home := in.Home
			if home == "" {
				home = s.Getenv("HOME")
			}
			route, _, _, routeErr := initSelectRouteTimed(s, home, in.Model)
			if routeErr != nil {
				return routeErr
			}
			modelsContent = initRenderModels(route)
		}
		var res initResult
		scratch := sys.TmpPath("kogen-init-empty")
		if err := os.MkdirAll(scratch, 0o755); err != nil {
			return err
		}
		defer os.RemoveAll(scratch)
		if err := initAddBridge(ctx, s, in, root, scratch, &res); err != nil {
			return err
		}
		cfg := &project.Config{Acceptance: res.acceptance}
		files := map[string]string{project.ModelsPath: modelsContent}
		commitPaths := []string{project.ConfigPath, project.ModelsPath, ".gitignore"}
		if res.bridgeFile {
			files[initStepsReadmePath] = initStepsReadme
			commitPaths = append(commitPaths, initStepsReadmePath)
		}
		if err := initWriteFiles(repo, root, "", project.RenderConfig(cfg), files); err != nil {
			return err
		}
		sha, err := initCommit(s, repo, commitPaths, "")
		if err != nil {
			return err
		}
		s.Puts("Initialized Kogen in " + root)
		s.Puts("Acceptance: " + res.how)
		s.Puts("Commit: " + sha + " Initial commit (the first commit of this repository)")
		s.Puts(initNextChecks)
		return nil
	}
	return initConfigure(ctx, s, in, repo, root, head, modelsExist)
}

// initCommitLeftover is SET-3: a configuration a failed init commit left behind is committed
// as it is.
func initCommitLeftover(s *sys.Session, repo *git.Repo, root, head string, dirty []string, tools verify.Tools) error {
	cfg, err := project.LoadConfig(root)
	if err != nil {
		return err
	}
	if cfg.Acceptance == nil || cfg.Acceptance.Run == "" || cfg.Acceptance.StepsDir == "" {
		return initAcceptanceError("leftover configuration lacks an acceptance runner; discard the uncommitted setup files that git status shows, delete "+initRecoveryPath+" if present, then rerun kogen init.", "")
	}
	if _, err := project.LoadModels(root); err != nil {
		return err
	}
	paths := dirty
	sha, err := initCommit(s, repo, paths, head)
	if err != nil {
		return err
	}
	s.Puts("Initialized Kogen in " + root)
	s.Puts("Commit: " + sha + " Add Kogen configuration")
	if err := initAcceptedNotes(s, repo, cfg, tools); err != nil {
		return err
	}
	initNextLines(s, cfg)
	return nil
}

// initAcceptedNotes prints what an accepted configuration gets wrong or leaves out: bootstrap
// setup commands, checks that cannot fail, then detected checks no configured check runs.
// Detection reads the committed tree, so the leftover path calls it after its commit.
func initAcceptedNotes(s *sys.Session, repo *git.Repo, cfg *project.Config, tools verify.Tools) error {
	for _, command := range cfg.Setup {
		if initMachinePrerequisite(command) || initPublishesOrDeploys(command) {
			s.Puts("Note: setup command (" + command + ") looks like a one-time machine bootstrap")
		}
	}
	for _, c := range cfg.Checks {
		reason := ""
		if initRunsNothing(c.Run, true) {
			reason = "runs nothing"
		} else if initMasksFailure(c.Run) {
			reason = "masks its failure"
		}
		if reason != "" {
			s.Puts("Note: check " + c.Name + " (" + c.Run + ") cannot fail: " + reason)
		}
	}
	tracked, manifests, err := initTrackedManifests(repo, repo.Head())
	if err != nil {
		return err
	}
	configured := map[string]bool{}
	for _, c := range cfg.Checks {
		configured[initCommandKey(c.Run)] = true
	}
	detected := project.Detect(manifests, tracked)
	spec := initDiscoverSpec(repo, repo.Head(), tracked, manifests)
	if paths := spec.paths(); len(paths) > 0 {
		s.Puts("Spec: " + strings.Join(paths, ", "))
	}
	if len(spec.replay) > 0 {
		s.Puts("Spec replay: " + strings.Join(spec.replay, "; "))
	}
	spec.notes(s, initQuintAvailable(tools))
	for _, d := range append(detected.Checks, spec.checks(true, detected.Checks)...) {
		if !configured[initCommandKey(d.Run)] {
			s.Puts("Note: detected check " + d.Name + " (" + d.Run + ") is not in the configured checks")
		}
	}
	return nil
}

// initTrackedManifests lists the paths tracked at HEAD and reads the manifests among them,
// keyed by their full path: the inputs of project detection.
func initTrackedManifests(repo *git.Repo, head string) ([]string, map[string]string, error) {
	listing, err := repo.OK("ls-tree", "-r", "-z", "--name-only", "HEAD")
	if err != nil {
		return nil, nil, err
	}
	var tracked []string
	for _, p := range strings.Split(listing, "\x00") {
		if p != "" {
			tracked = append(tracked, p)
		}
	}
	manifests := map[string]string{}
	for _, p := range tracked {
		if slices.Contains(initManifestNames, path.Base(p)) {
			if text, ok := repo.Show(head, p); ok {
				manifests[p] = text
			}
		}
	}
	return tracked, manifests, nil
}

func initConfigure(ctx context.Context, s *sys.Session, in InitInput, repo *git.Repo, root, head string, modelsExist bool) (retErr error) {
	home := in.Home
	if home == "" {
		home = s.Getenv("HOME")
	}
	route, waited, waitMS, err := initSelectRouteTimed(s, home, in.Model)
	if err != nil {
		return err
	}
	if err := s.Err(); err != nil {
		return err
	}
	tracked, manifests, err := initTrackedManifests(repo, head)
	if err != nil {
		return err
	}
	detected := project.Detect(manifests, tracked)
	spec := initDiscoverSpec(repo, head, tracked, manifests)
	if err := initPreflightAcceptance(ctx, s, in.Tools, root, detected.Runner, spec.bindings); err != nil {
		return err
	}
	if err := initEnsureExclude(repo, initIgnore); err != nil {
		return err
	}
	runID := make([]byte, 4)
	if _, err := rand.Read(runID); err != nil {
		return err
	}
	run := hex.EncodeToString(runID)
	var created []string
	for _, dir := range []string{".kogen", ".kogen/local", ".kogen/local/records"} {
		p := filepath.Join(root, filepath.FromSlash(dir))
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			created = append(created, p)
		}
	}
	rec, _ := record.Open(root, record.Options{
		Command:      "init",
		Root:         root,
		Run:          run,
		KogenVersion: in.KogenVersion,
		HEAD:         head,
		Lineup:       map[string]record.LineupEntry{"init": initLineupEntry(route)},
	})
	stage := "detect"
	defer func() {
		var interrupted *sys.Interrupted
		if errors.As(retErr, &interrupted) {
			_ = rec.Close(record.Outcome{Outcome: "failed", ErrorClass: initErrorClass(retErr), FailedStage: stage})
			recDir := filepath.Join(root, ".kogen", "local", "records")
			_ = os.Remove(filepath.Join(recDir, run+".ndjson"))
			_ = os.RemoveAll(filepath.Join(recDir, run))
			for i := len(created) - 1; i >= 0; i-- {
				_ = os.Remove(created[i])
			}
			return
		}
		if retErr == nil {
			_ = rec.Close(record.Outcome{Outcome: "ok"})
			return
		}
		_ = rec.Close(record.Outcome{
			Outcome:     "failed",
			ErrorClass:  initErrorClass(retErr),
			FailedStage: stage,
			FirstError:  initOneLine(retErr.Error()),
		})
	}()
	if waited {
		_ = rec.Event("detect", "wait", map[string]any{
			"kind":    "person",
			"wall_ms": waitMS,
		})
	}
	s.Progress("kogen: detecting the project's commands")
	sources := map[string]string{}
	for _, p := range tracked {
		if slices.Contains(initSources, p) || initWorkflowRE.MatchString(p) {
			if text, ok := repo.Show(head, p); ok {
				sources[p] = text
			}
		}
	}
	quintAvailable := initQuintAvailable(in.Tools)
	detected.Checks = append(detected.Checks, spec.checks(quintAvailable, detected.Checks)...)
	stage = "ask"
	proposed, err := initAsk(ctx, s, in, rec, route, home, root, repo, head, detected, tracked, sources, manifests)
	if err != nil {
		return err
	}
	stage = "verify"
	clone := sys.TmpPath("kogen-init")
	defer os.RemoveAll(clone)
	if err := initCommittedCopy(s, repo, root, clone, tracked); err != nil {
		return err
	}
	candidates := initMerge(detected, proposed)
	res, err := initVerify(ctx, s, in, rec, repo, clone, tracked, candidates, detected.Runner, spec.bindings)
	if err != nil {
		return err
	}
	os.RemoveAll(clone)
	res.setup, res.checks = initSelectOverlap(res.setup, res.checks, detected.Setup, manifests, tracked)
	res.filterProtect(candidates.Protect, manifests)

	stage = "write"
	if res.acceptance == nil || res.acceptance.Run == "" || res.acceptance.StepsDir == "" {
		return initAcceptanceError("acceptance runner was not configured; install Kogen or set KOGEN_CUCUMBER, then rerun kogen init", "")
	}
	cfg := &project.Config{Setup: res.setup, Fix: res.fix, Checks: res.checks, Protect: res.protect, Acceptance: res.acceptance}
	files := map[string]string{}
	if !modelsExist {
		files[project.ModelsPath] = initRenderModels(route)
	}
	if res.bridgeFile {
		files[initStepsReadmePath] = initStepsReadme
	}
	paths := []string{project.ConfigPath, project.ModelsPath, ".gitignore"}
	if res.bridgeFile {
		paths = append(paths, initStepsReadmePath)
	}
	saved, err := initSnapshot(root, paths)
	if err != nil {
		return err
	}
	if err := initWriteFiles(repo, root, head, project.RenderConfig(cfg), files); err != nil {
		if restoreErr := initRestore(root, saved); restoreErr != nil {
			return fmt.Errorf("%w; restoring files: %v", err, restoreErr)
		}
		return err
	}
	written, err := project.LoadConfig(root)
	if err != nil {
		err = fmt.Errorf("loading written configuration %s (verified setup commands %q, fix commands %q, checks %v): %w", project.ConfigPath, cfg.Setup, cfg.Fix, cfg.Checks, err)
	} else {
		err = initCompareConfig(cfg, written)
	}
	if err != nil {
		if restoreErr := initRestore(root, saved); restoreErr != nil {
			return fmt.Errorf("%w; restoring files: %v", err, restoreErr)
		}
		return err
	}
	s.Puts("Initialized Kogen in " + root)
	setup := "none"
	if len(res.setup) > 0 {
		setup = strings.Join(res.setup, "; ")
	}
	s.Puts("Setup: " + setup)
	s.Puts("Fix: " + initList(res.fix))
	var checks string
	switch {
	case len(res.checks) > 0:
		names := make([]string, len(res.checks))
		for i, c := range res.checks {
			names[i] = c.Name
		}
		checks = strings.Join(names, ", ")
	case len(res.leftOut) == 0:
		checks = "none found"
	default:
		checks = "none passed"
	}
	s.Puts("Checks: " + checks)
	byName := map[string]project.Check{}
	for _, c := range proposed.Checks {
		byName[c.Name] = c
	}
	for _, c := range detected.Checks {
		if p, ok := byName[c.Name]; ok && c.Run != p.Run {
			s.Puts("Replaced: " + c.Name + " (" + c.Run + ") with (" + p.Run + ")")
		}
	}
	for _, drop := range res.drops {
		s.Puts(drop)
	}
	s.Puts("Protect: " + initList(res.protect))
	if len(res.leftOut) > 0 {
		s.Puts("Left out: " + strings.Join(res.leftOut, "; "))
	}
	if paths := spec.paths(); len(paths) > 0 {
		s.Puts("Spec: " + strings.Join(paths, ", "))
	}
	if len(spec.replay) > 0 {
		s.Puts("Spec replay: " + strings.Join(spec.replay, "; "))
	}
	spec.notes(s, quintAvailable)
	s.Puts("Acceptance: " + res.how)
	var found []string
	for _, f := range initInstructionFiles {
		if slices.ContainsFunc(tracked, func(p string) bool { return p == f || strings.HasPrefix(p, f+"/") }) {
			found = append(found, f)
		}
	}
	if len(found) > 0 {
		s.Puts("Note: Kogen gives its models README.md only; it does not read " + strings.Join(found, ", "))
	}
	stage = "commit"
	sha, err := initCommit(s, repo, paths, head)
	if err != nil {
		return err
	}
	s.Puts("Commit: " + sha + " Add Kogen configuration")
	initNextLines(s, written)
	return nil
}

func initEnsureExclude(repo *git.Repo, line string) error {
	gitDir, err := repo.GitDir()
	if err != nil {
		return err
	}
	excludePath := filepath.Join(gitDir, "info", "exclude")
	existing := initRead(excludePath)
	updated := initWithLine(existing, line)
	if updated == existing {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(excludePath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(excludePath, []byte(updated), 0o644)
}

func initLineupEntry(route initRoute) record.LineupEntry {
	role := route.models()["shape"]
	tool := role.Provider
	if role.Executor != "" {
		tool = role.Executor
	}
	return record.LineupEntry{
		Tool:   tool,
		Model:  role.Model,
		Effort: role.Effort,
	}
}

func initErrorClass(err error) string {
	if se, ok := sys.AsError(err); ok {
		return se.Class
	}
	var interrupted *sys.Interrupted
	if errors.As(err, &interrupted) {
		return "interrupted"
	}
	return "internal"
}

func initOneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// initList renders kept entries for the summary, "none" when there are none.
func initList(entries []string) string {
	if len(entries) == 0 {
		return "none"
	}
	return strings.Join(entries, "; ")
}

func initNextLines(s *sys.Session, cfg *project.Config) {
	if cfg.Acceptance == nil || cfg.Acceptance.Run == "" || cfg.Acceptance.StepsDir == "" {
		s.Puts(initNextAcceptance)
	}
	if len(cfg.Checks) == 0 {
		s.Puts(initNextChecks)
	}
}

// ---- SET-11: one request to the shaping model ----

func initAsk(ctx context.Context, s *sys.Session, in InitInput, rec *record.Writer, route initRoute, home, root string, repo *git.Repo, head string, detected project.Detected, tracked []string, sources, manifests map[string]string) (InitProposal, error) {
	role := route.models()["shape"]
	s.Progress(fmt.Sprintf("kogen: asking %s/%s about the project's commands", role.Model, role.Effort))
	t0 := time.Now()

	var ci []string
	for _, p := range tracked {
		if initWorkflowRE.MatchString(p) {
			ci = append(ci, p)
		}
	}
	var source strings.Builder
	for _, p := range append(slices.Clone(initSources), ci...) {
		if text, ok := sources[p]; ok {
			source.WriteString("\n## File " + p + "\n\n```\n" + tools.Cut(text) + "\n```\n")
		}
	}
	input := []any{map[string]any{
		"role": "user",
		"content": "# Detected\n\n" + initDetectedJSON(detected) +
			"\n\n# Tracked files\n\n" + tools.Cut(strings.Join(tracked, "\n")) + "\n" + source.String(),
	}}
	// The environment initExec gives every verification command.
	env := slices.Clone(s.Env)
	if env == nil {
		env = []string{}
	}
	for _, tool := range []struct{ name, path string }{{"KOGEN_NODE", in.Tools.Node}, {"KOGEN_QUINT", in.Tools.Quint}, {"KOGEN_CUCUMBER", in.Tools.Cucumber}} {
		if tool.path != "" {
			env = append(env, tool.name+"="+tool.path)
		}
	}
	ctxInfo := InitContext{Root: root, Tracked: tracked, Contents: manifests, DetectedChecks: detected.Checks, Env: env}
	var proposal InitProposal
	var usageLine string
	var err error
	if role.External() {
		var rounds []executor.Usage
		proposal, rounds, err = initExternalConverse(ctx, s, rec, home, role, input, ctxInfo)
		usageLine = initExternalUsageLine(rounds)
	} else {
		var usage provider.Usage
		// The provider client reads credentials from the session HOME. Honor InitInput.Home
		// for the request as well as route selection, without changing the caller's session.
		requestSession := sys.NewWith(append(slices.Clone(s.Env), "HOME="+home), s.Cwd)
		requestSession.Stdout, requestSession.Stderr = s.Stdout, s.Stderr
		requestCtx, cancel := context.WithCancel(ctx)
		stop := context.AfterFunc(s.Context(), cancel)
		proposal, usage, err = initConverse(requestCtx, requestSession, in, rec, provider.Role{Provider: role.Provider, Model: role.Model, Effort: role.Effort}, input, ctxInfo, repo, head)
		stop()
		cancel()
		if interrupted := s.Err(); interrupted != nil {
			return InitProposal{}, interrupted
		}
		usageLine = usage.Line()
	}
	if err != nil {
		if e, ok := sys.AsError(err); !ok || e.Class != "provider" || (e.Reason != "init_invalid" && e.Reason != "executor_failed") {
			return InitProposal{}, err
		}
	}
	s.Progress(fmt.Sprintf("kogen: init %s/%s %s wall_ms=%d", role.Model, role.Effort, usageLine, time.Since(t0).Milliseconds()))
	if err != nil {
		return InitProposal{}, err
	}
	return proposal, nil
}

// initDetectedJSON is the detection result as the model reads it: the compact JSON object
// with its keys in the order the Elixir Kogen has always written them.
func initDetectedJSON(d project.Detected) string {
	list := func(ss []string) string {
		parts := make([]string, len(ss))
		for i, x := range ss {
			parts[i] = initJSONString(x)
		}
		return "[" + strings.Join(parts, ",") + "]"
	}
	checks := make([]string, len(d.Checks))
	for i, c := range d.Checks {
		checks[i] = `{"name":` + initJSONString(c.Name) + `,"run":` + initJSONString(c.Run) + `}`
	}
	return `{"setup":` + list(d.Setup) + `,"protect":` + list(d.Protect) + `,"fix":` + list(d.Fix) + `,"checks":[` + strings.Join(checks, ",") + `]}`
}

const initHex = "0123456789ABCDEF"

// initJSONString is a JSON string escaped only for quote, backslash and control characters.
func initJSONString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case r == utf8.RuneError && size == 1:
			b.WriteString("�")
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\f':
			b.WriteString(`\f`)
		case r < 0x20:
			b.WriteString(`\u00` + string(initHex[r>>4]) + string(initHex[r&15]))
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	b.WriteByte('"')
	return b.String()
}

// initInvalidMaxLines is how many problems the refusal lists; the rest are counted.
const initInvalidMaxLines = 5

// initInvalidError is the refusal when the model's last answer was not a valid configuration.
// Its lines are the problems of that answer, at most initInvalidMaxLines and then a count of
// the rest; no problems means the answer carried no usable call.
func initInvalidError(problems []string) *sys.Error {
	e := sys.Fail("provider", "init_invalid", "the model did not return a valid configuration; nothing was written", 4)
	if len(problems) == 0 {
		e.Lines = []string{"the last answer did not call submit_configuration"}
		return e
	}
	if len(problems) > initInvalidMaxLines {
		more := len(problems) - initInvalidMaxLines
		noun := " more problems"
		if more == 1 {
			noun = " more problem"
		}
		e.Lines = append(slices.Clone(problems[:initInvalidMaxLines]), "and "+strconv.Itoa(more)+noun)
		return e
	}
	e.Lines = slices.Clone(problems)
	return e
}

// initReadTrackedFile returns the committed bytes of a tracked relative path at HEAD, or an
// error: string when the path is empty, absolute, escaping, or not tracked at HEAD.
func initReadTrackedFile(repo *git.Repo, head string, tracked []string, rawPath string) string {
	if rawPath == "" {
		return "error: path is required"
	}
	if strings.ContainsRune(rawPath, 0) {
		return "error: invalid path"
	}
	if strings.HasPrefix(rawPath, "/") || filepath.IsAbs(rawPath) {
		return "error: path must be relative to the repository root"
	}
	clean := path.Clean(rawPath)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "error: path escapes repository root"
	}
	if !slices.Contains(tracked, clean) {
		return "error: file is not tracked at HEAD: " + rawPath
	}
	text, ok := repo.Show(head, clean)
	if !ok {
		return "error: could not read committed file at HEAD: " + clean
	}
	return text
}

// initConverse asks, answers read_file calls against committed tracked files at HEAD, and asks
// once more with the correction when the answer is missing or invalid; a second failure ends
// init (provider/init_invalid).
func initConverse(ctx context.Context, s *sys.Session, in InitInput, rec *record.Writer, role provider.Role, input []any, vctx InitContext, repo *git.Repo, head string) (InitProposal, provider.Usage, error) {
	var usage provider.Usage
	defs := agent.AsAny(InitToolDefinitions(SubmitConfigurationTool, tools.ReadFileTool))
	// The setup conversation has no records of its own; its cache identity lives as long as it.
	cacheID := newCacheID()
	invalidAttempts := 0
	round := 0
	for {
		round++
		turnStart := time.Now()
		resp, err := in.Client.Respond(ctx, s, conversationRequest(provider.Request{
			Role: role, Instructions: InitInstructions(), Input: input, Tools: defs,
		}, cacheID), nil)
		if err != nil {
			return InitProposal{}, usage, err
		}
		if rec != nil {
			_ = rec.Event("ask", "model_turn", map[string]any{
				"role":    "init",
				"round":   round,
				"model":   role.Model,
				"effort":  role.Effort,
				"wall_ms": time.Since(turnStart).Milliseconds(),
				"usage": map[string]any{
					"input":     resp.Usage.Input,
					"cached":    resp.Usage.Cached,
					"write":     0,
					"output":    resp.Usage.Output,
					"reasoning": resp.Usage.Reasoning,
				},
			})
		}
		usage = usage.Add(resp.Usage)
		calls := tools.Calls(resp.Items)
		var submitCall *tools.Call
		hasReadFile := false
		for _, c := range calls {
			if c.Name == SubmitConfigurationTool && submitCall == nil {
				c := c
				submitCall = &c
			} else if c.Name == tools.ReadFileTool {
				hasReadFile = true
			}
		}
		if submitCall != nil {
			proposal, problems := Validate(submitCall.Args(), vctx)
			if len(problems) == 0 {
				return proposal, usage, nil
			}
			invalidAttempts++
			if invalidAttempts == 2 {
				return InitProposal{}, usage, initInvalidError(problems)
			}
			input = append(slices.Clone(input), tools.Replay(resp.Items)...)
			for _, c := range calls {
				switch c.Name {
				case SubmitConfigurationTool:
					input = append(input, toolOutput(c, "invalid: "+strings.Join(problems, "; ")))
				case tools.ReadFileTool:
					rawPath, _ := c.Args()["path"].(string)
					input = append(input, toolOutput(c, initReadTrackedFile(repo, head, vctx.Tracked, rawPath)))
				default:
					input = append(input, toolOutput(c, "error: unknown tool: "+c.Name))
				}
			}
			continue
		}
		if hasReadFile {
			input = append(slices.Clone(input), tools.Replay(resp.Items)...)
			for _, c := range calls {
				if c.Name == tools.ReadFileTool {
					rawPath, _ := c.Args()["path"].(string)
					input = append(input, toolOutput(c, initReadTrackedFile(repo, head, vctx.Tracked, rawPath)))
				} else {
					input = append(input, toolOutput(c, "error: unknown tool: "+c.Name))
				}
			}
			continue
		}
		invalidAttempts++
		if invalidAttempts == 2 {
			return InitProposal{}, usage, initInvalidError(nil)
		}
		input = append(slices.Clone(input), tools.Replay(resp.Items)...)
		for _, c := range calls {
			input = append(input, toolOutput(c, "error: unknown tool: "+c.Name))
		}
		input = append(input, map[string]any{"role": "user", "content": "Answer by calling submit_configuration."})
	}
}

// InitProposal is what the shaping model proposes, or the detected and proposed commands
// merged (SET-11).
type InitProposal struct {
	Setup, Fix []string
	Checks     []project.Check
	Protect    []string
}

// InitContext is what Validate checks a proposal against: the tracked paths, the committed
// text of the manifests (mix.exs, package.json, lockfiles, go.mod, go.sum; absent paths have
// no entry) and the checks Detect found.
type InitContext struct {
	Root           string
	Tracked        []string
	Contents       map[string]string
	DetectedChecks []project.Check
	// Env is the environment the verification commands run in, as NAME=value entries. Nil
	// means it is not known, and Validate then does not refuse unset variables.
	Env []string
}

// initGitRemoteNames lists names only; it does not inspect remote destinations.
func initGitRemoteNames(root string) map[string]bool {
	names := make(map[string]bool)
	if root == "" {
		return names
	}
	cmd := exec.Command("git", "remote")
	cmd.Dir = root
	output, err := cmd.Output()
	if err == nil {
		for _, name := range strings.Fields(string(output)) {
			names[name] = true
		}
	}
	return names
}

// Validate checks the arguments of a submit_configuration call (SET-11). It returns the
// proposal, or the problems that go back to the model.
func Validate(args map[string]any, ctx InitContext) (InitProposal, []string) {
	var problems []string
	list := func(key string) []string {
		out, problem := initStrings(args, key)
		if problem != "" {
			problems = append(problems, problem)
		}
		return out
	}
	for _, limit := range []struct {
		key string
		max int
	}{{"setup", initMaxSetup}, {"fix", initMaxFix}, {"checks", initMaxChecks}, {"protect", initMaxProtect}} {
		n := 0
		switch entries := args[limit.key].(type) {
		case []any:
			n = len(entries)
		case []string:
			if limit.key != "checks" {
				n = len(entries)
			}
		case []map[string]any:
			if limit.key == "checks" {
				n = len(entries)
			}
		}
		if n > limit.max {
			problems = append(problems, fmt.Sprintf("%s has %d entries; at most %d are allowed; keep the ones the project needs", limit.key, n, limit.max))
		}
	}
	validateSyntax := func(list, command string) {
		if initCommandTooLong(command) {
			return
		}
		cmd := exec.Command("sh", "-n", "-c", command)
		cmd.Env = []string{}
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		err := cmd.Run()
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			if _, secret := initCredentialLiteral(command); !secret {
				line, _, _ := strings.Cut(stderr.String(), "\n")
				problems = append(problems, list+" command "+command+" is not valid shell syntax: "+line)
			}
		}
	}
	for _, kind := range []string{"setup", "fix"} {
		switch entries := args[kind].(type) {
		case []string:
			for _, command := range entries {
				validateSyntax(kind, command)
			}
		case []any:
			for _, entry := range entries {
				if command, ok := entry.(string); ok {
					validateSyntax(kind, command)
				}
			}
		}
	}
	var rawChecks []any
	switch entries := args["checks"].(type) {
	case []any:
		rawChecks = entries
	case []map[string]any:
		for _, entry := range entries {
			rawChecks = append(rawChecks, entry)
		}
	}
	for _, entry := range rawChecks {
		if check, ok := entry.(map[string]any); ok {
			if command, ok := check["run"].(string); ok {
				validateSyntax("check", command)
			}
		}
	}
	setup, fix, rawProtect := list("setup"), list("fix"), list("protect")
	var protect []string
	for _, input := range rawProtect {
		if slices.Contains(strings.Split(input, "/"), "..") {
			problems = append(problems, "protect path "+input+" leaves the project folder")
			continue
		}
		p := initNormalizeProtect(input)
		if filepath.IsAbs(p) {
			rel, err := filepath.Rel(ctx.Root, p)
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				problems = append(problems, "protect path "+input+" leaves the project folder")
				continue
			}
			p = filepath.ToSlash(rel)
		}
		if slices.Contains(protect, p) {
			continue
		}
		protect = append(protect, p)
		if !slices.Contains(ctx.Tracked, p) {
			problems = append(problems, "protect path "+p+" is not a tracked file")
		}
	}
	checks, checkProblems := initChecks(args)
	problems = append(problems, checkProblems...)

	proposed := map[string]bool{}
	for _, c := range checks {
		proposed[c.Name] = true
		if initCommandTooLong(c.Run) {
			problems = append(problems, initCommandLengthProblem("check "+c.Name, c.Run))
			continue
		}
		if redacted, found := initCredentialLiteral(c.Run); found {
			problems = append(problems, "check command "+redacted+" contains a credential literal; read it from the environment instead")
			continue
		}
		if strings.ContainsFunc(c.Run, initControlNotTab) {
			problems = append(problems, fmt.Sprintf("check %s command %q contains a control character; put one command per entry", c.Name, c.Run))
			if initInstallsDependencies(c.Run) {
				problems = append(problems, fmt.Sprintf("check %s (%s) installs dependencies; put the install in setup", c.Name, c.Run))
			}
			continue
		}
		if initInstallsDependencies(c.Run) {
			problems = append(problems, fmt.Sprintf("check %s (%s) installs dependencies; put the install in setup", c.Name, c.Run))
		}
		if initNamesRoot(c.Run, ctx.Root) {
			problems = append(problems, fmt.Sprintf("check %s (%s) names the project folder by absolute path; use a relative path", c.Name, c.Run))
		}
		if initLeavesProject(c.Run) {
			problems = append(problems, fmt.Sprintf("check %s (%s) reaches outside the project folder; use a path inside the project", c.Name, c.Run))
		}
		if initChangesRepositoryState(c.Run) {
			problems = append(problems, fmt.Sprintf("check %s (%s) changes the repository state", c.Name, c.Run))
		}
		if initLongRunning(c.Run) {
			problems = append(problems, fmt.Sprintf("check %s (%s) does not exit on its own (watch or server mode); use a command that runs once", c.Name, c.Run))
		}
		if initPublishesOrDeploys(c.Run) {
			problems = append(problems, fmt.Sprintf("check %s (%s) publishes or deploys", c.Name, c.Run))
		}
		if initContactsRemoteHostWithRemotes(c.Run, initGitRemoteNames(ctx.Root)) {
			problems = append(problems, fmt.Sprintf("check %s (%s) contacts a remote host; checks must not depend on the network", c.Name, c.Run))
		}
		if initRunsNothing(c.Run, false) {
			problems = append(problems, fmt.Sprintf("check %s (%s) runs nothing", c.Name, c.Run))
		} else if initMasksFailure(c.Run) {
			problems = append(problems, fmt.Sprintf("check %s (%s) ignores its own failure", c.Name, c.Run))
		}
		if ctx.Env != nil {
			for _, name := range initUnsetVariables(c.Run, ctx.Env) {
				problems = append(problems, fmt.Sprintf("check %s (%s) references variable %s, which is not set in the init environment; use a literal value or a project path instead", c.Name, c.Run, name))
			}
		}
	}
	var effective []project.Check
	for _, c := range ctx.DetectedChecks {
		if !proposed[c.Name] {
			effective = append(effective, c)
		}
	}
	effective = append(effective, checks...)
	for _, p := range protect {
		if !slices.Contains(ctx.Tracked, p) {
			continue
		}
		text, ok := ctx.Contents[p]
		if reason := initProtectProblem(p, text, ok, effective); reason != "" {
			problems = append(problems, "protect path "+p+" is not eligible: "+reason)
		}
	}
	for i, command := range setup {
		if initCommandTooLong(command) {
			problems = append(problems, initCommandLengthProblem("setup", command))
			continue
		}
		if redacted, found := initCredentialLiteral(command); found {
			problems = append(problems, "setup command "+redacted+" contains a credential literal; read it from the environment instead")
			continue
		}
		prerequisite := (!strings.ContainsFunc(command, initControlNotTab) || strings.Contains(command, "\n")) && initMachinePrerequisite(command)
		if prerequisite {
			problems = append(problems, "setup command "+command+" is a one-time machine prerequisite, not recurring project setup")
		}
		if strings.ContainsFunc(command, initControlNotTab) {
			if prerequisite {
				continue
			}
			problems = append(problems, fmt.Sprintf("setup entry %d command %q contains a control character; put one command per entry", i+1, command))
			continue
		}
		if initRunsNothing(command, true) {
			problems = append(problems, "setup command "+command+" runs nothing")
		}
		if initMasksFailure(command) {
			problems = append(problems, "setup command "+command+" ignores its own failure")
		}
		for _, part := range initSetupPartsRE.Split(command, -1) {
			part = strings.TrimSpace(part)
			if initRunsTests(part) {
				problems = append(problems, "setup command "+part+" runs tests or linting; put it in checks")
			}
		}
		if initNamesRoot(command, ctx.Root) {
			problems = append(problems, "setup command "+command+" names the project folder by absolute path; use a relative path")
		}
		if initLeavesProject(command) {
			problems = append(problems, "setup command "+command+" reaches outside the project folder; use a path inside the project")
		}
		if initChangesRepositoryState(command) {
			problems = append(problems, "setup command "+command+" changes the repository state")
		}
		if initLongRunning(command) {
			problems = append(problems, "setup command "+command+" does not exit on its own (watch or server mode); use a command that runs once")
		}
		if initPublishesOrDeploys(command) {
			problems = append(problems, "setup command "+command+" publishes or deploys")
		}
		if initSubstitutionContactsRemoteHost(command) {
			problems = append(problems, "setup command "+command+" contacts a remote host")
		}
		if ctx.Env != nil {
			for _, name := range initUnsetVariables(command, ctx.Env) {
				problems = append(problems, "setup command "+command+" references variable "+name+", which is not set in the init environment; use a literal value or a project path instead")
			}
		}
	}
	for i, command := range fix {
		if initCommandTooLong(command) {
			problems = append(problems, initCommandLengthProblem("fix", command))
			continue
		}
		if redacted, found := initCredentialLiteral(command); found {
			problems = append(problems, "fix command "+redacted+" contains a credential literal; read it from the environment instead")
			continue
		}
		if strings.ContainsFunc(command, initControlNotTab) {
			problems = append(problems, fmt.Sprintf("fix entry %d command %q contains a control character; put one command per entry", i+1, command))
			continue
		}
		if initInstallsDependencies(command) {
			problems = append(problems, "fix command "+command+" installs dependencies; put the install in setup")
		}
		if initRunsNothing(command, true) {
			problems = append(problems, "fix command "+command+" runs nothing")
		}
		if initMasksFailure(command) {
			problems = append(problems, "fix command "+command+" ignores its own failure")
		}
		for _, part := range initSetupPartsRE.Split(command, -1) {
			part = strings.TrimSpace(part)
			if initRunsTests(part) {
				problems = append(problems, "fix command "+part+" runs tests or linting; put it in checks")
			}
		}
		if initNamesRoot(command, ctx.Root) {
			problems = append(problems, "fix command "+command+" names the project folder by absolute path; use a relative path")
		}
		if initLeavesProject(command) {
			problems = append(problems, "fix command "+command+" reaches outside the project folder; use a path inside the project")
		}
		if initChangesRepositoryState(command) {
			problems = append(problems, "fix command "+command+" changes the repository state")
		}
		if initLongRunning(command) {
			problems = append(problems, "fix command "+command+" does not exit on its own (watch or server mode); use a command that runs once")
		}
		if initPublishesOrDeploys(command) {
			problems = append(problems, "fix command "+command+" publishes or deploys")
		}
		if initContactsRemoteHost(command) {
			problems = append(problems, "fix command "+command+" contacts a remote host")
		}
		if ctx.Env != nil {
			for _, name := range initUnsetVariables(command, ctx.Env) {
				problems = append(problems, "fix command "+command+" references variable "+name+", which is not set in the init environment; use a literal value or a project path instead")
			}
		}
	}
	if len(problems) > 0 {
		return InitProposal{}, problems
	}
	return InitProposal{Setup: setup, Fix: fix, Checks: checks, Protect: protect}, nil
}

var (
	initAssignmentRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
	initTestSuites   = []string{"mix test", "go test", "go vet", "npm test", "npm run test", "npm run lint", "yarn test", "pnpm test", "pytest", "python -m pytest", "cargo test", "cargo clippy", "bundle exec rspec", "rspec", "rake test", "make test", "make lint", "just test", "jest", "vitest", "eslint", "ruff", "tox", "mvn test", "gradle test", "dotnet test", "phpunit"}
)

// initRunsTests reports whether one command part runs tests or linting, also behind
// leading NAME=value assignments and the wrappers npx, bunx, pnpm exec, yarn, env and time.
func initRunsTests(part string) bool {
	words := strings.Fields(part)
	for len(words) > 0 {
		for _, suite := range initTestSuites {
			prefix := strings.Fields(suite)
			if len(words) < len(prefix) || !slices.Equal(words[:len(prefix)], prefix) {
				continue
			}
			if suite == "ruff" && len(words) > 1 && words[1] == "format" {
				continue
			}
			return true
		}
		switch {
		case initAssignmentRE.MatchString(words[0]), slices.Contains([]string{"npx", "bunx", "yarn", "env", "time"}, words[0]):
			words = words[1:]
		case len(words) >= 2 && words[0] == "pnpm" && words[1] == "exec":
			words = words[2:]
		default:
			return false
		}
	}
	return false
}

// initMachinePrerequisite recognizes literal command words without running them.
func initMachinePrerequisite(command string) bool {
	var parts [][]string
	var separators []byte
	var words []string
	var word strings.Builder
	var quote rune
	escaped := false
	flushWord := func() {
		if word.Len() > 0 {
			words = append(words, word.String())
			word.Reset()
		}
	}
	flushPart := func(sep byte) {
		flushWord()
		parts = append(parts, words)
		words = nil
		separators = append(separators, sep)
	}
	for _, r := range command {
		if escaped {
			word.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' && quote != '\'' {
			word.WriteRune(r)
			escaped = true
			continue
		}
		if quote != 0 {
			word.WriteRune(r)
			if r == quote {
				quote = 0
			}
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			word.WriteRune(r)
		} else if r == ';' || r == '&' || r == '|' || r == '\n' {
			flushPart(byte(r))
		} else if unicode.IsSpace(r) {
			flushWord()
		} else {
			word.WriteRune(r)
		}
	}
	flushPart(0)
	for i, w := range parts {
		if len(w) == 0 {
			continue
		}
		if w[0] == "sudo" {
			return true
		}
		if w[0] == "curl" && separators[i] == '|' && i+1 < len(parts) && len(parts[i+1]) > 0 && (parts[i+1][0] == "sh" || parts[i+1][0] == "bash") {
			return true
		}
		if len(w) < 2 {
			continue
		}
		switch w[0] {
		case "mix":
			if w[1] == "local.hex" || w[1] == "local.rebar" {
				return true
			}
		case "npm":
			if (w[1] == "install" || w[1] == "i") && (slices.Contains(w[2:], "-g") || slices.Contains(w[2:], "--global")) {
				return true
			}
		case "yarn":
			if len(w) >= 3 && w[1] == "global" && w[2] == "add" {
				return true
			}
		case "pnpm":
			if w[1] == "add" && slices.Contains(w[2:], "-g") {
				return true
			}
		case "pip", "pip3":
			if w[1] == "install" && !slices.Contains(w[2:], "-r") && !slices.Contains(w[2:], "--target") {
				editable := false
				for j := 2; j+1 < len(w); j++ {
					if w[j] == "-e" && w[j+1] == "." {
						editable = true
					}
				}
				if !editable {
					return true
				}
			}
		case "gem", "cargo", "go", "brew", "apt", "apt-get":
			if w[1] == "install" {
				return true
			}
		case "apk":
			if w[1] == "add" {
				return true
			}
		}
	}
	return false
}

// initLongRunning matches literal command words without executing the proposal.
func initLongRunning(command string) bool {
	for _, part := range initSetupPartsRE.Split(command, -1) {
		for _, segment := range strings.Split(part, "|") {
			words := strings.Fields(segment)
			if len(words) >= 2 && words[0] == "npx" && words[1] == "vitest" {
				words = words[1:]
			}
			for _, prefix := range [][]string{{"uvicorn"}, {"gunicorn"}, {"hypercorn"}, {"daphne"}, {"fastapi", "dev"}, {"fastapi", "run"}, {"python", "-m", "uvicorn"}, {"python3", "-m", "uvicorn"}, {"python", "-m", "flask", "run"}, {"python3", "-m", "flask", "run"}, {"kubectl", "port-forward"}, {"watch"}, {"nodemon"}, {"ptw"}, {"watchexec"}, {"cargo", "watch"}, {"vitest", "watch"}, {"python3", "-m", "http.server"}, {"python", "manage.py", "runserver"}, {"python3", "manage.py", "runserver"}, {"php", "artisan", "serve"}, {"php", "-S"}, {"next", "dev"}, {"ng", "serve"}, {"webpack", "serve"}, {"vite", "dev"}, {"vite", "serve"}, {"vite", "preview"}, {"nuxt", "dev"}, {"astro", "dev"}, {"gatsby", "develop"}, {"hugo", "server"}, {"hugo", "serve"}, {"jekyll", "serve"}, {"ember", "serve"}, {"remix", "dev"}} {
				if len(words) >= len(prefix) && slices.Equal(words[:len(prefix)], prefix) {
					return true
				}
			}
			for _, prefix := range [][]string{{"kubectl", "logs"}, {"docker", "logs"}, {"journalctl"}} {
				if len(words) >= len(prefix) && slices.Equal(words[:len(prefix)], prefix) &&
					(slices.Contains(words[len(prefix):], "-f") || slices.Contains(words[len(prefix):], "--follow")) {
					return true
				}
			}
		}
	}
	for _, part := range initSetupPartsRE.Split(command, -1) {
		words := strings.Fields(part)
		if len(words) == 0 {
			continue
		}
		if words[0] == "npx" && len(words) > 1 && slices.Contains([]string{"jest", "vitest", "mocha", "tsc"}, words[1]) {
			words = words[1:]
		}
		watch := slices.Contains([]string{"jest", "vitest", "mocha", "tsc"}, words[0])
		if len(words) >= 2 && words[0] == "mix" && words[1] == "test" {
			watch = true
		}
		if watch && (slices.Contains(words[1:], "--watch") || slices.Contains(words[1:], "--watchAll") || slices.Contains(words[1:], "-w")) {
			return true
		}
		for _, prefix := range [][]string{{"mix", "test.watch"}, {"mix", "phx.server"}, {"npm", "start"}, {"npm", "run", "dev"}, {"npm", "run", "serve"}, {"npm", "run", "start"}, {"npm", "run", "watch"}, {"npm", "run", "test:watch"}, {"yarn", "watch"}, {"yarn", "test:watch"}, {"yarn", "run", "watch"}, {"yarn", "start"}, {"yarn", "dev"}, {"yarn", "run", "dev"}, {"yarn", "run", "start"}, {"yarn", "serve"}, {"pnpm", "dev"}, {"pnpm", "start"}, {"pnpm", "serve"}, {"pnpm", "run", "dev"}, {"pnpm", "run", "serve"}, {"pnpm", "run", "start"}, {"pnpm", "watch"}, {"pnpm", "test:watch"}, {"pnpm", "run", "watch"}, {"pnpm", "run", "test:watch"}, {"bun", "dev"}, {"bun", "start"}, {"bun", "run", "dev"}, {"bun", "run", "start"}, {"bun", "run", "serve"}, {"deno", "task", "dev"}, {"deno", "task", "start"}, {"deno", "task", "serve"}, {"rails", "server"}, {"rails", "s"}, {"flask", "run"}, {"python", "-m", "http.server"}, {"tail", "-f"}} {
			if len(words) >= len(prefix) && slices.Equal(words[:len(prefix)], prefix) {
				return true
			}
		}
		for _, prefix := range [][]string{{"npm", "test"}, {"npm", "run", "test"}, {"yarn", "test"}, {"yarn", "run", "test"}, {"pnpm", "test"}, {"pnpm", "run", "test"}, {"bun", "test"}, {"deno", "test"}} {
			if len(words) >= len(prefix) && slices.Equal(words[:len(prefix)], prefix) &&
				(slices.Contains(words[len(prefix):], "--watch") || slices.Contains(words[len(prefix):], "--watchAll")) {
				return true
			}
		}
		compose := len(words) >= 3 && slices.Equal(words[:3], []string{"docker", "compose", "up"}) || len(words) >= 2 && slices.Equal(words[:2], []string{"docker-compose", "up"})
		if compose && !slices.Contains(words, "-d") && !slices.Contains(words, "--detach") {
			return true
		}
		if len(words) >= 2 && words[0] == "sleep" {
			duration := words[1]
			multiplier := 1.0
			if len(duration) > 0 {
				switch duration[len(duration)-1] {
				case 's':
					duration = duration[:len(duration)-1]
				case 'm':
					multiplier = 60
					duration = duration[:len(duration)-1]
				case 'h':
					multiplier = 3600
					duration = duration[:len(duration)-1]
				case 'd':
					multiplier = 86400
					duration = duration[:len(duration)-1]
				}
			}
			if n, err := strconv.ParseFloat(duration, 64); err == nil && n*multiplier > 60 {
				return true
			}
		}
	}
	return false
}

// initLeavesProject examines unquoted and double-quoted lexical words without executing them.
func initLeavesProject(command string) bool {
	var word strings.Builder
	escapes := func() bool {
		w := word.String()
		word.Reset()
		clean := path.Clean(w)
		return w == "~" || strings.HasPrefix(w, "~/") || clean == ".." || strings.HasPrefix(clean, "../")
	}
	single, double := false, false
	for i := 0; i < len(command); {
		c := command[i]
		if single {
			if c == '\'' {
				single = false
			}
			i++
			continue
		}
		if c == '\'' && !double {
			if escapes() {
				return true
			}
			single = true
			i++
			continue
		}
		if c == '"' {
			double = !double
			i++
			continue
		}
		if c == '$' && (strings.HasPrefix(command[i:], "${HOME}") || strings.HasPrefix(command[i:], "$HOME") && (i+5 == len(command) || !(command[i+5] == '_' || command[i+5] >= 'a' && command[i+5] <= 'z' || command[i+5] >= 'A' && command[i+5] <= 'Z' || command[i+5] >= '0' && command[i+5] <= '9'))) {
			return true
		}
		r, size := utf8.DecodeRuneInString(command[i:])
		if unicode.IsSpace(r) || strings.ContainsRune(";&|<>()", r) {
			if escapes() {
				return true
			}
		} else {
			word.WriteRune(r)
		}
		i += size
	}
	return escapes()
}

// initNamesRoot matches the literal root only at a specified trailing boundary.
func initNamesRoot(command, root string) bool {
	if root == "" {
		return false
	}
	for offset := 0; offset <= len(command)-len(root); {
		i := strings.Index(command[offset:], root)
		if i < 0 {
			return false
		}
		end := offset + i + len(root)
		if end == len(command) {
			return true
		}
		r, _ := utf8.DecodeRuneInString(command[end:])
		if r == '/' || r == '\'' || r == '"' || unicode.IsSpace(r) {
			return true
		}
		offset += i + 1
	}
	return false
}

// initChangesRepositoryState matches literal Git actions in each command part.
func initChangesRepositoryState(command string) bool {
	for _, part := range initCommandPartsRE.Split(command, -1) {
		words := strings.Fields(part)
		if len(words) < 2 || words[0] != "git" {
			continue
		}
		if slices.Contains([]string{"reset", "clean", "checkout", "restore", "stash", "commit", "rebase", "merge", "cherry-pick", "tag", "branch", "am", "apply"}, words[1]) &&
			!(words[1] == "apply" && slices.Contains(words[2:], "--check")) {
			return true
		}
	}
	return false
}

// initPublishesOrDeploys matches the specified initial command words in each part.
func initPublishesOrDeploys(command string) bool {
	for _, part := range initCommandPartsRE.Split(command, -1) {
		words := strings.Fields(part)
		if len(words) < 2 {
			continue
		}
		action := words[0] + " " + words[1]
		publishing := slices.Contains([]string{"git push", "npm publish", "yarn publish", "pnpm publish", "cargo publish", "gem push", "twine upload", "docker push", "mix hex.publish"}, action)
		deploying := slices.Contains([]string{"terraform apply", "kubectl apply", "helm install", "helm upgrade"}, action)
		if (publishing || deploying) && !slices.Contains(words[2:], "--dry-run") && !(publishing && slices.Contains(words[2:], "-n")) {
			return true
		}
	}
	return false
}

// initMasksFailure recognizes only unquoted literal failure-masking tails.
func initMasksFailure(command string) bool {
	quote := byte(0)
	for i := 0; i < len(command); i++ {
		c := command[i]
		if c == '\\' && quote != '\'' {
			i++
			continue
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' {
			quote = c
			continue
		}
		if c == '#' && (i == 0 || strings.ContainsRune(" \t\r\n;|&()", rune(command[i-1]))) {
			for i < len(command) && command[i] != '\n' {
				i++
			}
			continue
		}
		if strings.TrimSpace(command[:i]) == "" {
			continue
		}
		if c == '&' {
			if i+1 < len(command) && command[i+1] == '&' {
				i++
			} else if strings.TrimSpace(command[i+1:]) == "" {
				return true
			}
		} else if c == ';' || (c == '|' && i+1 < len(command) && command[i+1] == '|') {
			end := i + 1
			if c == '|' {
				end++
			}
			words := strings.Fields(command[end:])
			if slices.Equal(words, []string{"true"}) || slices.Equal(words, []string{":"}) || slices.Equal(words, []string{"exit", "0"}) {
				return true
			}
			i = end - 1
		}
	}
	return false
}

// initInstallsDependencies matches literal leading words in each command part.
func initInstallsDependencies(command string) bool {
	parts := strings.NewReplacer("&&", "\n", "||", "\n", ";", "\n").Replace(command)
	installers := [][]string{
		{"npm", "ci"}, {"npm", "install"}, {"npm", "i"},
		{"yarn", "install"}, {"pnpm", "install"}, {"pip", "install"},
		{"pip3", "install"}, {"python", "-m", "pip", "install"},
		{"bundle", "install"}, {"mix", "deps.get"}, {"go", "mod", "download"},
		{"cargo", "fetch"}, {"composer", "install"}, {"poetry", "install"}, {"uv", "sync"},
	}
	for _, part := range strings.Split(parts, "\n") {
		words := strings.Fields(part)
		if slices.Equal(words, []string{"yarn"}) {
			return true
		}
		for _, installer := range installers {
			if len(words) >= len(installer) && slices.Equal(words[:len(installer)], installer) {
				return true
			}
		}
	}
	return false
}

// initRunsNothing recognizes only a small, literal subset of shell commands.
func initRunsNothing(command string, printIsNothing bool) bool {
	var words []string
	var word strings.Builder
	inWord := false
	quote := byte(0)
	validCommand := func() bool {
		if inWord {
			words = append(words, word.String())
			word.Reset()
			inWord = false
		}
		valid := false
		if len(words) > 0 {
			switch words[0] {
			case "true", ":":
				valid = len(words) == 1
			case "exit":
				valid = len(words) == 2 && words[1] == "0"
			case "echo", "printf":
				valid = printIsNothing
			}
		}
		words = nil
		return valid
	}
	for i := 0; i < len(command); i++ {
		c := command[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			} else if quote == '"' && (c == '$' || c == '`') {
				return false
			} else if quote == '"' && c == '\\' {
				if i+1 >= len(command) {
					return false
				}
				next := command[i+1]
				if strings.ContainsRune("$`\\\"", rune(next)) {
					word.WriteByte(next)
					i++
				} else if next == '\n' {
					i++
				} else {
					word.WriteByte(c)
				}
			} else {
				word.WriteByte(c)
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
			inWord = true
		case ' ', '\t', '\r':
			if inWord {
				words = append(words, word.String())
				word.Reset()
				inWord = false
			}
		case ';', '|', '&', '\n':
			if !validCommand() {
				return false
			}
			if c == '&' {
				if i+1 >= len(command) || command[i+1] != '&' {
					return false
				}
				i++
			} else if c == '|' && i+1 < len(command) && command[i+1] == '|' {
				i++
			}
		case '$', '`', '>', '<', '(', ')', '\\', '*', '?', '[', ']', '{', '}', '#', '~':
			return false
		default:
			word.WriteByte(c)
			inWord = true
		}
	}
	return quote == 0 && validCommand()
}

// initControlNotTab reports a control character other than the horizontal
// tab, which is ordinary whitespace inside a one-line command.
func initControlNotTab(r rune) bool {
	return r != '\t' && unicode.IsControl(r)
}

func initCommandTooLong(command string) bool {
	return utf8.RuneCountInString(command) > initMaxCommand
}

// initCommandLengthProblem refuses an over-long command, showing only the start of
// it after credential redaction, quoted when that start holds a control character.
func initCommandLengthProblem(kind, command string) string {
	redacted, _ := initCredentialLiteral(command)
	shown := redacted
	if runes := []rune(redacted); len(runes) > initCommandShown {
		shown = string(runes[:initCommandShown])
	}
	if strings.ContainsFunc(shown, unicode.IsControl) {
		shown = strconv.Quote(shown)
	}
	return kind + " command " + shown + "… is longer than " + strconv.Itoa(initMaxCommand) + " characters; put long scripts in a file in the project and run that"
}

func initStrings(args map[string]any, key string) ([]string, string) {
	v, present := args[key]
	if !present {
		return nil, ""
	}
	var items []any
	switch l := v.(type) {
	case []any:
		items = l
	case []string:
		for _, x := range l {
			items = append(items, x)
		}
	default:
		return nil, key + " must be a list"
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		str, ok := it.(string)
		if !ok || (strings.TrimSpace(str) == "" && !strings.ContainsFunc(str, initControlNotTab)) {
			return nil, key + " must be a list of non-empty commands"
		}
		out = append(out, str)
	}
	return out, ""
}

func initChecks(args map[string]any) ([]project.Check, []string) {
	v, present := args["checks"]
	if !present {
		return nil, nil
	}
	var items []any
	switch l := v.(type) {
	case []any:
		items = l
	case []map[string]any:
		for _, x := range l {
			items = append(items, x)
		}
	default:
		return nil, []string{"checks must be a list"}
	}
	var checks []project.Check
	var problems []string
	for _, it := range items {
		m, _ := it.(map[string]any)
		name, nameOK := m["name"].(string)
		run, runOK := m["run"].(string)
		switch {
		case !nameOK || !runOK:
			problems = append(problems, "each check needs a name and a run command")
		case name == "acceptance" || name == "model":
			problems = append(problems, "check name "+name+" is reserved")
		case utf8.RuneCountInString(name) > initCheckNameMax:
			shown := string([]rune(name)[:initCheckNameShown])
			if strings.ContainsFunc(shown, unicode.IsControl) {
				shown = strconv.Quote(shown)
			}
			problems = append(problems, "check name "+shown+"… is longer than "+strconv.Itoa(initCheckNameMax)+" characters")
		case !initCheckNameRE.MatchString(name):
			shown := name
			if strings.ContainsFunc(name, unicode.IsControl) {
				shown = strconv.Quote(name)
			}
			problems = append(problems, "check name "+shown+" must be lowercase letters, digits and dashes")
		case slices.ContainsFunc(checks, func(c project.Check) bool { return c.Name == name }):
			problems = append(problems, "check name "+name+" is used twice")
		case strings.TrimSpace(run) == "" && !strings.ContainsFunc(run, initControlNotTab):
			problems = append(problems, "check "+name+" has no command")
		default:
			checks = append(checks, project.Check{Name: name, Run: run})
		}
	}
	return checks, problems
}

// initProtectProblem is why path cannot be protected, or "" when it can.
func initProtectProblem(p, text string, hasText bool, checks []project.Check) string {
	base := path.Base(p)
	switch {
	case slices.Contains([]string{"mix.lock", "package-lock.json", "npm-shrinkwrap.json", "go.sum"}, base):
		return "dependency lockfiles are editable inputs, not verification definitions"
	case base == "go.mod":
		return "Go module requirements are editable dependency metadata, not verification definitions"
	case (base == "mix.exs" || base == "package.json") && hasText:
		explanation := "npm package and dependency metadata is editable; verification definitions or embedded settings can be protected as a whole"
		configured := initPackageVerification(text, checks)
		if base == "mix.exs" {
			explanation = "Mix project and dependency metadata is editable; verification definitions or embedded settings can be protected as a whole"
			configured = initMixVerification(text, checks)
		}
		if configured {
			return ""
		}
		return explanation
	case base == "mix.exs" || base == "package.json":
		return "dependency manifest content is unavailable for verification-definition validation"
	}
	return ""
}

func initPackageVerification(text string, checks []project.Check) bool {
	var pkg map[string]any
	if json.Unmarshal([]byte(text), &pkg) != nil || pkg == nil {
		return false
	}
	for _, key := range []string{"eslintConfig", "prettier", "stylelint", "jest"} {
		if _, ok := pkg[key]; ok {
			return true
		}
	}
	scripts, _ := pkg["scripts"].(map[string]any) // anything else is an empty map here
	for _, c := range checks {
		m := initNpmScriptRE.FindStringSubmatch(c.Run)
		if m == nil {
			continue
		}
		body, ok := scripts[m[1]].(string)
		if ok && strings.TrimSpace(body) != "" && strings.TrimSpace(body) != initNpmPlaceholder {
			return true
		}
	}
	return false
}

// Merge is the detected commands with the model's proposal merged in (SET-11): a proposed
// check replaces the detected check of the same name, other proposed checks are added after
// the detected ones; proposed setup entries and fixers follow the detected ones unless
// already present; protect is the union; checks with the same command run once.
func Merge(detected project.Detected, proposed InitProposal) InitProposal {
	merged := initMerge(detected, proposed)
	merged.Fix, _ = initDropFixes(merged.Fix, merged.Setup, merged.Checks)
	return merged
}

// initDropFixes splits fixers into those to run and the "Dropped:" lines for those that
// repeat a command in setup or checks (setup wins when both match).
func initDropFixes(fixes, setup []string, checks []project.Check) ([]string, []string) {
	reasons := map[string]string{}
	for _, c := range checks {
		reasons[initCommandKey(c.Run)] = "checks"
	}
	for _, command := range setup {
		reasons[initCommandKey(command)] = "setup"
	}
	kept := []string{}
	var drops []string
	for _, command := range fixes {
		if reason, ok := reasons[initCommandKey(command)]; ok {
			drops = append(drops, "Dropped: fix: "+command+" (already in "+reason+")")
		} else {
			kept = append(kept, command)
		}
	}
	return kept, drops
}

// initMerge is Merge before any cross-list fix filtering.
func initMerge(detected project.Detected, proposed InitProposal) InitProposal {
	byName := map[string]project.Check{}
	for _, c := range proposed.Checks {
		byName[c.Name] = c
	}
	names := map[string]bool{}
	var checks []project.Check
	for _, c := range detected.Checks {
		names[c.Name] = true
		if p, ok := byName[c.Name]; ok {
			c = p
		}
		checks = append(checks, c)
	}
	for _, c := range proposed.Checks {
		if !names[c.Name] {
			checks = append(checks, c)
		}
	}
	seen := map[string]bool{}
	unique := []project.Check{}
	for _, c := range checks {
		key := initCommandKey(c.Run)
		if !seen[key] {
			seen[key] = true
			unique = append(unique, c)
		}
	}
	return InitProposal{
		Setup:   initUnion(detected.Setup, proposed.Setup),
		Fix:     initUnion(detected.Fix, proposed.Fix),
		Checks:  unique,
		Protect: initPathUnion(detected.Protect, proposed.Protect),
	}
}

// initCommandKey preserves quoted bytes while normalizing outside spaces and tabs.
func initCommandKey(command string) string {
	command = strings.TrimSpace(command)
	var out strings.Builder
	var quote byte
	escaped := false
	space := false
	for i := 0; i < len(command); i++ {
		c := command[i]
		if quote == 0 && (c == ' ' || c == '\t') {
			if !space {
				out.WriteByte(' ')
			}
			space = true
		} else {
			out.WriteByte(c)
			space = false
			if (c == '\'' || c == '"') && !escaped {
				if quote == 0 {
					quote = c
				} else if quote == c {
					quote = 0
				}
			}
		}
		if c == '\\' && quote != '\'' {
			escaped = !escaped
		} else {
			escaped = false
		}
	}
	return out.String()
}

func initUnion(a, b []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, s := range append(slices.Clone(a), b...) {
		key := initCommandKey(s)
		if !seen[key] {
			seen[key] = true
			out = append(out, s)
		}
	}
	return out
}

func initNormalizeProtect(p string) string {
	parts := strings.Split(p, "/")
	var kept []string
	for _, part := range parts {
		if part != "" && part != "." {
			kept = append(kept, part)
		}
	}
	result := strings.Join(kept, "/")
	if strings.HasPrefix(p, "/") {
		return "/" + result
	}
	if result == "" {
		return "."
	}
	return result
}

func initPathUnion(a, b []string) []string {
	out := []string{}
	for _, s := range append(slices.Clone(a), b...) {
		if s == "" {
			continue
		}
		s = initNormalizeProtect(s)
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// ---- SET-12, SET-13: run everything on a copy of the committed tree ----

// initCommittedCopy copies the working tree with its ignored folders into clone, every
// changed path reset to HEAD or removed.
func initCommittedCopy(s *sys.Session, repo *git.Repo, root, clone string, tracked []string) error {
	if err := os.MkdirAll(clone, 0o755); err != nil {
		return err
	}
	if err := verify.CopyTree(root, clone); err != nil {
		return err
	}
	changed, err := repo.ChangedPaths()
	if err != nil {
		return err
	}
	trackedSet := make(map[string]struct{}, len(tracked))
	for _, p := range tracked {
		trackedSet[p] = struct{}{}
	}
	var restore []string
	for _, p := range changed {
		if err := os.RemoveAll(filepath.Join(clone, p)); err != nil {
			return err
		}
		if _, ok := trackedSet[p]; ok {
			restore = append(restore, p)
		}
	}
	var indexEnv string
	if len(restore) > 0 {
		// Git needs a nonexistent index path: an empty file is not a valid index.
		// Keep it outside both trees and never use the repository's own index.
		scratch, err := os.MkdirTemp("", "init-index-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(scratch)
		indexEnv = "GIT_INDEX_FILE=" + initShellQuote(filepath.Join(scratch, "index")) + " "
		res, err := s.Run(git.UnsetPrefix()+indexEnv+"git read-tree HEAD", root, sys.Options{KillGroupOnExit: true})
		if err != nil {
			return err
		}
		if res.Status != 0 {
			return fmt.Errorf("restoring the committed files for init failed: %s", res.Output)
		}
	}
	// Count the actual git argv bytes, including each argument's NUL terminator.
	const maxGitArgv = 32768
	prefix := "--prefix=" + clone + string(os.PathSeparator)
	checkoutArgvBytes := len("git") + 1 + len("checkout-index") + 1 + len(prefix) + 1 + len("--") + 1
	for start := 0; start < len(restore); {
		size := checkoutArgvBytes
		end := start
		for end < len(restore) && size+len(restore[end])+1 <= maxGitArgv {
			size += len(restore[end]) + 1
			end++
		}
		if end == start {
			return fmt.Errorf("restoring the committed files for init failed: path exceeds Git argv limit")
		}
		quoted := make([]string, end-start)
		for i, p := range restore[start:end] {
			quoted[i] = initShellQuote(p)
		}
		res, err := s.Run(git.UnsetPrefix()+indexEnv+"git checkout-index "+initShellQuote(prefix)+" -- "+strings.Join(quoted, " "), root, sys.Options{KillGroupOnExit: true})
		if err != nil {
			return err
		}
		if res.Status != 0 {
			return fmt.Errorf("restoring the committed files for init failed: %s", res.Output)
		}
		start = end
	}
	return initGitCopy(s, root, clone)
}

// initGitCopy makes clone a Git work tree whose HEAD tree is the committed tree of the
// repository at root. The repository lives inside clone only: it is a fresh one with a
// throwaway identity, no remote and no hooks, and HEAD is fetched from root by path (a
// read-only fetch) and the index reset to it. It never links to root's own .git.
func initGitCopy(s *sys.Session, root, clone string) error {
	q := initShellQuote(clone)
	script := git.UnsetPrefix() + "set -e; cd " + q + "; " +
		"git init -q --template= . ; " +
		"git config user.name 'Kogen Init'; " +
		"git config user.email 'init@kogen.invalid'; " +
		"git config commit.gpgsign false; " +
		"git config core.hooksPath /dev/null; " +
		"git fetch -q --no-tags " + initShellQuote(root) + " HEAD; " +
		"git reset -q --mixed FETCH_HEAD"
	res, err := s.Run(script, clone, sys.Options{KillGroupOnExit: true})
	if err != nil {
		return err
	}
	if res.Status != 0 {
		return fmt.Errorf("making the init copy a Git work tree failed: %s", strings.TrimSpace(res.Output))
	}
	return nil
}

type initResult struct {
	setup, fix, protect []string
	checks              []project.Check
	acceptance          *project.Acceptance
	how                 string
	bridgeFile          bool // the bridge README is to be written and committed
	leftOut             []string
	drops               []string
}

// filterProtect rechecks proposed protection against the checks that survived verification.
func (res *initResult) filterProtect(protect []string, manifests map[string]string) {
	if len(res.checks) == 0 {
		return
	}
	for _, p := range protect {
		text, ok := manifests[p]
		if reason := initProtectProblem(p, text, ok, res.checks); reason != "" {
			res.leftOut = append(res.leftOut, "protect "+p+": "+reason)
		} else {
			res.protect = append(res.protect, p)
		}
	}
}

func initExec(s *sys.Session, tools verify.Tools, command, dir string, timeout time.Duration) (sys.Result, error) {
	env := map[string]string{}
	for k, v := range map[string]string{"KOGEN_NODE": tools.Node, "KOGEN_QUINT": tools.Quint, "KOGEN_CUCUMBER": tools.Cucumber} {
		if v != "" {
			env[k] = v
		}
	}
	r, err := s.Run(git.UnsetPrefix()+initShellCommand(command), dir, sys.Options{Env: env, KillGroupOnExit: true, Timeout: timeout})
	if r.TimedOut {
		r.Output = initTerminatedRE.ReplaceAllString(strings.TrimSuffix(r.Output, "\n"), "")
	}
	return r, err
}

// initShellCommand makes the shell that runs command survive a timeout's SIGTERM until its own
// children are reaped (the trap runs once the foreground command has ended), so a command
// stopped by the time limit leaves no orphaned zombie that keeps its process group alive.
// The shell reports the stopped command with a final "Terminated" line, which initExec drops.
func initShellCommand(command string) string {
	return "trap 'exit 143' TERM; eval '" + strings.ReplaceAll(command, "'", `'\''`) + "'"
}

// initRanNoTests classifies only recognized reports; positive evidence wins.
func initRanNoTests(output string) bool {
	if !initNoTestsRE.MatchString(output) || initPositiveTestsRE.MatchString(output) {
		return false
	}
	// A Go "ok" line is positive evidence unless the package ran no tests.
	for _, line := range strings.Split(output, "\n") {
		if initGoOkLineRE.MatchString(line) && !initGoNoTestsToRunRE.MatchString(line) {
			return false
		}
	}
	return true
}

// initCommandFailure describes an unsuccessful verification command.
func initCommandFailure(name, command string, r sys.Result) string {
	if r.TimedOut {
		return fmt.Sprintf("%s (%s) timed out after %s", name, command, initDurationText(initCommandTimeout))
	}
	if r.Status != 0 {
		text := fmt.Sprintf("%s (%s) failed with status %d", name, command, r.Status)
		if r.Status == 127 {
			if program := initMissingProgram(r.Output); program != "" {
				text += ": " + program + " was not found on this machine"
			}
		}
		if r.Status == 126 {
			lines := strings.Split(r.Output, "\n")
			for i := len(lines) - 1; i >= 0; i-- {
				if m := initPermissionDeniedRE.FindStringSubmatch(lines[i]); m != nil {
					text += ": " + m[1] + " could not be run (permission denied)"
					break
				}
			}
		}
		return text
	}
	return ""
}

// initMissingProgram returns the program named by the last "<name>: not found" or
// "<name>: command not found" line of the output, or "" when there is no such line.
func initMissingProgram(output string) string {
	lines := strings.Split(output, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if m := initNotFoundRE.FindStringSubmatch(lines[i]); m != nil {
			return m[1]
		}
	}
	return ""
}

// initDurationText formats a limit with whole minutes as 10m rather than 10m0s.
func initDurationText(d time.Duration) string {
	text := d.String()
	if d%time.Minute == 0 {
		text = strings.TrimSuffix(text, "0s")
	}
	return text
}

// initBudget is the total time allowed for the verification commands of one init.
type initBudget struct{ deadline time.Time }

// limit returns the timeout for the next run: the per-command limit, or the time left
// when that is smaller (capped). ok is false when no time is left.
func (b initBudget) limit() (timeout time.Duration, capped, ok bool) {
	left := time.Until(b.deadline)
	if left <= 0 {
		return 0, false, false
	}
	if left < initExecTimeout {
		return left, true, true
	}
	return initExecTimeout, false, true
}

// failure describes an unsuccessful run; capped says the budget, not the per-command limit, applied.
func (b initBudget) failure(name, command string, r sys.Result, capped bool) string {
	if r.TimedOut && capped {
		return fmt.Sprintf("%s (%s) timed out: init time budget of %s used up", name, command, initDurationText(initVerifyLimit))
	}
	return initCommandFailure(name, command, r)
}

// unverified is the left-out entry for a run that could not start.
func (b initBudget) unverified(name, command string) string {
	return fmt.Sprintf("%s (%s) not verified: init time budget of %s used up", name, command, initDurationText(initVerifyLimit))
}

// initOutputTail formats captured output for left-out command diagnostics.
func initOutputTail(output string) []string {
	if output == "" {
		return nil
	}
	lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")
	if len(lines) > 20 {
		lines = lines[len(lines)-20:]
	}
	for i, line := range lines {
		chars := initCleanOutputLine([]rune(line))
		if redacted, ok := initCredentialLiteral(string(chars)); ok {
			chars = []rune(redacted)
		}
		if len(chars) > 200 {
			chars = chars[:200]
		}
		lines[i] = "  | " + string(chars)
	}
	return lines
}

// initCleanOutputLine removes what could alter the terminal or the "  | " marker from
// one output line: ANSI CSI and OSC sequences, everything before the last carriage
// return and every other control character except tab.
func initCleanOutputLine(line []rune) []rune {
	var kept []rune
	for i := 0; i < len(line); i++ {
		r := line[i]
		if r != 0x1b || i+1 >= len(line) || (line[i+1] != '[' && line[i+1] != ']') {
			kept = append(kept, r)
			continue
		}
		osc := line[i+1] == ']'
		i += 2
		for ; i < len(line); i++ {
			if osc {
				if line[i] == 0x07 {
					break
				}
				if line[i] == 0x1b && i+1 < len(line) && line[i+1] == '\\' {
					i++
					break
				}
			} else if line[i] >= 0x40 && line[i] <= 0x7e {
				break
			}
		}
	}
	for len(kept) > 0 && kept[len(kept)-1] == '\r' {
		kept = kept[:len(kept)-1]
	}
	for i := len(kept) - 1; i >= 0; i-- {
		if kept[i] == '\r' {
			kept = kept[i+1:]
			break
		}
	}
	out := kept[:0]
	for _, r := range kept {
		if r == '\t' || !unicode.IsControl(r) {
			out = append(out, r)
		}
	}
	return out
}

func initShowOutput(s *sys.Session, output string) {
	for _, line := range initOutputTail(output) {
		s.Progress(line)
	}
}

// initCheckGuard is what a check run must leave as it found it: the tree state, the
// directories and ignored paths that are not the check's own output, and the file contents.
type initCheckGuard struct {
	before   map[string]string
	snapshot map[string]initSavedFile
	paths    []string
	dirs     []string
	ignored  []string
}

func initGuardCheck(repo *git.Repo, gitDir, clone string, tracked []string) (initCheckGuard, error) {
	var g initCheckGuard
	var err error
	if g.before, err = initTreeState(repo, gitDir, clone); err != nil {
		return g, err
	}
	if g.dirs, g.ignored, err = initCheckDirs(repo, gitDir, clone); err != nil {
		return g, err
	}
	g.paths = append([]string(nil), tracked...)
	for p := range g.before {
		g.paths = append(g.paths, p)
	}
	g.snapshot, err = initTrackedSnapshot(clone, g.paths)
	return g, err
}

// clean removes what the check created and restores the files it changed. It walks the
// init copy itself: untracked and ignored files and directories go, except the retained
// paths, and no Git command is involved.
func (g initCheckGuard) clean(clone string) error {
	keep := make(map[string]bool, len(g.paths))
	for _, p := range g.paths {
		keep[filepath.ToSlash(filepath.Clean(p))] = true
	}
	protected := make(map[string]bool, len(g.ignored))
	for _, p := range g.ignored {
		protected[filepath.ToSlash(filepath.Clean(strings.TrimSuffix(p, "/")))] = true
	}
	dirs := make(map[string]bool, len(g.dirs))
	for _, d := range g.dirs {
		dirs[filepath.ToSlash(filepath.Clean(d))] = true
	}
	err := filepath.WalkDir(clone, func(name string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if name == clone {
			return nil
		}
		rel, err := filepath.Rel(clone, name)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == ".git" || protected[rel] {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			if dirs[rel] {
				return nil
			}
			if err := os.RemoveAll(name); err != nil {
				return err
			}
			return filepath.SkipDir
		}
		if keep[rel] {
			return nil
		}
		return os.Remove(name)
	})
	if err != nil {
		return err
	}
	for _, dir := range g.dirs {
		if err := os.MkdirAll(filepath.Join(clone, dir), 0o755); err != nil {
			return err
		}
	}
	current, err := initTrackedSnapshot(clone, g.paths)
	if err != nil {
		return err
	}
	return initRestoreTracked(clone, g.snapshot, initTrackedChanged(g.paths, g.snapshot, current))
}

// initRunTime is one verification run: its label and its wall time in whole seconds.
type initRunTime struct {
	label   string
	elapsed time.Duration
}

// initRunLog records the runs of one init verification and whether the budget stopped it.
type initRunLog struct {
	runs          []initRunTime
	budgetStopped bool
	rec           *record.Writer
}

// initTimedExec runs a verification command through initExec and prints its end line
// right after it returns. capped says the remaining budget, not the per-command limit,
// set the timeout; a timeout then is a budget stop.
func initTimedExec(s *sys.Session, log *initRunLog, tools verify.Tools, label, command, dir string, timeout time.Duration, capped bool) (sys.Result, error) {
	start := time.Now()
	r, err := initExec(s, tools, command, dir, timeout)
	if err != nil {
		return r, err
	}
	dur := time.Since(start)
	elapsed := dur.Truncate(time.Second)
	log.runs = append(log.runs, initRunTime{label: label, elapsed: elapsed})
	if log.rec != nil {
		_ = log.rec.Event("verify", "check_run", map[string]any{
			"name":    label,
			"command": command,
			"wall_ms": dur.Milliseconds(),
			"exit":    r.Status,
			"source":  "run",
		})
	}
	if r.TimedOut {
		s.Progress(fmt.Sprintf("kogen: %s timed out after %s", label, elapsed))
		if capped {
			log.budgetStopped = true
		}
	} else {
		s.Progress(fmt.Sprintf("kogen: %s finished in %s (status %d)", label, elapsed, r.Status))
	}
	return r, nil
}

// initBudgetLine is the progress line a budget stop prints: the three longest runs,
// longest first, equal times in run order. runs are given in run order.
func initBudgetLine(runs []initRunTime, budget string) string {
	sorted := append([]initRunTime(nil), runs...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].elapsed > sorted[j].elapsed })
	if len(sorted) > 3 {
		sorted = sorted[:3]
	}
	entries := make([]string, len(sorted))
	for i, r := range sorted {
		entries[i] = fmt.Sprintf("%s %s", r.label, r.elapsed)
	}
	return fmt.Sprintf("kogen: init time budget of %s used up; longest runs: %s", budget, strings.Join(entries, ", "))
}

// initRerunCheck runs a kept check once and leaves the copy as it found it.
func initRerunCheck(s *sys.Session, in InitInput, repo *git.Repo, gitDir, clone string, tracked []string, check project.Check, label string, timeout time.Duration, capped bool, log *initRunLog) (r sys.Result, err error) {
	guard, err := initGuardCheck(repo, gitDir, clone, tracked)
	if err != nil {
		return r, err
	}
	r, err = initTimedExec(s, log, in.Tools, label, check.Run, clone, timeout, capped)
	if cleanErr := guard.clean(clone); err == nil {
		err = cleanErr
	}
	return r, err
}

func initVerify(ctx context.Context, s *sys.Session, in InitInput, rec *record.Writer, repo *git.Repo, clone string, tracked []string, candidates InitProposal, runner, bindings string) (initResult, error) {
	gitDir, err := repo.GitDir()
	if err != nil {
		return initResult{}, err
	}
	var res initResult
	budget := initBudget{deadline: time.Now().Add(initVerifyLimit)}
	log := &initRunLog{rec: rec}
	// Setup runs before every Build, so each entry must run twice on the same tree (SET-12).
	for i, cmd := range candidates.Setup {
		n := i + 1
		backup, err := os.MkdirTemp(filepath.Dir(clone), "setup-before-")
		if err != nil {
			return res, err
		}
		err = func() error {
			defer os.RemoveAll(backup)
			restore, err := initSnapshotCopy(clone, backup)
			if err != nil {
				return err
			}
			snapshot, err := initTrackedSnapshot(clone, tracked)
			if err != nil {
				return err
			}
			timeout, capped, ok := budget.limit()
			if !ok {
				log.budgetStopped = true
				res.leftOut = append(res.leftOut, budget.unverified(fmt.Sprintf("setup-%d", n), cmd))
				return restore()
			}
			s.Progress(fmt.Sprintf("kogen: running setup-%d: %s", n, cmd))
			r, err := initTimedExec(s, log, in.Tools, fmt.Sprintf("setup-%d", n), cmd, clone, timeout, capped)
			if err != nil {
				return err
			}
			if failure := budget.failure(fmt.Sprintf("setup-%d", n), cmd, r, capped); failure != "" {
				initShowOutput(s, r.Output)
				res.leftOut = append(res.leftOut, failure)
				return restore()
			}
			first, err := initTreeState(repo, gitDir, clone)
			if err != nil {
				return err
			}
			firstSnapshot, err := initTrackedSnapshot(clone, tracked)
			if err != nil {
				return err
			}
			firstChanged := initTrackedChanged(tracked, snapshot, firstSnapshot)
			timeout, capped, ok = budget.limit()
			if !ok {
				log.budgetStopped = true
				res.leftOut = append(res.leftOut, budget.unverified(fmt.Sprintf("setup-%d", n), cmd))
				return restore()
			}
			s.Progress(fmt.Sprintf("kogen: running setup-%d again: %s", n, cmd))
			again, err := initTimedExec(s, log, in.Tools, fmt.Sprintf("setup-%d again", n), cmd, clone, timeout, capped)
			if err != nil {
				return err
			}
			second, err := initTreeState(repo, gitDir, clone)
			if err != nil {
				return err
			}
			secondSnapshot, err := initTrackedSnapshot(clone, tracked)
			if err != nil {
				return err
			}
			kept := false
			switch {
			case again.TimedOut:
				initShowOutput(s, again.Output)
				res.leftOut = append(res.leftOut, budget.failure(fmt.Sprintf("setup-%d", n), cmd, again, capped))
			case again.Status != 0:
				initShowOutput(s, again.Output)
				res.leftOut = append(res.leftOut, fmt.Sprintf("setup-%d (%s) is not repeatable: its second run failed with status %d", n, cmd, again.Status))
			case !initSameState(first, second):
				initShowOutput(s, again.Output)
				changed := initStateDiff(first, second)
				res.leftOut = append(res.leftOut, fmt.Sprintf("setup-%d (%s) is not repeatable: its second run changed %s", n, cmd, initPathList(changed)))
			case len(firstChanged) > 0:
				res.leftOut = append(res.leftOut, fmt.Sprintf("setup-%d (%s) changed %s", n, cmd, initPathList(firstChanged)))
			default:
				if err := initRestoreTracked(clone, snapshot, initTrackedChanged(tracked, snapshot, secondSnapshot)); err != nil {
					return err
				}
				res.setup = append(res.setup, cmd)
				kept = true
			}
			if !kept {
				return restore()
			}
			return nil
		}()
		if err != nil {
			return res, err
		}
	}

	switch {
	case runner != "":
		err = initExistingRunner(ctx, s, in, clone, runner, &res)
	case bindings != "":
		err = initSpecBindings(ctx, s, in, clone, bindings, &res)
	default:
		err = initAddBridge(ctx, s, in, repo.Dir, clone, &res)
	}
	if err != nil {
		return res, err
	}

	for _, check := range candidates.Checks {
		err := func() (resultErr error) {
			guard, err := initGuardCheck(repo, gitDir, clone, tracked)
			if err != nil {
				return err
			}
			before, snapshot := guard.before, guard.snapshot
			defer func() {
				if err := guard.clean(clone); resultErr == nil {
					resultErr = err
				}
			}()
			for run := 0; run < 2; run++ {
				timeout, capped, ok := budget.limit()
				if !ok {
					log.budgetStopped = true
					res.leftOut = append(res.leftOut, budget.unverified(check.Name, check.Run))
					return nil
				}
				label := check.Name
				if run == 0 {
					s.Progress(fmt.Sprintf("kogen: checking %s: %s", check.Name, check.Run))
				} else {
					label += " again"
					s.Progress(fmt.Sprintf("kogen: running %s again: %s", check.Name, check.Run))
				}
				r, err := initTimedExec(s, log, in.Tools, label, check.Run, clone, timeout, capped)
				if err != nil {
					return err
				}
				if failure := budget.failure(check.Name, check.Run, r, capped); failure != "" {
					initShowOutput(s, r.Output)
					if run == 1 {
						prefix := fmt.Sprintf("%s (%s) ", check.Name, check.Run)
						failure = prefix + "is not repeatable: its second run " + strings.TrimPrefix(failure, prefix)
					}
					res.leftOut = append(res.leftOut, failure)
					return nil
				}
				after, err := initTreeState(repo, gitDir, clone)
				if err != nil {
					return err
				}
				afterSnapshot, err := initTrackedSnapshot(clone, tracked)
				if err != nil {
					return err
				}
				var changed []string
				for _, p := range tracked {
					old, newFile := snapshot[p], afterSnapshot[p]
					if before[p] != after[p] || old.exists != newFile.exists || !bytes.Equal(old.data, newFile.data) || old.mode.Type() != newFile.mode.Type() {
						changed = append(changed, p)
					}
				}
				if len(changed) > 0 {
					sort.Strings(changed)
					res.leftOut = append(res.leftOut, fmt.Sprintf("%s (%s) changed %s", check.Name, check.Run, initPathList(changed)))
					return nil
				}
				if initRanNoTests(r.Output) {
					res.leftOut = append(res.leftOut, fmt.Sprintf("%s (%s) ran no tests", check.Name, check.Run))
					return nil
				}
			}
			res.checks = append(res.checks, check)
			return nil
		}()
		if err != nil {
			return res, err
		}
	}
	// A fixer that repeats a kept setup command or kept check is dropped, unrun; one that
	// repeats only left-out commands is verified like any other fixer.
	fixers, drops := initDropFixes(candidates.Fix, res.setup, res.checks)
	res.drops = drops
	// Fixers run last, so they cannot change which checks are kept. Each runs twice on
	// the same tree and is kept only if its second run changes nothing more, and then only
	// if every kept check still passes on the fixed tree (rerun once, in order, stopping at
	// the first failure). A fixer that fails any of this is undone.
	for i, cmd := range fixers {
		name := fmt.Sprintf("fix-%d", i+1)
		err := func() error {
			timeout, capped, ok := budget.limit()
			if !ok {
				log.budgetStopped = true
				res.leftOut = append(res.leftOut, budget.unverified(name, cmd))
				return nil
			}
			backup, err := os.MkdirTemp(filepath.Dir(clone), "fix-before-")
			if err != nil {
				return err
			}
			defer os.RemoveAll(backup)
			restore, err := initSnapshotCopy(clone, backup)
			if err != nil {
				return err
			}
			var protectBefore map[string]initSavedFile
			if len(candidates.Protect) > 0 {
				if protectBefore, err = initTrackedSnapshot(clone, candidates.Protect); err != nil {
					return err
				}
			}
			s.Progress(fmt.Sprintf("kogen: running %s: %s", name, cmd))
			r, err := initTimedExec(s, log, in.Tools, name, cmd, clone, timeout, capped)
			if err != nil {
				return err
			}
			if failure := budget.failure(name, cmd, r, capped); failure != "" {
				initShowOutput(s, r.Output)
				res.leftOut = append(res.leftOut, failure)
				return nil
			}
			if len(candidates.Protect) > 0 {
				protectAfter, err := initTrackedSnapshot(clone, candidates.Protect)
				if err != nil {
					return err
				}
				if changed := initTrackedChanged(candidates.Protect, protectBefore, protectAfter); len(changed) > 0 {
					initShowOutput(s, r.Output)
					res.leftOut = append(res.leftOut, fmt.Sprintf("%s (%s) changed protected %s", name, cmd, initPathList(changed)))
					return restore()
				}
			}
			first, err := initTreeState(repo, gitDir, clone)
			if err != nil {
				return err
			}
			timeout, capped, ok = budget.limit()
			if !ok {
				log.budgetStopped = true
				res.leftOut = append(res.leftOut, budget.unverified(name, cmd))
				return restore()
			}
			s.Progress(fmt.Sprintf("kogen: running %s again: %s", name, cmd))
			again, err := initTimedExec(s, log, in.Tools, name+" again", cmd, clone, timeout, capped)
			if err != nil {
				return err
			}
			failure := budget.failure(name, cmd, again, capped)
			if failure != "" {
				prefix := fmt.Sprintf("%s (%s) ", name, cmd)
				failure = prefix + "is not repeatable: its second run " + strings.TrimPrefix(failure, prefix)
			} else {
				second, err := initTreeState(repo, gitDir, clone)
				if err != nil {
					return err
				}
				if !initSameState(first, second) {
					failure = fmt.Sprintf("%s (%s) is not repeatable: its second run changed %s", name, cmd, initPathList(initStateDiff(first, second)))
				}
			}
			if failure != "" {
				initShowOutput(s, again.Output)
				res.leftOut = append(res.leftOut, failure)
				return restore()
			}
			for _, check := range res.checks {
				timeout, capped, ok := budget.limit()
				if !ok {
					log.budgetStopped = true
					res.leftOut = append(res.leftOut, budget.unverified(name, cmd))
					return restore()
				}
				s.Progress(fmt.Sprintf("kogen: checking %s after %s: %s", check.Name, name, check.Run))
				r, err := initRerunCheck(s, in, repo, gitDir, clone, tracked, check, fmt.Sprintf("%s after %s", check.Name, name), timeout, capped, log)
				if err != nil {
					return err
				}
				if failure := budget.failure(check.Name, check.Run, r, capped); failure != "" {
					initShowOutput(s, r.Output)
					failure = strings.TrimPrefix(failure, fmt.Sprintf("%s (%s) ", check.Name, check.Run))
					res.leftOut = append(res.leftOut, fmt.Sprintf("%s (%s) breaks check %s (%s): %s", name, cmd, check.Name, check.Run, failure))
					return restore()
				}
			}
			res.fix = append(res.fix, cmd)
			return nil
		}()
		if err != nil {
			return res, err
		}
	}
	if log.budgetStopped {
		s.Progress(initBudgetLine(log.runs, initDurationText(initVerifyLimit)))
	}
	return res, nil
}

// initSnapshotCopy saves the whole init copy under backup and returns a function that
// puts the copy back exactly as saved. Call it at most once.
func initSnapshotCopy(clone, backup string) (restore func() error, err error) {
	archive := filepath.Join(backup, "tree.tar")
	if output, err := exec.Command("tar", "-cf", archive, "-C", clone, ".").CombinedOutput(); err != nil {
		return nil, fmt.Errorf("snapshotting setup copy: %w: %s", err, output)
	}
	if err := os.Mkdir(filepath.Join(backup, "tree"), 0o700); err != nil {
		return nil, err
	}
	if output, err := exec.Command("tar", "-xpf", archive, "-C", filepath.Join(backup, "tree")).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("snapshotting setup copy: %w: %s", err, output)
	}
	return func() error {
		if err := os.RemoveAll(clone); err != nil {
			return err
		}
		return os.Rename(filepath.Join(backup, "tree"), clone)
	}, nil
}

// initStateDiff lists, sorted, the paths whose state differs between two tree states.
func initStateDiff(a, b map[string]string) []string {
	var changed []string
	for p, v := range a {
		if w, ok := b[p]; !ok || w != v {
			changed = append(changed, p)
		}
	}
	for p := range b {
		if _, ok := a[p]; !ok {
			changed = append(changed, p)
		}
	}
	sort.Strings(changed)
	return changed
}

// initCheckDirs retains empty nonignored directories without traversing ignored dependencies.
func initCheckDirs(repo *git.Repo, gitDir, clone string) ([]string, []string, error) {
	r, err := repo.Observing().RunEnv([]string{"GIT_OPTIONAL_LOCKS=0"},
		"--git-dir="+gitDir, "--work-tree="+clone, "status", "--porcelain=v1", "-z", "--ignored", "--untracked-files=all")
	if err != nil {
		return nil, nil, err
	}
	if r.Status != 0 {
		return nil, nil, fmt.Errorf("git status in the init copy failed (status %d): %s", r.Status, strings.TrimSpace(r.Stderr))
	}
	ignored := map[string]bool{}
	var excluded []string
	for _, entry := range strings.Split(r.Stdout, "\x00") {
		if strings.HasPrefix(entry, "!! ") {
			ignored[strings.TrimSuffix(entry[3:], "/")] = true
			excluded = append(excluded, entry[3:])
		}
	}
	var dirs []string
	err = filepath.WalkDir(clone, func(name string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() || name == clone {
			return nil
		}
		rel, err := filepath.Rel(clone, name)
		if err != nil {
			return err
		}
		if rel == ".git" {
			return filepath.SkipDir
		}
		if ignored[filepath.ToSlash(rel)] {
			return filepath.SkipDir
		}
		dirs = append(dirs, rel)
		return nil
	})
	return dirs, excluded, err
}

func initTrackedChanged(tracked []string, before, after map[string]initSavedFile) []string {
	var changed []string
	for _, p := range tracked {
		a, b := before[p], after[p]
		if a.exists != b.exists || a.mode != b.mode || !bytes.Equal(a.data, b.data) {
			changed = append(changed, p)
		}
	}
	sort.Strings(changed)
	return changed
}

func initRestoreTracked(clone string, snapshot map[string]initSavedFile, changed []string) error {
	for _, p := range changed {
		// A command may replace a tracked file's parent directory with a file.
		for dir := filepath.Dir(p); dir != "."; dir = filepath.Dir(dir) {
			name := filepath.Join(clone, dir)
			if st, err := os.Lstat(name); err == nil && !st.IsDir() {
				if err := os.RemoveAll(name); err != nil {
					return err
				}
			}
		}
		if err := snapshot[p].restore(filepath.Join(clone, p)); err != nil {
			return err
		}
	}
	return nil
}

// initPathList renders changed paths for a left-out entry: at most five, then
// how many more there are.
func initPathList(paths []string) string {
	const shown = 5
	if len(paths) <= shown {
		return strings.Join(paths, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(paths[:shown], ", "), len(paths)-shown)
}

type initSavedFile struct {
	mode   os.FileMode
	data   []byte
	exists bool
}

func initTrackedSnapshot(clone string, tracked []string) (map[string]initSavedFile, error) {
	files := make(map[string]initSavedFile, len(tracked))
	for _, p := range tracked {
		name := filepath.Join(clone, p)
		st, err := os.Lstat(name)
		if os.IsNotExist(err) || errors.Is(err, syscall.ENOTDIR) {
			continue
		}
		if err != nil {
			return nil, err
		}
		f := initSavedFile{mode: st.Mode(), exists: true}
		if st.Mode()&os.ModeSymlink != 0 {
			link, err := os.Readlink(name)
			if err != nil {
				return nil, err
			}
			f.data = []byte(link)
		} else if st.Mode().IsRegular() {
			f.data, err = os.ReadFile(name)
			if err != nil {
				return nil, err
			}
		}
		files[p] = f
	}
	return files, nil
}

func (f initSavedFile) restore(name string) error {
	if err := os.RemoveAll(name); err != nil {
		return err
	}
	if !f.exists {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		return err
	}
	if f.mode&os.ModeSymlink != 0 {
		return os.Symlink(string(f.data), name)
	}
	return os.WriteFile(name, f.data, f.mode.Perm())
}

func initSameState(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for p, v := range a {
		if w, ok := b[p]; !ok || w != v {
			return false
		}
	}
	return true
}

// initTreeState lists the paths of the copy that differ from HEAD (by the repository's own
// ignore rules) with their digests.
func initTreeState(repo *git.Repo, gitDir, clone string) (map[string]string, error) {
	r, err := repo.Observing().RunEnv([]string{"GIT_OPTIONAL_LOCKS=0"},
		"--git-dir="+gitDir, "--work-tree="+clone, "--no-optional-locks", "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	if r.Status != 0 {
		return nil, fmt.Errorf("git status in the init copy failed (status %d): %s", r.Status, strings.TrimSpace(r.Stderr))
	}
	state := map[string]string{}
	for _, entry := range strings.Split(r.Stdout, "\x00") {
		if len(entry) < 3 || entry[2] != ' ' {
			continue
		}
		p := entry[3:]
		digest := "absent"
		file := filepath.Join(clone, p)
		if st, err := os.Lstat(file); err == nil && st.Mode().IsRegular() {
			if data, err := os.ReadFile(file); err == nil {
				sum := sha256.Sum256(data)
				digest = "sha256:" + hex.EncodeToString(sum[:])
			}
		}
		state[p] = digest
	}
	return state, nil
}

func initIsRegularFile(p string) bool {
	if p == "" {
		return false
	}
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular()
}

func initIsExecutableFile(p string) bool {
	if p == "" {
		return false
	}
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular() && st.Mode().Perm()&0111 != 0
}

func initLookPath(pathEnv, name string) string {
	for _, dir := range filepath.SplitList(pathEnv) {
		if dir == "" {
			continue
		}
		candidate := filepath.Join(dir, name)
		if initIsExecutableFile(candidate) {
			return candidate
		}
	}
	return ""
}

func initKogenRoots(s *sys.Session, home string) []string {
	var roots []string
	add := func(r string) {
		if r == "" {
			return
		}
		r = filepath.Clean(r)
		if !slices.Contains(roots, r) {
			roots = append(roots, r)
		}
	}
	if bin := initLookPath(s.Getenv("PATH"), "kogen"); bin != "" {
		if real, err := filepath.EvalSymlinks(bin); err == nil {
			add(filepath.Dir(filepath.Dir(real)))
		}
	}
	if home != "" {
		add(filepath.Join(home, ".local", "share", "kogen", "qualified", "current", "lib", "kogen"))
		add(filepath.Join(home, ".local", "lib", "kogen"))
	}
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			add(filepath.Dir(filepath.Dir(real)))
		}
	}
	return roots
}

func initResolveTools(s *sys.Session, in InitInput) verify.Tools {
	tools := in.Tools
	if tools.Node == "" {
		tools.Node = s.Getenv("KOGEN_NODE")
	}
	if tools.Cucumber == "" {
		tools.Cucumber = s.Getenv("KOGEN_CUCUMBER")
	}
	stale := ""
	if tools.Node == "" || tools.Cucumber == "" {
		home := in.Home
		if home == "" {
			home = s.Getenv("HOME")
		}
		for _, root := range initKogenRoots(s, home) {
			if tools.Cucumber == "" {
				cucumber := filepath.Join(root, "lib", "cucumber", "node_modules")
				if initIsRegularFile(filepath.Join(cucumber, "@cucumber", "cucumber", "bin", "cucumber.js")) {
					tools.Cucumber = cucumber
				}
			}
			if tools.Node == "" {
				if data, err := os.ReadFile(filepath.Join(root, "node-path")); err == nil {
					if node := strings.TrimSpace(string(data)); initIsExecutableFile(node) {
						tools.Node = node
					} else if stale == "" {
						stale = node
					}
				}
			}
		}
	}
	if tools.Node == "" {
		tools.Node = initLookPath(s.Getenv("PATH"), "node")
	}
	if tools.Node == "" {
		tools.Node = stale
	}
	return tools
}

func initAcceptanceError(detail, output string) error {
	e := sys.Fail("environment", "acceptance_unavailable", detail, 3)
	if strings.TrimSpace(output) != "" {
		e.Lines = initOutputTail(output)
	}
	return e
}

func initParseNodeMajor(out string) (string, int, bool) {
	line := strings.TrimSpace(strings.SplitN(strings.TrimSpace(out), "\n", 2)[0])
	raw := strings.TrimPrefix(line, "v")
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return "", 0, false
	}
	patch := strings.SplitN(parts[2], "-", 2)[0]
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	pnum, err3 := strconv.Atoi(patch)
	if err1 != nil || err2 != nil || err3 != nil || major < 0 || minor < 0 || pnum < 0 {
		return "", 0, false
	}
	return line, major, true
}

func initCheckNode(ctx context.Context, s *sys.Session, node string) error {
	if node == "" {
		return initAcceptanceError("acceptance runner requires Node 22 or later, which was not found; install Kogen or install Node 22 or later on PATH, then rerun kogen init", "")
	}
	if !initIsExecutableFile(node) {
		return initAcceptanceError("acceptance runner requires executable Node 22 or later at "+node+"; reinstall Kogen, then rerun kogen init", "")
	}
	res, err := s.RunContext(ctx, initShellQuote(node)+" --version", os.TempDir(), sys.Options{Timeout: initExecTimeout, KillGroupOnExit: true})
	if err != nil {
		return err
	}
	if res.TimedOut {
		return initAcceptanceError("acceptance runner got no answer from Node at "+node+" --version after "+initDurationText(initExecTimeout)+"; reinstall Kogen, then rerun kogen init", res.Output)
	}
	if res.Status != 0 {
		return initAcceptanceError("acceptance runner could not run Node at "+node+"; reinstall Kogen, then rerun kogen init", res.Output)
	}
	trimmed := strings.TrimSpace(res.Output)
	ver, major, ok := initParseNodeMajor(trimmed)
	if !ok {
		return initAcceptanceError("acceptance runner requires Node 22 or later at "+node+", got unexpected version output "+strconv.Quote(initOneLine(trimmed))+"; reinstall Kogen, then rerun kogen init", "")
	}
	if major < 22 {
		return initAcceptanceError("acceptance runner requires Node 22 or later, found "+ver+" at "+node+"; reinstall Kogen or install Node 22 or later, then rerun kogen init", "")
	}
	return nil
}

func initCheckRunnerTools(ctx context.Context, s *sys.Session, tools verify.Tools, runner project.Runner) error {
	if err := initCheckNode(ctx, s, tools.Node); err != nil {
		return err
	}
	if runner == project.KogenRunner && tools.Cucumber == "" {
		return initAcceptanceError("acceptance runner requires Kogen's Cucumber package, which was not found; install Kogen or set KOGEN_CUCUMBER, then rerun kogen init", "")
	}
	return nil
}

func initPreflightAcceptance(ctx context.Context, s *sys.Session, tools verify.Tools, root, runner, bindings string) error {
	if runner != "" {
		return initCheckRunnerTools(ctx, s, tools, project.ProjectRunner)
	}
	if bindings == "" {
		if reason := initBridgeConflict(root); reason != "" {
			return initAcceptanceError(reason, "")
		}
	}
	return initCheckRunnerTools(ctx, s, tools, project.KogenRunner)
}

func initRunnerFailure(tools verify.Tools, clone, stepsDir string, runner project.Runner, reason, output string) error {
	if reason != "the runner check wrote no report" {
		if runner == project.ProjectRunner {
			if !initIsRegularFile(filepath.Join(clone, "node_modules", "@cucumber", "cucumber", "bin", "cucumber.js")) {
				return initAcceptanceError("acceptance runner requires node_modules/@cucumber/cucumber/bin/cucumber.js, which is missing after setup; install dependencies through a lockfile or setup command, then rerun kogen init", output)
			}
		} else if !initIsRegularFile(filepath.Join(tools.Cucumber, "@cucumber", "cucumber", "bin", "cucumber.js")) {
			return initAcceptanceError("acceptance runner requires @cucumber/cucumber in "+tools.Cucumber+", which is missing; reinstall Kogen or set KOGEN_CUCUMBER, then rerun kogen init", output)
		}
	}
	if runner == project.ProjectRunner {
		return initAcceptanceError("acceptance runner for "+stepsDir+" failed ("+reason+"); fix the project's Cucumber setup or step files in "+stepsDir+", then rerun kogen init", output)
	}
	return initAcceptanceError("acceptance runner for "+stepsDir+" failed ("+reason+"); reinstall Kogen or fix the step files in "+stepsDir+", then rerun kogen init", output)
}

func initExistingRunner(ctx context.Context, s *sys.Session, in InitInput, clone, stepsDir string, res *initResult) error {
	if err := initCheckRunnerTools(ctx, s, in.Tools, project.ProjectRunner); err != nil {
		return err
	}
	run := project.AcceptanceCommand(stepsDir, project.ProjectRunner)
	reason, output, err := verify.RunnerCheck(ctx, s, in.Tools, clone, run)
	if err != nil {
		return err
	}
	if reason != "" {
		return initRunnerFailure(in.Tools, clone, stepsDir, project.ProjectRunner, reason, output)
	}
	res.acceptance = &project.Acceptance{Run: run, StepsDir: stepsDir}
	res.how = "existing Cucumber runner, steps in " + stepsDir
	return nil
}

// initSpecBindings keeps an established bindings directory as the acceptance steps directory:
// the bridge runs Kogen's own Cucumber on it and nothing is written beside it.
func initSpecBindings(ctx context.Context, s *sys.Session, in InitInput, clone, stepsDir string, res *initResult) error {
	if err := initCheckRunnerTools(ctx, s, in.Tools, project.KogenRunner); err != nil {
		return err
	}
	run := project.AcceptanceCommand(stepsDir, project.KogenRunner)
	reason, output, err := verify.RunnerCheck(ctx, s, in.Tools, clone, run)
	if err != nil {
		return err
	}
	if reason != "" {
		return initRunnerFailure(in.Tools, clone, stepsDir, project.KogenRunner, reason, output)
	}
	res.acceptance = &project.Acceptance{Run: run, StepsDir: stepsDir}
	res.how = "existing bindings, steps in " + stepsDir
	return nil
}

// initBridgeConflict says why the bridge README cannot be added under any of the bases (the
// verification copy and the project folder), or "" when the path is free (or holds exactly the
// bridge's own README) and its parents are directories. Nothing is written.
func initBridgeConflict(bases ...string) string {
	for _, base := range bases {
		parentsExist := true
		for _, dir := range []string{"features", "features/steps"} {
			st, err := os.Lstat(filepath.Join(base, dir))
			if err != nil && os.IsNotExist(err) {
				parentsExist = false // nothing below an absent directory exists either
				break
			}
			if err != nil || !st.IsDir() {
				return dir + " is not a usable directory for the acceptance bridge; remove or rename " + dir + ", then rerun kogen init"
			}
		}
		if !parentsExist {
			continue
		}
		if st, err := os.Lstat(filepath.Join(base, initStepsReadmePath)); err == nil {
			if st.Mode().IsRegular() {
				// Adding the bridge replaces nothing when the file is already the bridge's README.
				if got, rerr := os.ReadFile(filepath.Join(base, initStepsReadmePath)); rerr == nil && string(got) == initStepsReadme {
					continue
				}
			}
			return initStepsReadmePath + " already exists with other content, blocking the acceptance bridge; remove or move it, then rerun kogen init"
		} else if !os.IsNotExist(err) {
			return initStepsReadmePath + " cannot be inspected for the acceptance bridge; fix its permissions or remove it, then rerun kogen init"
		}
	}
	return ""
}

func initAddBridge(ctx context.Context, s *sys.Session, in InitInput, root, clone string, res *initResult) error {
	if reason := initBridgeConflict(clone, root); reason != "" {
		return initAcceptanceError(reason, "")
	}
	if err := initCheckRunnerTools(ctx, s, in.Tools, project.KogenRunner); err != nil {
		return err
	}
	if _, err := os.Lstat(filepath.Join(clone, initStepsReadmePath)); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Join(clone, "features/steps"), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(clone, initStepsReadmePath), []byte(initStepsReadme), 0o644); err != nil {
			return err
		}
	}
	run := project.AcceptanceCommand("features/steps", project.KogenRunner)
	reason, output, err := verify.RunnerCheck(ctx, s, in.Tools, clone, run)
	if err != nil {
		return err
	}
	if reason != "" {
		return initRunnerFailure(in.Tools, clone, "features/steps", project.KogenRunner, reason, output)
	}
	res.acceptance = &project.Acceptance{Run: run, StepsDir: "features/steps"}
	res.how = "Cucumber bridge added in features/steps"
	_, statErr := os.Lstat(filepath.Join(root, initStepsReadmePath))
	res.bridgeFile = os.IsNotExist(statErr) // an identical README already there stays untouched
	return nil
}

// ---- writing and committing ----

func initWriteFiles(repo *git.Repo, root, head, config string, files map[string]string) error {
	if err := os.MkdirAll(filepath.Join(root, ".kogen"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, project.ConfigPath), []byte(config), 0o644); err != nil {
		return err
	}
	var committed string
	if head != "" {
		committed, _ = repo.Show(head, ".gitignore")
	} else {
		committed = initRead(filepath.Join(root, ".gitignore"))
	}
	gitignore := initWithLine(initWithLine(committed, initIgnore), initRunsIgnore)
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(gitignore), 0o644); err != nil {
		return err
	}
	for _, dir := range []string{"spec/prose", "spec/features"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			return err
		}
	}
	names := make([]string, 0, len(files))
	for p := range files {
		names = append(names, p)
	}
	sort.Strings(names)
	for _, p := range names {
		file := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(file, []byte(files[p]), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func initWithLine(text, line string) string {
	switch {
	case slices.Contains(strings.Split(text, "\n"), line):
		return text
	case text == "" || strings.HasSuffix(text, "\n"):
		return text + line + "\n"
	}
	return text + "\n" + line + "\n"
}

func initRead(file string) string {
	b, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	return string(b)
}

// initCommit is a plain git commit of exactly these paths; head is "" before the first commit.
func initCommit(s *sys.Session, repo *git.Repo, paths []string, head string) (string, error) {
	if err := initRecordRecovery(repo, paths); err != nil {
		return "", err
	}
	subject := "Initial commit"
	if head != "" {
		subject = "Add Kogen configuration"
	}
	return repo.CommitPaths(s, subject, paths, head != "")
}

func initShellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// ---- Mix verification settings ----
//
// The Elixir Kogen parses the committed mix.exs without evaluating it and asks whether its
// project settings or aliases define verification. The scanner below reads the same facts
// from a token stream: it finds the zero-argument `def`/`defp` functions, takes the last
// expression of each body and, when that is a literal keyword list, its keys and values.
// Comments, strings, sigils and heredocs never count.

type initKind int

const (
	initIdent initKind = iota
	initKwKey          // `key:`; text is the key
	initAtom
	initStr
	initNum
	initOp
	initPunct
	initNL
)

type initTok struct {
	kind initKind
	text string
}

func (t initTok) is(kind initKind, text string) bool { return t.kind == kind && t.text == text }

func (t initTok) opens() bool {
	return t.kind == initPunct && (t.text == "(" || t.text == "[" || t.text == "{" || t.text == "<<") ||
		t.kind == initIdent && (t.text == "do" || t.text == "fn")
}

func (t initTok) closes() bool {
	return t.kind == initPunct && (t.text == ")" || t.text == "]" || t.text == "}" || t.text == ">>") ||
		t.is(initIdent, "end")
}

func initIsIdentStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

func initIsIdentChar(c byte) bool { return initIsIdentStart(c) || c >= '0' && c <= '9' || c == '@' }

const initOpChars = "+-*/<>=!&|^~@%\\"

// initSkipQuoted returns the index after the string that starts at src[i] (a quote), or -1.
func initSkipQuoted(src string, i int, interpolate bool) int {
	quote := src[i]
	if strings.HasPrefix(src[i:], strings.Repeat(string(quote), 3)) {
		return initSkipHeredoc(src, i, quote, interpolate)
	}
	return initSkipUntil(src, i+1, quote, interpolate)
}

// initSkipUntil finds the unescaped closer from j on.
func initSkipUntil(src string, j int, closer byte, interpolate bool) int {
	for j < len(src) {
		switch {
		case src[j] == '\\':
			j += 2
		case interpolate && src[j] == '#' && j+1 < len(src) && src[j+1] == '{':
			if j = initSkipInterpolation(src, j+2); j < 0 {
				return -1
			}
		case src[j] == closer:
			return j + 1
		default:
			j++
		}
	}
	return -1
}

func initSkipInterpolation(src string, j int) int {
	depth := 1
	for j < len(src) {
		switch src[j] {
		case '{':
			depth++
			j++
		case '}':
			depth--
			j++
			if depth == 0 {
				return j
			}
		case '"', '\'':
			if j = initSkipQuoted(src, j, true); j < 0 {
				return -1
			}
		default:
			j++
		}
	}
	return -1
}

// initSkipHeredoc handles `"""` and `”'`: the text ends at a line that starts, after
// white space, with the closing triple quote.
func initSkipHeredoc(src string, i int, quote byte, interpolate bool) int {
	closer := strings.Repeat(string(quote), 3)
	j := i + 3
	for j < len(src) {
		switch {
		case src[j] == '\\':
			j += 2
		case interpolate && src[j] == '#' && j+1 < len(src) && src[j+1] == '{':
			if j = initSkipInterpolation(src, j+2); j < 0 {
				return -1
			}
		case src[j] == '\n':
			k := j + 1
			for k < len(src) && (src[k] == ' ' || src[k] == '\t') {
				k++
			}
			if strings.HasPrefix(src[k:], closer) {
				return k + 3
			}
			j++
		default:
			j++
		}
	}
	return -1
}

// initSkipSigil returns the index after the sigil at src[i] == '~', or -1 when it is not one.
func initSkipSigil(src string, i int) int {
	j := i + 1
	if j >= len(src) {
		return -1
	}
	lower := src[j] >= 'a' && src[j] <= 'z'
	switch {
	case lower:
		j++
	case src[j] >= 'A' && src[j] <= 'Z':
		for j < len(src) && src[j] >= 'A' && src[j] <= 'Z' {
			j++
		}
	default:
		return -1
	}
	if j >= len(src) {
		return -1
	}
	open := src[j]
	closer := map[byte]byte{'(': ')', '[': ']', '{': '}', '<': '>'}[open]
	switch open {
	case '/', '|', '"', '\'', '(', '[', '{', '<':
	default:
		return -1
	}
	if closer == 0 {
		closer = open
	}
	var end int
	if (open == '"' || open == '\'') && strings.HasPrefix(src[j:], strings.Repeat(string(open), 3)) {
		end = initSkipHeredoc(src, j, open, lower)
	} else {
		end = initSkipSigilBody(src, j+1, closer, lower)
	}
	if end < 0 {
		return -1
	}
	for end < len(src) && (src[end] >= 'a' && src[end] <= 'z' || src[end] >= 'A' && src[end] <= 'Z') {
		end++
	}
	return end
}

func initSkipSigilBody(src string, j int, closer byte, interpolate bool) int {
	for j < len(src) {
		switch {
		case src[j] == '\\' && (interpolate || j+1 < len(src) && src[j+1] == closer):
			j += 2
		case interpolate && src[j] == '#' && j+1 < len(src) && src[j+1] == '{':
			if j = initSkipInterpolation(src, j+2); j < 0 {
				return -1
			}
		case src[j] == closer:
			return j + 1
		default:
			j++
		}
	}
	return -1
}

// initLex splits Elixir source into tokens; false when a string or sigil does not end.
func initLex(src string) ([]initTok, bool) {
	var toks []initTok
	emit := func(kind initKind, text string) { toks = append(toks, initTok{kind, text}) }
	n := len(src)
	for i := 0; i < n; {
		c := src[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case c == '\n':
			emit(initNL, "")
			i++
		case c == '#':
			for i < n && src[i] != '\n' {
				i++
			}
		case c == '"' || c == '\'':
			j := initSkipQuoted(src, i, true)
			if j < 0 {
				return nil, false
			}
			if c == '"' && j < n && src[j] == ':' && (j+1 >= n || src[j+1] != ':') && !strings.HasPrefix(src[i:], `"""`) {
				emit(initKwKey, strings.Trim(src[i:j], `"`))
				j++
			} else {
				emit(initStr, src[i:j])
			}
			i = j
		case c == '~':
			if j := initSkipSigil(src, i); j >= 0 {
				emit(initStr, src[i:j])
				i = j
			} else {
				emit(initOp, "~")
				i++
			}
		case c == ':':
			switch {
			case i+1 < n && src[i+1] == ':':
				emit(initOp, "::")
				i += 2
			case i+1 < n && src[i+1] == '"':
				j := initSkipQuoted(src, i+1, true)
				if j < 0 {
					return nil, false
				}
				emit(initAtom, strings.Trim(src[i+1:j], `"`))
				i = j
			case i+1 < n && initIsIdentStart(src[i+1]):
				j := i + 1
				for j < n && initIsIdentChar(src[j]) {
					j++
				}
				if j < n && (src[j] == '?' || src[j] == '!') {
					j++
				}
				emit(initAtom, src[i+1:j])
				i = j
			case i+1 < n && strings.IndexByte(initOpChars, src[i+1]) >= 0:
				j := i + 1
				for j < n && strings.IndexByte(initOpChars, src[j]) >= 0 {
					j++
				}
				emit(initAtom, src[i+1:j])
				i = j
			default:
				emit(initOp, ":")
				i++
			}
		case c >= '0' && c <= '9':
			j := i
			if c == '0' && i+1 < n && strings.IndexByte("xXbBoO", src[i+1]) >= 0 {
				j += 2
				for j < n && (initIsIdentChar(src[j])) {
					j++
				}
			} else {
				for j < n && (src[j] >= '0' && src[j] <= '9' || src[j] == '_') {
					j++
				}
				if j+1 < n && src[j] == '.' && src[j+1] >= '0' && src[j+1] <= '9' {
					j++
					for j < n && (src[j] >= '0' && src[j] <= '9' || src[j] == '_') {
						j++
					}
				}
				if j < n && (src[j] == 'e' || src[j] == 'E') {
					k := j + 1
					if k < n && (src[k] == '+' || src[k] == '-') {
						k++
					}
					if k < n && src[k] >= '0' && src[k] <= '9' {
						for k < n && src[k] >= '0' && src[k] <= '9' {
							k++
						}
						j = k
					}
				}
			}
			emit(initNum, src[i:j])
			i = j
		case c == '?' && i+1 < n && src[i+1] != ' ' && src[i+1] != '\n' && src[i+1] != '\t':
			_, size := utf8.DecodeRuneInString(src[i+1:])
			j := i + 1 + size
			if src[i+1] == '\\' && j < n {
				_, size = utf8.DecodeRuneInString(src[j:])
				j += size
			}
			emit(initNum, src[i:j])
			i = j
		case initIsIdentStart(c):
			j := i
			for j < n && initIsIdentChar(src[j]) {
				j++
			}
			if j < n && (src[j] == '?' || src[j] == '!') && !(j+1 < n && src[j+1] == '=') {
				j++
			}
			text := src[i:j]
			if j < n && src[j] == ':' && (j+1 >= n || src[j+1] != ':') {
				emit(initKwKey, text)
				j++
			} else {
				emit(initIdent, text)
			}
			i = j
		case strings.IndexByte("()[]{},;.", c) >= 0:
			emit(initPunct, string(c))
			i++
		case c == '<' && strings.HasPrefix(src[i:], "<<") && !strings.HasPrefix(src[i:], "<<<"):
			emit(initPunct, "<<")
			i += 2
		case c == '>' && strings.HasPrefix(src[i:], ">>") && !strings.HasPrefix(src[i:], ">>>"):
			emit(initPunct, ">>")
			i += 2
		case strings.IndexByte(initOpChars, c) >= 0:
			j := i
			for j < n && strings.IndexByte(initOpChars, src[j]) >= 0 {
				j++
			}
			emit(initOp, src[i:j])
			i = j
		default:
			i++
		}
	}
	return toks, true
}

var initLeadingOps = []string{"|>", "++", "--", "<>", "&&", "||", "==", "!=", "===", "!==", "=~", "<=", ">=", "<", ">", "|", "=", "->"}

// initContinues says whether a newline between prev and next does not end the expression.
func initContinues(prev, next initTok) bool {
	switch {
	case prev.kind == initOp || prev.kind == initKwKey || prev.is(initPunct, ",") || prev.is(initPunct, "."):
		return true
	case prev.kind == initIdent && (prev.text == "and" || prev.text == "or" || prev.text == "when" || prev.text == "in" || prev.text == "not"):
		return true
	case next.kind == initOp && slices.Contains(initLeadingOps, next.text):
		return true
	case next.kind == initIdent && (next.text == "and" || next.text == "or" || next.text == "when" || next.text == "in"):
		return true
	case next.is(initPunct, "."):
		return true
	}
	return false
}

// initSplit splits tokens into expressions at the separators of depth 0 (`;` and line ends
// that do not continue the expression); newlines inside brackets and blocks are dropped. It
// stops at an unmatched closer.
func initSplit(toks []initTok) [][]initTok {
	var out [][]initTok
	var cur []initTok
	depth := 0
	flush := func() {
		if len(cur) > 0 {
			out = append(out, cur)
			cur = nil
		}
	}
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		switch {
		case t.kind == initNL:
			if depth > 0 || len(cur) == 0 {
				continue
			}
			j := i + 1
			for j < len(toks) && toks[j].kind == initNL {
				j++
			}
			if j < len(toks) && !initContinues(cur[len(cur)-1], toks[j]) {
				flush()
			}
		case t.is(initPunct, ";") && depth == 0:
			flush()
		default:
			if t.closes() {
				if depth == 0 {
					flush()
					return out
				}
				depth--
			} else if t.opens() {
				depth++
			}
			cur = append(cur, t)
		}
	}
	flush()
	return out
}

// initMatching is the index of the closer matching the opener at toks[i], or -1.
func initMatching(toks []initTok, i int) int {
	depth := 0
	for j := i; j < len(toks); j++ {
		if toks[j].opens() {
			depth++
		} else if toks[j].closes() {
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}

// initDefinitions maps each zero-argument function of the source to its body's last
// expression; a later definition replaces an earlier one of the same name.
func initDefinitions(toks []initTok) map[string][]initTok {
	defs := map[string][]initTok{}
	skipNL := func(j int) int {
		for j < len(toks) && toks[j].kind == initNL {
			j++
		}
		return j
	}
	for i := 0; i < len(toks); i++ {
		if t := toks[i]; t.kind != initIdent || (t.text != "def" && t.text != "defp") || i > 0 && toks[i-1].is(initPunct, ".") {
			continue
		}
		j := i + 1
		if j >= len(toks) || toks[j].kind != initIdent {
			continue
		}
		name := toks[j].text
		j++
		if j+1 < len(toks) && toks[j].is(initPunct, "(") && toks[j+1].is(initPunct, ")") {
			j += 2
		}
		j = skipNL(j)
		switch {
		case j < len(toks) && toks[j].is(initIdent, "do"):
			end := initMatching(toks, j)
			if end < 0 {
				continue
			}
			body := toks[j+1 : end]
			if initHasClause(body) {
				continue
			}
			if exprs := initSplit(body); len(exprs) > 0 {
				defs[name] = exprs[len(exprs)-1]
			} else {
				defs[name] = nil
			}
		case j+1 < len(toks) && toks[j].is(initPunct, ",") && toks[skipNL(j+1)].is(initKwKey, "do"):
			start := skipNL(j+1) + 1
			if exprs := initSplit(toks[start:]); len(exprs) > 0 {
				defs[name] = exprs[0]
			} else {
				defs[name] = nil
			}
		}
	}
	return defs
}

// initHasClause reports a depth-0 rescue, catch, else or after in a do block body, which
// makes the function more than `[do: body]`.
func initHasClause(body []initTok) bool {
	depth := 0
	for _, t := range body {
		switch {
		case t.opens():
			depth++
		case t.closes():
			depth--
		case depth == 0 && t.kind == initIdent && (t.text == "rescue" || t.text == "catch" || t.text == "else" || t.text == "after"):
			return true
		}
	}
	return false
}

type initPair struct {
	key   string
	value []initTok
}

// initKeywordBody is the pairs of an expression that is a literal keyword list (parentheses
// around it allowed); false for anything else.
func initKeywordBody(expr []initTok) ([]initPair, bool) {
	for len(expr) >= 2 && expr[0].is(initPunct, "(") && initMatching(expr, 0) == len(expr)-1 {
		expr = expr[1 : len(expr)-1]
	}
	if len(expr) < 2 || !expr[0].is(initPunct, "[") || initMatching(expr, 0) != len(expr)-1 {
		return nil, false
	}
	var pairs []initPair
	for _, elem := range initSplitCommas(expr[1 : len(expr)-1]) {
		switch {
		case elem[0].kind == initKwKey:
			pairs = append(pairs, initPair{elem[0].text, elem[1:]})
		case len(elem) >= 4 && elem[0].is(initPunct, "{") && initMatching(elem, 0) == len(elem)-1 &&
			elem[1].kind == initAtom && elem[2].is(initPunct, ","):
			pairs = append(pairs, initPair{elem[1].text, elem[3 : len(elem)-1]})
		default:
			return nil, false
		}
	}
	return pairs, true
}

// initSplitCommas splits at the commas of depth 0 and drops empty parts.
func initSplitCommas(toks []initTok) [][]initTok {
	var out [][]initTok
	var cur []initTok
	depth := 0
	for _, t := range toks {
		switch {
		case t.kind == initNL:
		case t.is(initPunct, ",") && depth == 0:
			if len(cur) > 0 {
				out = append(out, cur)
			}
			cur = nil
		default:
			if t.opens() {
				depth++
			} else if t.closes() {
				depth--
			}
			cur = append(cur, t)
		}
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

func initPairValue(pairs []initPair, key string) ([]initTok, bool) {
	for _, p := range pairs {
		if p.key == key {
			return p.value, true
		}
	}
	return nil, false
}

// initMixVerification reports whether the Mix source defines verification: project settings
// for compiler options, xref, dialyzer, credo or test discovery and coverage, or an alias
// that one of the checks invokes.
func initMixVerification(text string, checks []project.Check) bool {
	toks, ok := initLex(text)
	if !ok {
		return false
	}
	defs := initDefinitions(toks)
	proj, _ := initKeywordBody(defs["project"])

	var aliases []initPair
	if value, ok := initPairValue(proj, "aliases"); ok {
		name := ""
		switch {
		case len(value) == 1 && value[0].kind == initIdent:
			name = value[0].text
		case len(value) == 3 && value[0].kind == initIdent && value[1].is(initPunct, "(") && value[2].is(initPunct, ")"):
			name = value[0].text
		}
		if _, defined := defs[name]; name != "" && defined && !slices.Contains([]string{"true", "false", "nil"}, name) {
			aliases, _ = initKeywordBody(defs[name])
		} else {
			aliases, _ = initKeywordBody(value)
		}
	}
	for _, key := range []string{"elixirc_options", "xref", "dialyzer", "credo", "test_paths", "test_pattern", "test_load_filters", "test_ignore_filters", "test_coverage"} {
		if _, ok := initPairValue(proj, key); ok {
			return true
		}
	}
	for _, c := range checks {
		if m := initMixTaskRE.FindStringSubmatch(c.Run); m != nil {
			if _, ok := initPairValue(aliases, m[1]); ok {
				return true
			}
		}
	}
	return false
}
