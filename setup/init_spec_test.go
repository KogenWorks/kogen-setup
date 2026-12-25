package setup

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
)

// specFixture writes a small maintained spec: prose, a feature with its bindings, a Quint
// model and a replay driver beside it, with the given package.json and Makefile declarations.
func specFixture(f *initFx, pkg, makefile string) {
	f.write("README.md", "# app\n")
	f.write("package.json", pkg)
	if makefile != "" {
		f.write("Makefile", makefile)
	}
	f.write("test.js", "process.exit(0);\n")
	f.write("spec/README.md", "# spec\n")
	f.write("spec/behavior.feature", "Feature: Counter\n  Scenario: Reset\n")
	f.write("spec/steps/counter.js", "// bindings\n")
	f.write("spec/model.qnt", "module counter {\n  var n: int\n}\n")
	f.write("spec/replay.js", "// replay driver\n")
	f.commitAll("spec")
}

func TestInitRunsDriver(t *testing.T) {
	parallel(t)
	for _, tc := range []struct {
		command string
		want    bool
	}{
		{"uv run --locked spec/replay.py", true},
		{"uv run --frozen python spec/replay.py", true},
		{"uv run --locked python3 ./spec/replay.py", true},
		{"uv run --frozen spec/replay.py", true},
		{"uv run --locked python -u spec/replay.py", true},
		{"CI=1 uv run --locked spec/replay.py", true},
		{"env CI=1 uv run --frozen python spec/replay.py", true},
		{"uv run --locked", false},
		{"uv run --frozen", false},
		{"uv run --locked other.py spec/replay.py", false},
		{"uv run --frozen python other.py spec/replay.py", false},
		{"uv run --locked pytest spec/replay.py", false},
		{"echo uv run --locked spec/replay.py", false},
		{"uv sync --locked spec/replay.py", false},
		{"uv run --locked python -c spec/replay.py", false},
		{"uv run --frozen python -m spec/replay.py", false},
		{"uv run --no-sync spec/replay.py", false},
		{"uv run --locked --no-sync spec/replay.py", false},
		{"uv run --locked spec/missing.py", false},
		{"uv run --frozen spec/untracked.py", false},
		{"uv run spec/replay.py", true},
		{"uv run ./spec/replay.py", true},
		{"uv run python spec/replay.py", true},
		{"uv run python3 -u ./spec/replay.py", true},
		{"PYTHONPATH=src uv run spec/replay.py", true},
		{"env CI=1 uv run python spec/replay.py", true},
		{"echo uv run spec/replay.py", false},
		{"uv sync spec/replay.py", false},
		{"uv run", false},
		{"uv run scripts/other.py spec/replay.py", false},
		{"uv run python scripts/other.py spec/replay.py", false},
		{"uv run python -c spec/replay.py", false},
		{"uv run python -m spec/replay.py", false},
		{"python -m spec/replay.py", false},
		{"python -c spec/replay.py", false},
		{"python3 -m spec/replay.py", false},
		{"uv run python3 --check spec/replay.py", false},
		{"uv run python3 -n spec/replay.py", false},
		{"uv run spec/missing.py", false},
		{"uv run spec/untracked.py", false},
		{"node --import tsx spec/replay.ts", true},
		{"node --import=tsx spec/replay.ts", true},
		{"node -r dotenv/config spec/replay.js", true},
		{"node --require dotenv/config spec/replay.js", true},
		{"nodejs --import tsx --import other-loader -r dotenv/config spec/replay.ts", true},
		{"NODE_ENV=test node --import tsx spec/replay.ts", true},
		{"env CI=1 node -r ts-node/register ./spec/replay.ts", true},
		{"node -r spec/replay.js", false},
		{"node --require spec/replay.js", false},
		{"node --import spec/replay.ts other.js", false},
		{"node -r spec/replay.js other.js", false},
		{"node --import tsx --check spec/replay.ts", false},
		{"node -e spec/replay.js", false},
		{"node --eval code spec/replay.js", false},
		{"node -p spec/replay.js", false},
		{"node --print=code spec/replay.js", false},
		{"nodejs -e=code spec/replay.js", false},
		{"nodejs --eval=code spec/replay.js", false},
		{"nodejs -p=code spec/replay.js", false},
		{"nodejs --print code spec/replay.js", false},
		{"nodejs -pe code spec/replay.js", false},
		{"node -pe=code spec/replay.js", false},
		{"node --import tsx spec/missing.ts", false},
		{"node --import tsx spec/untracked.ts", false},
		{"deno run spec/replay.ts", true},
		{"bun run spec/replay.ts", true},
		{"deno run --allow-read ./spec/replay.ts", true},
		{"bun run --silent spec/replay.ts", true},
		{"deno spec/replay.ts", true},
		{"bun spec/replay.ts", true},
		{"tsx spec/replay.ts", true},
		{"echo deno run spec/replay.ts", false},
		{"echo bun run spec/replay.ts", false},
		{"deno check spec/replay.ts", false},
		{"bun test spec/replay.ts", false},
		{"deno run scripts/other.ts", false},
		{"bun run scripts/other.ts", false},
		{"deno run spec/untracked.ts", false},
		{"bun run spec/untracked.ts", false},
		{"deno run --check spec/replay.ts", false},
		{"deno run -c spec/replay.ts", false},
		{"deno run -n spec/replay.ts", false},
		{"bun run --check spec/replay.ts", false},
		{"bun run -c spec/replay.ts", false},
		{"bun run -n spec/replay.ts", false},
		{"deno run other.ts spec/replay.ts", false},
		{"bun run other.ts spec/replay.ts", false},
		{"mix run spec/replay.exs", true},
		{"mix", false},
		{"mix run", false},
		{"mix run --no-start", false},
		{"mix run --no-start ./spec/replay.exs", true},
		{"elixir spec/replay.exs", true},
		{"echo mix run spec/replay.exs", false},
		{"mix run scripts/other.exs", false},
		{"mix run spec/untracked.exs", false},
		{"mix test spec/replay.exs", false},
		{"mix run --check spec/replay.exs", false},
		{"mix run -c spec/replay.exs", false},
		{"mix run -n spec/replay.exs", false},
		{"mix run other.exs spec/replay.exs", false},
		{"tests/replay/run.sh", true},
		{"./tests/replay/run.sh", true},
		{"sh tests/replay/run.sh", true},
		{"sh 'tests/replay/run.sh'", true},
		{"\t@sh tests/replay/run.sh", true},
		{"node spec/replay.js", true},
		{"NODE_ENV=test node spec/replay.js", true},
		{"env CI=true node spec/replay.js", true},
		{"node --enable-source-maps spec/replay.js", true},
		{"NODE_ENV=test ./spec/replay.js", true},
		{"@CI=true env NODE_ENV=test node --enable-source-maps spec/replay.js", true},
		{"node --check spec/replay.js", false},
		{"node --enable-source-maps -c spec/replay.js", false},
		{"sh -n tests/replay/run.sh", false},
		{"NODE_ENV=test echo spec/replay.js", false},
		{"env CI=true echo spec/replay.js", false},
		{"node other.js spec/replay.js", false},
		{"echo tests/replay/run.sh", false},
		{"printf '%s\\n' tests/replay/run.sh", false},
		{"# sh tests/replay/run.sh", false},
		{"echo starting # sh tests/replay/run.sh", false},
		{"echo 'starting; sh tests/replay/run.sh'", false},
		{"printf '%s\\n' \"starting && sh tests/replay/run.sh\"", false},
		{"echo starting tests/replay/run.sh && sh tests/replay/run.sh", true},
		{"printf '%s\\n' tests/replay/run.sh; tests/replay/run.sh", true},
		{"echo tests/replay/run.sh\n\tsh tests/replay/run.sh", true},
		{"false || sh tests/replay/run.sh", true},
		{"echo tests/replay/run.sh | sh tests/replay/run.sh", true},
		{"# tests/replay/run.sh\nsh tests/replay/run.sh", true},
		{"sh tests/replay/run.sh.other", false},
	} {
		t.Run(tc.command, func(t *testing.T) {
			if got := initRunsDriver(tc.command, []string{"tests/replay/run.sh", "spec/replay.js", "spec/replay.exs", "spec/replay.ts", "spec/replay.py"}); got != tc.want {
				t.Fatalf("initRunsDriver(%q) = %v, want %v", tc.command, got, tc.want)
			}
		})
	}
	for _, tc := range []struct {
		command string
		driver  string
		want    bool
	}{
		{"bash -o pipefail spec/replay.sh", "spec/replay.sh", true},
		{"sh -o errexit spec/replay.sh", "spec/replay.sh", true},
		{"dash -o errexit spec/replay.sh", "spec/replay.sh", true},
		{"zsh -o errexit spec/replay.sh", "spec/replay.sh", true},
		{"ksh -o errexit spec/replay.sh", "spec/replay.sh", true},
		{"bash +o pipefail spec/replay.sh", "spec/replay.sh", true},
		{"sh +o errexit spec/replay.sh", "spec/replay.sh", true},
		{"dash +o errexit spec/replay.sh", "spec/replay.sh", true},
		{"zsh +o errexit spec/replay.sh", "spec/replay.sh", true},
		{"ksh +o errexit spec/replay.sh", "spec/replay.sh", true},
		{"bash -o spec/replay.sh", "spec/replay.sh", false},
		{"bash +o spec/replay.sh", "spec/replay.sh", false},
		{"node -o errexit spec/replay.sh", "spec/replay.sh", false},
		{"node +o errexit spec/replay.sh", "spec/replay.sh", false},
		{"(cd . && node spec/replay.js)", "spec/replay.js", true},
		{"(sh spec/replay.sh)", "spec/replay.sh", true},
		{"(sh spec/replay.sh)>replay.log", "spec/replay.sh", true},
		{"node 'spec/replay(alt).js'", "spec/replay(alt).js", true},
		{`node "spec/replay(alt).js"`, "spec/replay(alt).js", true},
		{"node 'spec/replay.js(extra)'", "spec/replay.js", false},
		{`node "spec/replay.js(extra)"`, "spec/replay.js", false},
		{"echo ready # (node spec/replay.js)", "spec/replay.js", false},
		{`sh spec/replay\(alt\).sh`, "spec/replay(alt).sh", true},
	} {
		t.Run(tc.command, func(t *testing.T) {
			if got := initRunsDriver(tc.command, []string{tc.driver}); got != tc.want {
				t.Fatalf("initRunsDriver(%q, %q) = %v, want %v", tc.command, tc.driver, got, tc.want)
			}
		})
	}
}

func TestInitSpecDiscoveryFindsAssetsAndDeclaredReplayCommands(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initNothing())
	specFixture(f,
		`{"scripts":{"test":"node test.js","paths:check":"node spec/replay.js","printed":"echo spec/replay.js","commented":"# node spec/replay.js"}}`,
		"test:\n\tnode test.js\n\nverify-paths:\n\techo spec/replay.js\n\tnode spec/replay.js\n\nprinted:\n\tprintf '%s\\n' spec/replay.js\n\ncommented:\n\t# node spec/replay.js\n")
	repo, err := git.Open(f.repo, f.env)
	if err != nil {
		t.Fatal(err)
	}
	head := repo.Head()
	tracked, manifests, err := initTrackedManifests(repo, head)
	if err != nil {
		t.Fatal(err)
	}
	sp := initDiscoverSpec(repo, head, tracked, manifests)
	want := initSpec{
		prose:    []string{"spec/README.md"},
		features: []string{"spec/behavior.feature"},
		bindings: "spec/steps",
		models:   []string{"spec/model.qnt"},
		replay:   []string{"npm run paths:check", "make verify-paths"},
	}
	if !reflect.DeepEqual(sp, want) {
		t.Fatalf("discovery = %+v, want %+v", sp, want)
	}
	checks := sp.checks(true, []project.Check{{Name: "test", Run: "npm run test"}})
	wantChecks := []project.Check{
		{Name: "quint-typecheck", Run: `"$KOGEN_NODE" "$KOGEN_QUINT" typecheck 'spec/model.qnt'`},
		{Name: "paths-check", Run: "npm run paths:check"},
		{Name: "verify-paths", Run: "make verify-paths"},
	}
	if !reflect.DeepEqual(checks, wantChecks) {
		t.Fatalf("checks = %+v, want %+v", checks, wantChecks)
	}
	// An unavailable Quint tool leaves the typecheck out; the replay commands stay.
	if got := sp.checks(false, nil); !reflect.DeepEqual(got, wantChecks[1:]) {
		t.Fatalf("checks without quint = %+v", got)
	}
	// Discovery reads the committed tree, not the worktree.
	if err := os.Remove(filepath.Join(f.repo, "spec/model.qnt")); err != nil {
		t.Fatal(err)
	}
	f.write("spec/extra.qnt", "module extra {}\n")
	tracked, manifests, err = initTrackedManifests(repo, head)
	if err != nil {
		t.Fatal(err)
	}
	if again := initDiscoverSpec(repo, head, tracked, manifests); !reflect.DeepEqual(again, want) {
		t.Fatalf("discovery after worktree changes = %+v, want %+v", again, want)
	}
}

func TestInitSpecDiscoveryMixPackageScript(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initNothing())
	f.write("package.json", `{"scripts":{"verify-spec":"mix run spec/replay.exs"}}`)
	f.write("spec/model.qnt", "module counter {}\n")
	f.write("spec/replay.exs", "IO.puts(\"replayed\")\n")
	f.commitAll("spec")
	repo, err := git.Open(f.repo, f.env)
	if err != nil {
		t.Fatal(err)
	}
	head := repo.Head()
	tracked, manifests, err := initTrackedManifests(repo, head)
	if err != nil {
		t.Fatal(err)
	}
	sp := initDiscoverSpec(repo, head, tracked, manifests)
	if !reflect.DeepEqual(sp.replay, []string{"npm run verify-spec"}) {
		t.Fatalf("discovered replay commands: %v", sp.replay)
	}
	if !reflect.DeepEqual(sp.checks(false, nil), []project.Check{{Name: "verify-spec", Run: "npm run verify-spec"}}) {
		t.Fatalf("replay checks: %+v", sp.checks(false, nil))
	}
}

func TestInitSpecDiscoveryUvAndNodePackageScripts(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initNothing())
	f.write("package.json", `{"scripts":{"uv":"uv run python spec/replay.py","node":"node --import tsx spec/replay.ts","not-replay":"node -r spec/replay.ts"}}`)
	f.write("spec/model.qnt", "module counter {}\n")
	f.write("spec/replay.py", "replayed\n")
	f.write("spec/replay.ts", "replayed\n")
	f.commitAll("spec")
	repo, err := git.Open(f.repo, f.env)
	if err != nil {
		t.Fatal(err)
	}
	head := repo.Head()
	tracked, manifests, err := initTrackedManifests(repo, head)
	if err != nil {
		t.Fatal(err)
	}
	sp := initDiscoverSpec(repo, head, tracked, manifests)
	if !reflect.DeepEqual(sp.replay, []string{"npm run node", "npm run uv"}) {
		t.Fatalf("discovered replay commands: %v", sp.replay)
	}
	if !reflect.DeepEqual(sp.checks(false, nil), []project.Check{{Name: "node", Run: "npm run node"}, {Name: "uv", Run: "npm run uv"}}) {
		t.Fatalf("replay checks: %+v", sp.checks(false, nil))
	}
}

func TestInitSpecMissingReplayIsReportedOnItsOwn(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initNothing())
	f.program("npm", "case \"$*\" in\n  \"run test\") exit 0;;\nesac\nexit 3")
	f.tools.Quint = filepath.Join(f.bin, "node") // a readable tool: only the replay command is missing
	specFixture(f, `{"scripts":{"test":"node test.js"}}`, "")
	out, _ := f.mustRun()
	if !strings.Contains(out, "Note: no replay command is declared for spec/model.qnt") {
		t.Fatalf("stdout lacks the missing replay note:\n%s", out)
	}
	if strings.Contains(out, "unavailable") {
		t.Fatalf("stdout reports an unavailable tool beside the missing replay command:\n%s", out)
	}
	if strings.Contains(strings.ToLower(out), "qualified") {
		t.Fatalf("stdout reports qualified:\n%s", out)
	}
	for _, c := range f.config().Checks {
		if strings.Contains(c.Run, "replay") {
			t.Fatalf("a replay check was configured: %+v", c)
		}
	}
}

func TestInitSpecUnavailableQuintIsReportedOnItsOwn(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initNothing())
	f.program("npm", "case \"$*\" in\n  \"run test\"|\"run replay\") exit 0;;\nesac\nexit 3")
	specFixture(f, `{"scripts":{"test":"node test.js","replay":"node spec/replay.js"}}`, "")
	out, _ := f.mustRun()
	if !strings.Contains(out, "Note: the Quint tool is unavailable; the typecheck of spec/model.qnt was not run") {
		t.Fatalf("stdout lacks the unavailable tool note:\n%s", out)
	}
	if strings.Contains(out, "no replay command") {
		t.Fatalf("stdout reports a missing replay command beside the unavailable tool:\n%s", out)
	}
	if strings.Contains(strings.ToLower(out), "qualified") {
		t.Fatalf("stdout reports qualified:\n%s", out)
	}
	var runs []string
	for _, c := range f.config().Checks {
		runs = append(runs, c.Run)
		if strings.Contains(c.Run, "spec/model.qnt") {
			t.Fatalf("a typecheck was configured without the Quint tool: %+v", c)
		}
	}
	if !reflect.DeepEqual(runs, []string{"npm run test", "npm run replay"}) {
		t.Fatalf("configured checks %v", runs)
	}
}

func TestInitEstablishedReportsSpecInventoryAndUnavailableChecks(t *testing.T) {
	parallel(t)
	f := initNewFx(t, false)
	specFixture(f, `{"scripts":{"test":"node test.js"}}`, "")
	f.write(".kogen/project.yaml", project.Template())
	f.commitAll("configured")
	head := f.head()
	out, _ := f.mustRun()
	for _, text := range []string{"spec/README.md", "spec/behavior.feature", "spec/steps", "spec/model.qnt", "no replay command", "Quint tool is unavailable"} {
		if !strings.Contains(out, text) {
			t.Errorf("stdout lacks %q: %s", text, out)
		}
	}
	if f.head() != head || f.dirtyPaths() != "" || len(f.requests()) != 0 {
		t.Fatal("established init changed repository or requested a model")
	}
}

func TestInitSpecDiscoveryFindsSpecCheckWithoutQuint(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initNothing())
	f.write("spec/README.md", "# Specification\n")
	f.write("spec/app.feature", "Feature: Home\n  Scenario: Responds\n")
	f.write("spec/check.sh", "#!/bin/sh\necho '1 passed'\n")
	f.commitAll("spec")
	repo, err := git.Open(f.repo, f.env)
	if err != nil {
		t.Fatal(err)
	}
	head := repo.Head()
	tracked, manifests, err := initTrackedManifests(repo, head)
	if err != nil {
		t.Fatal(err)
	}
	sp := initDiscoverSpec(repo, head, tracked, manifests)
	want := initSpec{
		prose:    []string{"spec/README.md"},
		features: []string{"spec/app.feature"},
		check:    "sh spec/check.sh",
	}
	if !reflect.DeepEqual(sp, want) {
		t.Fatalf("discovery = %+v, want %+v", sp, want)
	}
	wantChecks := []project.Check{{Name: "spec", Run: "sh spec/check.sh"}}
	if got := sp.checks(false, nil); !reflect.DeepEqual(got, wantChecks) {
		t.Fatalf("checks = %+v, want %+v", got, wantChecks)
	}
}

func TestInitSpecCheckConfiguredInProjectYAML(t *testing.T) {
	parallel(t)
	t.Run("passing spec check is configured", func(t *testing.T) {
		f := initNewFx(t, true, initNothing())
		f.write("spec/README.md", "# Specification\n")
		f.write("spec/app.feature", "Feature: Home\n  Scenario: Responds\n")
		f.write("spec/check.sh", "#!/bin/sh\necho '1 passed'\n")
		f.commitAll("spec")
		out, _ := f.mustRun()
		if !strings.Contains(out, "Checks: spec\n") {
			t.Fatalf("stdout lacks Checks: spec:\n%s", out)
		}
		if !strings.Contains(out, "Spec: spec/README.md, spec/app.feature\n") {
			t.Fatalf("stdout lacks Spec line:\n%s", out)
		}
		want := []project.Check{{Name: "spec", Run: "sh spec/check.sh"}}
		if got := f.config().Checks; !reflect.DeepEqual(got, want) {
			t.Fatalf("configured checks = %+v, want %+v", got, want)
		}
	})
	t.Run("failing spec check is left out", func(t *testing.T) {
		f := initNewFx(t, true, initNothing())
		f.write("spec/README.md", "# Specification\n")
		f.write("spec/app.feature", "Feature: Home\n  Scenario: Responds\n")
		f.write("spec/check.sh", "#!/bin/sh\necho 'failed' >&2\nexit 1\n")
		f.commitAll("spec")
		out, _ := f.mustRun()
		if !strings.Contains(out, "Left out: spec (sh spec/check.sh) failed with status 1") {
			t.Fatalf("stdout lacks failed spec left-out line:\n%s", out)
		}
		if len(f.config().Checks) != 0 {
			t.Fatalf("configured checks = %+v, want none", f.config().Checks)
		}
	})
}

func TestInitSpecCheckCoveredByReplayNotDuplicated(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initNothing())
	f.write("Makefile", "spec:\n\tsh spec/check.sh\n")
	f.write("spec/README.md", "# Specification\n")
	f.write("spec/model.qnt", "module counter {}\n")
	f.write("spec/check.sh", "#!/bin/sh\nexit 0\n")
	f.commitAll("spec")
	repo, err := git.Open(f.repo, f.env)
	if err != nil {
		t.Fatal(err)
	}
	head := repo.Head()
	tracked, manifests, err := initTrackedManifests(repo, head)
	if err != nil {
		t.Fatal(err)
	}
	sp := initDiscoverSpec(repo, head, tracked, manifests)
	wantChecks := []project.Check{{Name: "spec", Run: "make spec"}}
	if got := sp.checks(false, nil); !reflect.DeepEqual(got, wantChecks) {
		t.Fatalf("checks = %+v, want %+v", got, wantChecks)
	}
}

func TestInitEstablishedReportsMissingSpecCheck(t *testing.T) {
	parallel(t)
	f := initNewFx(t, false)
	f.write("spec/README.md", "# Specification\n")
	f.write("spec/app.feature", "Feature: Home\n  Scenario: Responds\n")
	f.write("spec/check.sh", "#!/bin/sh\necho '1 passed'\n")
	f.write(".kogen/project.yaml", project.Template())
	f.commitAll("configured")
	head := f.head()
	out, _ := f.mustRun()
	if !strings.Contains(out, "Note: detected check spec (sh spec/check.sh) is not in the configured checks") {
		t.Fatalf("stdout lacks missing spec check note:\n%s", out)
	}
	if f.head() != head || f.dirtyPaths() != "" || len(f.requests()) != 0 {
		t.Fatal("established init changed repository or requested a model")
	}
}

func TestInitSpecDiscoveryFindsSpecCheckWithoutFeatureOrQuint(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initNothing())
	f.write("spec/README.md", "# Specification\n")
	f.write("spec/check.sh", "#!/bin/sh\nexit 0\n")
	f.commitAll("spec")
	repo, err := git.Open(f.repo, f.env)
	if err != nil {
		t.Fatal(err)
	}
	head := repo.Head()
	tracked, manifests, err := initTrackedManifests(repo, head)
	if err != nil {
		t.Fatal(err)
	}
	sp := initDiscoverSpec(repo, head, tracked, manifests)
	want := initSpec{
		prose: []string{"spec/README.md"},
		check: "sh spec/check.sh",
	}
	if !reflect.DeepEqual(sp, want) {
		t.Fatalf("discovery = %+v, want %+v", sp, want)
	}
}

func TestInitSpecCheckCoveredByPackageJSONReplayWithQuint(t *testing.T) {
	parallel(t)
	f := initNewFx(t, true, initNothing())
	f.write("package.json", `{"scripts":{"spec":"sh spec/check.sh"}}`)
	f.write("spec/README.md", "# Specification\n")
	f.write("spec/model.qnt", "module counter {}\n")
	f.write("spec/check.sh", "#!/bin/sh\nexit 0\n")
	f.commitAll("spec")
	repo, err := git.Open(f.repo, f.env)
	if err != nil {
		t.Fatal(err)
	}
	head := repo.Head()
	tracked, manifests, err := initTrackedManifests(repo, head)
	if err != nil {
		t.Fatal(err)
	}
	sp := initDiscoverSpec(repo, head, tracked, manifests)
	wantChecks := []project.Check{{Name: "spec", Run: "npm run spec"}}
	if got := sp.checks(false, nil); !reflect.DeepEqual(got, wantChecks) {
		t.Fatalf("checks = %+v, want %+v", got, wantChecks)
	}
}

func TestInitSpecCheckCoveredWithoutQuint(t *testing.T) {
	parallel(t)
	t.Run("Makefile target used instead of duplicate sh spec/check.sh", func(t *testing.T) {
		f := initNewFx(t, false)
		f.write("Makefile", "spec:\n\tsh spec/check.sh\n")
		f.write("spec/README.md", "# Specification\n")
		f.write("spec/app.feature", "Feature: Home\n  Scenario: Responds\n")
		f.write("spec/check.sh", "#!/bin/sh\nexit 0\n")
		f.write(".kogen/project.yaml", "version: 1\ncommands:\n  setup: []\n  fix: []\n  checks:\n    - name: spec\n      run: make spec\n")
		f.commitAll("configured")
		repo, err := git.Open(f.repo, f.env)
		if err != nil {
			t.Fatal(err)
		}
		head := repo.Head()
		tracked, manifests, err := initTrackedManifests(repo, head)
		if err != nil {
			t.Fatal(err)
		}
		sp := initDiscoverSpec(repo, head, tracked, manifests)
		wantChecks := []project.Check{{Name: "spec", Run: "make spec"}}
		if got := sp.checks(false, nil); !reflect.DeepEqual(got, wantChecks) {
			t.Fatalf("checks = %+v, want %+v", got, wantChecks)
		}
		out, _ := f.mustRun()
		if strings.Contains(out, "Note: detected check spec") {
			t.Fatalf("established init emitted spurious spec note:\n%s", out)
		}
	})
	t.Run("package.json script used without Quint", func(t *testing.T) {
		f := initNewFx(t, true, initNothing())
		f.write("package.json", `{"scripts":{"spec":"sh spec/check.sh"}}`)
		f.write("spec/README.md", "# Specification\n")
		f.write("spec/app.feature", "Feature: Home\n  Scenario: Responds\n")
		f.write("spec/check.sh", "#!/bin/sh\nexit 0\n")
		f.commitAll("spec")
		repo, err := git.Open(f.repo, f.env)
		if err != nil {
			t.Fatal(err)
		}
		head := repo.Head()
		tracked, manifests, err := initTrackedManifests(repo, head)
		if err != nil {
			t.Fatal(err)
		}
		sp := initDiscoverSpec(repo, head, tracked, manifests)
		wantChecks := []project.Check{{Name: "spec", Run: "npm run spec"}}
		if got := sp.checks(false, nil); !reflect.DeepEqual(got, wantChecks) {
			t.Fatalf("checks = %+v, want %+v", got, wantChecks)
		}
	})
	t.Run("already detected npm script is not duplicated", func(t *testing.T) {
		f := initNewFx(t, true, initNothing())
		f.write("package.json", `{"scripts":{"test":"sh spec/check.sh"}}`)
		f.write("spec/README.md", "# Specification\n")
		f.write("spec/check.sh", "#!/bin/sh\nexit 0\n")
		f.commitAll("spec")
		repo, err := git.Open(f.repo, f.env)
		if err != nil {
			t.Fatal(err)
		}
		head := repo.Head()
		tracked, manifests, err := initTrackedManifests(repo, head)
		if err != nil {
			t.Fatal(err)
		}
		sp := initDiscoverSpec(repo, head, tracked, manifests)
		if got := sp.checks(false, []project.Check{{Name: "test", Run: "npm run test"}}); len(got) != 0 {
			t.Fatalf("checks = %+v, want none when already detected", got)
		}
	})
}

func TestInitSpecCheckHonorsShebangAndMode(t *testing.T) {
	parallel(t)
	t.Run("executable bash spec/check.sh runs directly", func(t *testing.T) {
		f := initNewFx(t, true, initNothing())
		f.write("spec/README.md", "# Specification\n")
		f.write("spec/app.feature", "Feature: Home\n  Scenario: Responds\n")
		f.write("spec/check.sh", "#!/usr/bin/env bash\nset -o pipefail\n[[ 1 == 1 ]]\n")
		if err := os.Chmod(filepath.Join(f.repo, "spec", "check.sh"), 0o755); err != nil {
			t.Fatal(err)
		}
		f.commitAll("spec")
		out, _ := f.mustRun()
		if !strings.Contains(out, "Checks: spec\n") {
			t.Fatalf("stdout lacks Checks: spec:\n%s", out)
		}
		want := []project.Check{{Name: "spec", Run: "./spec/check.sh"}}
		if got := f.config().Checks; !reflect.DeepEqual(got, want) {
			t.Fatalf("configured checks = %+v, want %+v", got, want)
		}
	})
	t.Run("non-executable non-POSIX spec/check.sh is skipped", func(t *testing.T) {
		f := initNewFx(t, true, initNothing())
		f.write("spec/README.md", "# Specification\n")
		f.write("spec/app.feature", "Feature: Home\n  Scenario: Responds\n")
		f.write("spec/check.sh", "#!/usr/bin/env bash\n[[ 1 == 1 ]]\n")
		f.commitAll("spec")
		repo, err := git.Open(f.repo, f.env)
		if err != nil {
			t.Fatal(err)
		}
		head := repo.Head()
		tracked, manifests, err := initTrackedManifests(repo, head)
		if err != nil {
			t.Fatal(err)
		}
		sp := initDiscoverSpec(repo, head, tracked, manifests)
		if got := sp.checks(false, nil); len(got) != 0 {
			t.Fatalf("checks = %+v, want none for non-executable bash script", got)
		}
	})
}
