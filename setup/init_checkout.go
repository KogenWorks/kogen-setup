package setup

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-loop/sys"
)

const (
	maxCheckoutChangedLines = 20
	checkoutLeftInPlace     = "the change was left in place and init wrote nothing"
)

type identity struct {
	head      string
	indexHash string
	files     map[string]string
	untracked map[string]bool
}

type checkoutGuard struct {
	repo    *git.Repo
	basePin *git.Pin
	base    identity
}

func newCheckoutGuard(root string, env []string) (*checkoutGuard, error) {
	repo, err := git.OpenReadOnly(root, env)
	if err != nil {
		return nil, err
	}
	pin, err := repo.TakePin()
	if err != nil {
		return nil, err
	}
	base, err := checkoutIdentity(repo)
	if err != nil {
		return nil, err
	}
	return &checkoutGuard{repo: repo, basePin: pin, base: base}, nil
}

func (g *checkoutGuard) check() error {
	laterPin, err := g.repo.TakePin()
	if err != nil {
		return err
	}
	if pinChanges := g.basePin.Changes(laterPin); len(pinChanges) > 0 {
		e := sys.Fail("candidate", "execution_state_changed", "discovery changed Git execution state; "+checkoutLeftInPlace, 1)
		e.Lines = formatChangedLines(sanitizePinChanges(pinChanges))
		return e
	}
	after, err := checkoutIdentity(g.repo)
	if err != nil {
		return err
	}
	if unremovable := removeNewUntracked(g.repo.Dir, &g.base, &after); len(unremovable) > 0 {
		e := sys.Fail("candidate", "baseline_changed", "discovery created untracked files that could not be removed; "+checkoutLeftInPlace, 1)
		e.Lines = formatChangedLines(unremovable)
		return e
	}
	changes := g.base.changedTo(after)
	if len(changes) == 0 {
		return nil
	}
	if g.base.head != after.head {
		e := sys.Fail("candidate", "head_moved", "discovery moved HEAD; "+checkoutLeftInPlace, 1)
		e.Lines = formatChangedLines(changes)
		return e
	}
	e := sys.Fail("candidate", "baseline_changed", "discovery changed the checkout; "+checkoutLeftInPlace, 1)
	e.Lines = formatChangedLines(changes)
	return e
}

func checkoutIdentity(repo *git.Repo) (identity, error) {
	head := repo.Head()
	indexRaw, err := repo.OK("ls-files", "-s", "-z")
	if err != nil {
		return identity{}, err
	}
	sum := sha256.Sum256([]byte(indexRaw))
	tracked, err := repo.Tracked()
	if err != nil {
		return identity{}, err
	}
	unignored, err := repo.Unignored()
	if err != nil {
		return identity{}, err
	}
	trackedSet := make(map[string]bool, len(tracked))
	for _, p := range tracked {
		trackedSet[p] = true
	}
	id := identity{
		head:      head,
		indexHash: hex.EncodeToString(sum[:]),
		files:     make(map[string]string, len(unignored)),
		untracked: make(map[string]bool),
	}
	for _, p := range unignored {
		if isKogenLocal(p) {
			continue
		}
		h, err := hashCheckoutPath(repo.Dir, p)
		if err != nil {
			return identity{}, err
		}
		id.files[p] = h
		if !trackedSet[p] {
			id.untracked[p] = true
		}
	}
	for _, p := range tracked {
		if isKogenLocal(p) {
			continue
		}
		if _, ok := id.files[p]; ok {
			continue
		}
		h, err := hashCheckoutPath(repo.Dir, p)
		if err != nil {
			return identity{}, err
		}
		id.files[p] = h
	}
	return id, nil
}

func (base identity) changedTo(after identity) []string {
	var changes []string
	if base.head != after.head {
		changes = append(changes, "HEAD")
	}
	if base.indexHash != after.indexHash {
		changes = append(changes, "index")
	}
	var paths []string
	seen := make(map[string]bool, len(base.files)+len(after.files))
	for p, h := range base.files {
		seen[p] = true
		if afterHash, ok := after.files[p]; !ok || afterHash != h {
			paths = append(paths, p)
		}
	}
	for p := range after.files {
		if !seen[p] {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	return append(changes, paths...)
}

func removeNewUntracked(root string, base, after *identity) []string {
	var candidates []string
	for p := range after.untracked {
		if isKogenLocal(p) {
			continue
		}
		if _, existed := base.files[p]; existed {
			continue
		}
		candidates = append(candidates, p)
	}
	sort.Strings(candidates)
	var unremovable []string
	for _, p := range candidates {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.Remove(full); err != nil && !os.IsNotExist(err) {
			unremovable = append(unremovable, p)
			continue
		}
		delete(after.files, p)
		delete(after.untracked, p)
		pruneEmptyParents(root, p)
	}
	return unremovable
}

func pruneEmptyParents(root, rel string) {
	dir := filepath.Dir(filepath.FromSlash(rel))
	for dir != "." && dir != "" && dir != string(filepath.Separator) {
		if err := os.Remove(filepath.Join(root, dir)); err != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}

func isKogenLocal(p string) bool {
	return p == ".kogen/local" || strings.HasPrefix(p, ".kogen/local/")
}

func hashCheckoutPath(root, rel string) (string, error) {
	full := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Lstat(full)
	if err != nil {
		if os.IsNotExist(err) {
			return "missing", nil
		}
		return "", err
	}
	h := sha256.New()
	mode := info.Mode()
	fmt.Fprintf(h, "%o\x00", mode)
	switch {
	case mode&os.ModeSymlink != 0:
		target, err := os.Readlink(full)
		if err != nil {
			return "", err
		}
		h.Write([]byte("symlink\x00"))
		h.Write([]byte(target))
	case mode.IsRegular():
		f, err := os.Open(full)
		if err != nil {
			return "", err
		}
		_, copyErr := io.Copy(h, f)
		closeErr := f.Close()
		if copyErr != nil {
			return "", copyErr
		}
		if closeErr != nil {
			return "", closeErr
		}
	case mode.IsDir():
		h.Write([]byte("dir\x00"))
	default:
		h.Write([]byte("other\x00"))
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func sanitizePinChanges(changes []string) []string {
	out := make([]string, 0, len(changes))
	seen := make(map[string]bool, len(changes))
	for _, c := range changes {
		if i := strings.Index(c, "hooks directory "); i >= 0 {
			c = c[:i+len("hooks directory")]
		}
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

func formatChangedLines(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	limit := len(items)
	if limit > maxCheckoutChangedLines {
		limit = maxCheckoutChangedLines
	}
	lines := make([]string, 0, limit+1)
	for _, item := range items[:limit] {
		lines = append(lines, "changed: "+item)
	}
	if extra := len(items) - limit; extra > 0 {
		lines = append(lines, fmt.Sprintf("... and %d more", extra))
	}
	return lines
}
