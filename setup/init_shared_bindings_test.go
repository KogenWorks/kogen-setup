package setup

import (
	"testing"

	"github.com/KogenAI/kogen-coordinator/git"
)

func TestInitSpecSharedBindingsDiscovery(t *testing.T) {
	parallel(t)
	tests := []struct {
		name      string
		files     []string
		untracked []string
		want      string
	}{
		{name: "intent with shared steps", files: []string{".kogen/intents/sample/acceptance.feature", "features/steps/sample.js"}, want: "features/steps"},
		{name: "nested steps do not qualify", files: []string{".kogen/intents/sample/acceptance.feature", "features/steps/nested/sample.js"}},
		{name: "untracked intent does not qualify", files: []string{"features/steps/sample.js"}, untracked: []string{".kogen/intents/sample/acceptance.feature"}},
		{name: "other intent feature does not qualify", files: []string{".kogen/intents/sample/other.feature", "features/steps/sample.js"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parallel(t)
			f := initNewFx(t, true, initNothing())
			for _, p := range tc.files {
				f.write(p, "content\n")
			}
			f.commitAll("fixture")
			for _, p := range tc.untracked {
				f.write(p, "content\n")
			}
			repo, err := git.Open(f.repo, f.env)
			if err != nil {
				t.Fatal(err)
			}
			head := repo.Head()
			tracked, manifests, err := initTrackedManifests(repo, head)
			if err != nil {
				t.Fatal(err)
			}
			if got := initDiscoverSpec(repo, head, tracked, manifests).bindings; got != tc.want {
				t.Errorf("bindings = %q, want %q", got, tc.want)
			}
		})
	}
}
