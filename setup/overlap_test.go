package setup

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestSourceQualifiedOverlap(t *testing.T) {
	detected := project.Detected{Setup: []string{"npm ci --no-audit --no-fund"}, Checks: []project.Check{{Name: "test", Run: "npm test"}, {Name: "lint", Run: "lint"}}}
	proposal := InitProposal{Setup: []string{"npm run setup"}, Checks: []project.Check{{Name: "lint", Run: "lint-new"}, {Name: "a", Run: "npm run test-a"}, {Name: "b", Run: "npm run test-b"}}}
	tracked := []string{"test/a.test.cjs", "test/b.test.cjs"}
	for _, tc := range []struct {
		name, full string
		want       []project.Check
	}{
		{"full", "node --test test/a.test.cjs test/b.test.cjs", []project.Check{{Name: "test", Run: "npm test"}, {Name: "lint", Run: "lint-new"}}},
		{"filtered", "node --test test/a.test.cjs", []project.Check{{Name: "test", Run: "npm test"}, {Name: "lint", Run: "lint-new"}, {Name: "b", Run: "npm run test-b"}}},
		{"unknown", "node --test $PATHS", []project.Check{{Name: "test", Run: "npm test"}, {Name: "lint", Run: "lint-new"}, {Name: "a", Run: "npm run test-a"}, {Name: "b", Run: "npm run test-b"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			manifest := `{"scripts":{"setup":"npm ci --no-audit --no-fund && node other.cjs","test":"` + tc.full + `","test-a":"node --test test/a.test.cjs","test-b":"node --test test/b.test.cjs"}}`
			merged := Merge(detected, proposal)
			setup, checks := initSelectOverlap(merged.Setup, merged.Checks, detected.Setup, map[string]string{"package.json": manifest}, tracked)
			if !reflect.DeepEqual(setup, []string{"npm run setup"}) || !reflect.DeepEqual(checks, tc.want) {
				t.Fatalf("setup=%v checks=%v", setup, checks)
			}
		})
	}
	t.Run("unproven setup and lifecycle effects", func(t *testing.T) {
		manifest := `{"scripts":{"setup":"echo skip || npm ci --no-audit --no-fund","test":"node --test test/a.test.cjs test/b.test.cjs","pretest":"node side-effect.cjs","test-a":"node --test test/a.test.cjs"}}`
		merged := Merge(detected, proposal)
		setup, checks := initSelectOverlap(merged.Setup, merged.Checks, detected.Setup, map[string]string{"package.json": manifest}, tracked)
		if !reflect.DeepEqual(setup, merged.Setup) || !reflect.DeepEqual(checks, merged.Checks) {
			t.Fatalf("setup=%v checks=%v", setup, checks)
		}
	})
}

func TestRootRelativeNpmOverlap(t *testing.T) {
	tests := []struct {
		name, wide, narrow, hook string
		checks, want             []string
	}{
		{"cover dot", "node --test ./test/a.js ./test/b.js", "node --test test/b.js", "", []string{"npm test", "npm run part"}, []string{"npm test"}},
		{"covered dot reverse", "node --test test/a.js test/b.js", "node --test ./test/b.js", "", []string{"npm run part", "npm test"}, []string{"npm test"}},
		{"equal earlier", "node --test ./test/b.js", "node --test test/b.js", "", []string{"npm test", "npm run part"}, []string{"npm test"}},
		{"equal reverse", "node --test test/b.js", "node --test ./test/b.js", "", []string{"npm run part", "npm test"}, []string{"npm run part"}},
		{"partial", "node --test ./test/a.js test/b.js", "node --test ./test/b.js test/c.js", "", []string{"npm test", "npm run part"}, []string{"npm test", "npm run part"}},
		{"glob", "node --test ./test/*.js", "node --test test/b.js", "", []string{"npm test", "npm run part"}, []string{"npm test", "npm run part"}},
		{"untracked", "node --test ./test/a.js ./test/missing.js", "node --test test/a.js", "", []string{"npm test", "npm run part"}, []string{"npm test", "npm run part"}},
		{"traversal", "node --test ./test/a.js ./test/b.js", "node --test ./../test/a.js", "", []string{"npm test", "npm run part"}, []string{"npm test", "npm run part"}},
		{"inner traversal", "node --test ./test/a.js ./test/b.js", "node --test ./test/../test/a.js", "", []string{"npm test", "npm run part"}, []string{"npm test", "npm run part"}},
		{"double dot slash", "node --test ./test/a.js ./test/b.js", "node --test ././test/a.js", "", []string{"npm test", "npm run part"}, []string{"npm test", "npm run part"}},
		{"compound", "node --test ./test/a.js ./test/b.js", "node --test test/a.js && node other.js", "", []string{"npm test", "npm run part"}, []string{"npm test", "npm run part"}},
		{"pretest", "node --test ./test/a.js ./test/b.js", "node --test test/b.js", "pretest", []string{"npm test", "npm run part"}, []string{"npm test", "npm run part"}},
		{"postpart", "node --test ./test/a.js ./test/b.js", "node --test test/b.js", "postpart", []string{"npm test", "npm run part"}, []string{"npm test", "npm run part"}},
		{"direct covered", "node --test ./test/a.js ./test/b.js", "", "", []string{"npm test", "node --test ./test/b.js"}, []string{"npm test", "node --test ./test/b.js"}},
		{"direct covering", "", "node --test test/b.js", "", []string{"node --test ./test/a.js ./test/b.js", "npm run part"}, []string{"node --test ./test/a.js ./test/b.js", "npm run part"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			scripts := map[string]string{"test": tc.wide, "part": tc.narrow}
			if tc.hook != "" {
				scripts[tc.hook] = "node hook.js"
			}
			manifest, err := json.Marshal(map[string]any{"scripts": scripts})
			if err != nil {
				t.Fatal(err)
			}
			checks := make([]project.Check, len(tc.checks))
			for i, command := range tc.checks {
				checks[i] = project.Check{Name: command, Run: command}
			}
			_, got := initSelectOverlap(nil, checks, nil, map[string]string{"package.json": string(manifest)}, []string{"test/a.js", "test/b.js", "test/c.js"})
			want := make([]project.Check, len(tc.want))
			for i, command := range tc.want {
				want[i] = project.Check{Name: command, Run: command}
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("checks=%v expected=%v", got, want)
			}
		})
	}
}
