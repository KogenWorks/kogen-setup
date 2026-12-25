package setup

import (
	"encoding/json"
	"os"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
)

// ---- maintained spec assets: discovery and the checks they imply ----

// initSpec is what discovery found among the paths tracked at HEAD: the maintained prose, the
// Gherkin features with their bindings directory, the Quint models and the native replay
// commands the project declares. Discovery reads the committed tree only and writes nothing.
type initSpec struct {
	prose    []string // markdown beside the features and models
	features []string // Gherkin feature files
	bindings string   // the steps directory beside the features, "" when there is none
	models   []string // Quint models
	replay   []string // the declared replay commands, exactly as the project declared them
	check    string
}

// initSpecDriverExts are the file endings of a replay driver tracked beside a Quint model.
var initSpecDriverExts = []string{".js", ".mjs", ".cjs", ".ts", ".exs", ".py", ".sh"}

var initMakeTargetRE = regexp.MustCompile(`^([A-Za-z0-9_./-]+):(?:[^=]|$)`)

// initDiscoverSpec finds the maintained spec assets deterministically in the tracked tree at
// head. A replay command is a package.json script or a Makefile target, under any name the
// project chose, whose text runs a replay driver tracked beside a Quint model.
func initDiscoverSpec(repo *git.Repo, head string, tracked []string, manifests map[string]string) initSpec {
	var sp initSpec
	dirs := map[string]bool{}
	hasCheck := slices.Contains(tracked, "spec/check.sh")
	for _, p := range tracked {
		switch path.Ext(p) {
		case ".qnt":
			sp.models = append(sp.models, p)
			dirs[path.Dir(p)] = true
		case ".feature":
			sp.features = append(sp.features, p)
			dirs[path.Dir(p)] = true
		}
	}
	if hasCheck {
		dirs["spec"] = true
	}
	if len(sp.models) == 0 && len(sp.features) == 0 && !hasCheck {
		return sp
	}
	for _, p := range tracked {
		if path.Ext(p) == ".md" && dirs[path.Dir(p)] {
			sp.prose = append(sp.prose, p)
		}
	}
	seen := map[string]bool{}
	for _, f := range sp.features {
		dir := path.Dir(f)
		if seen[dir] {
			continue
		}
		seen[dir] = true
		for _, name := range []string{"steps", "step_definitions"} {
			candidate := path.Join(dir, name)
			if slices.ContainsFunc(tracked, func(p string) bool {
				return strings.HasPrefix(p, candidate+"/") && path.Ext(p) == ".js"
			}) {
				sp.bindings = candidate
				break
			}
		}
		if sp.bindings != "" {
			break
		}
	}
	if sp.bindings == "" && slices.ContainsFunc(sp.features, func(f string) bool {
		parts := strings.Split(f, "/")
		return len(parts) == 4 && parts[0] == ".kogen" && parts[1] == "intents" && parts[2] != "" && parts[3] == "acceptance.feature"
	}) && slices.ContainsFunc(tracked, func(p string) bool {
		return path.Dir(p) == "features/steps" && path.Ext(p) == ".js"
	}) {
		sp.bindings = "features/steps"
	}
	var drivers []string
	for _, m := range sp.models {
		dir := path.Dir(m)
		for _, p := range tracked {
			if p != m && path.Dir(p) == dir && slices.Contains(initSpecDriverExts, path.Ext(p)) && !slices.Contains(drivers, p) {
				drivers = append(drivers, p)
			}
		}
	}
	checkInReplay := false
	declaredCheck := ""
	declaredSpec := false
	setDeclaredCheck := func(name, run string) {
		if declaredCheck == "" || (!declaredSpec && name == "spec") {
			declaredCheck = run
			declaredSpec = name == "spec"
		}
	}
	if len(drivers) > 0 || hasCheck {
		var pkg struct {
			Scripts map[string]string `json:"scripts"`
		}
		if json.Unmarshal([]byte(manifests["package.json"]), &pkg) == nil {
			names := make([]string, 0, len(pkg.Scripts))
			for name := range pkg.Scripts {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				runsCheck := hasCheck && initRunsDriver(pkg.Scripts[name], []string{"spec/check.sh"})
				if len(drivers) > 0 && initRunsDriver(pkg.Scripts[name], drivers) {
					sp.replay = append(sp.replay, "npm run "+name)
					if runsCheck {
						checkInReplay = true
					}
				} else if runsCheck {
					setDeclaredCheck(name, "npm run "+name)
				}
			}
		}
		if text, ok := repo.Show(head, "Makefile"); ok {
			for _, t := range initMakeTargets(text) {
				runsCheck := hasCheck && initRunsDriver(t.recipe, []string{"spec/check.sh"})
				if len(drivers) > 0 && initRunsDriver(t.recipe, drivers) {
					sp.replay = append(sp.replay, "make "+t.name)
					if runsCheck {
						checkInReplay = true
					}
				} else if runsCheck {
					setDeclaredCheck(t.name, "make "+t.name)
				}
			}
		}
	}
	if hasCheck && !checkInReplay {
		if declaredCheck != "" {
			sp.check = declaredCheck
		} else {
			sp.check = initSpecCheckCommand(repo, head)
		}
	}
	return sp
}

// initRunsDriver recognizes a driver in command position, or as an interpreter's script
// operand. It only reads shell text: quoted separators and comments cannot start commands.
func initRunsDriver(text string, drivers []string) bool {
	var words []string
	var word strings.Builder
	started := false
	var quote byte
	flush := func() {
		if started {
			words = append(words, word.String())
			word.Reset()
			started = false
		}
	}
	runs := func() bool {
		if len(words) == 0 {
			return false
		}
		command := strings.TrimLeft(words[0], "@-+")
		assignment := regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
		i := 0
		for assignment.MatchString(command) {
			i++
			if i == len(words) {
				return false
			}
			command = words[i]
		}
		if path.Base(command) == "env" {
			i++
			for i < len(words) {
				switch {
				case words[i] == "--":
					i++
					goto envAssignments
				case words[i] == "-i" || words[i] == "--ignore-environment" || strings.HasPrefix(words[i], "--unset="):
					i++
				case words[i] == "-u" || words[i] == "--unset" || words[i] == "-C" || words[i] == "--chdir":
					i++
					if i == len(words) {
						return false
					}
					i++
				case strings.HasPrefix(words[i], "--chdir=") || strings.HasPrefix(words[i], "-C"):
					i++
				default:
					goto envAssignments
				}
			}
		envAssignments:
			for i < len(words) && assignment.MatchString(words[i]) {
				i++
			}
			if i == len(words) {
				return false
			}
			command = words[i]
		}
		if slices.Contains(drivers, strings.TrimPrefix(command, "./")) {
			return true
		}
		if path.Base(command) == "uv" {
			i++
			if i+1 >= len(words) || words[i] != "run" {
				return false
			}
			i++
			for i < len(words) && (words[i] == "--locked" || words[i] == "--frozen") {
				i++
			}
			if i == len(words) {
				return false
			}
			command = words[i]
			if slices.Contains(drivers, strings.TrimPrefix(command, "./")) {
				return true
			}
			if path.Base(command) != "python" && path.Base(command) != "python3" {
				return false
			}
		}
		if path.Base(command) == "mix" {
			i++
			if i == len(words) || words[i] != "run" {
				return false
			}
			command = "elixir"
		}
		if (path.Base(command) == "deno" || path.Base(command) == "bun") && i+1 < len(words) && words[i+1] == "run" {
			i++
		}
		base := path.Base(command)
		switch base {
		case "sh", "bash", "dash", "zsh", "ksh", "node", "nodejs", "python", "python3", "elixir", "tsx", "ts-node", "bun", "deno":
			shell := base == "sh" || base == "bash" || base == "dash" || base == "zsh" || base == "ksh"
			for i++; i < len(words) && (strings.HasPrefix(words[i], "-") || (shell && words[i] == "+o")); i++ {
				flag := words[i]
				if shell && (flag == "-o" || flag == "+o") {
					i++
				}
				if flag == "--check" || flag == "-c" || flag == "-n" {
					return false
				}
				if (base == "python" || base == "python3") && flag == "-m" {
					return false
				}
				if base == "elixir" && (flag == "-e" || flag == "--eval" || strings.HasPrefix(flag, "--eval=")) {
					return false
				}
				if base == "node" || base == "nodejs" {
					name, _, _ := strings.Cut(flag, "=")
					if name == "-e" || name == "--eval" || name == "-p" || name == "--print" || name == "-pe" {
						return false
					}
					if flag == "--import" || flag == "--require" || flag == "-r" {
						i++
					}
				}
			}
			return i < len(words) && slices.Contains(drivers, strings.TrimPrefix(words[i], "./"))
		}
		return false
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == '\\' && quote != '\'' && i+1 < len(text) {
			next := text[i+1]
			if quote == 0 || strings.ContainsRune("$`\\\"\n", rune(next)) {
				i++
				if next != '\n' {
					word.WriteByte(next)
					started = true
				}
				continue
			}
		}
		if quote != 0 {
			if c == quote {
				quote = 0
			} else {
				word.WriteByte(c)
			}
			continue
		}
		switch c {
		case '\'', '"':
			quote = c
			started = true
		case '#':
			if !started {
				for i < len(text) && text[i] != '\n' {
					i++
				}
				flush()
				if runs() {
					return true
				}
				words = nil
			} else {
				word.WriteByte(c)
			}
		case ' ', '\t', '\r':
			flush()
		case ';', '&', '|', '\n', '(', ')':
			flush()
			if runs() {
				return true
			}
			words = nil
		default:
			word.WriteByte(c)
			started = true
		}
	}
	flush()
	return runs()
}

// initMakeTarget is one Makefile target and its recipe.
type initMakeTarget struct{ name, recipe string }

// initMakeTargets reads the targets of a Makefile in file order: a target line and the
// tab-indented recipe lines that follow it.
func initMakeTargets(text string) []initMakeTarget {
	var targets []initMakeTarget
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "\t") {
			if len(targets) > 0 {
				targets[len(targets)-1].recipe += "\n" + line
			}
			continue
		}
		if m := initMakeTargetRE.FindStringSubmatch(line); m != nil {
			targets = append(targets, initMakeTarget{name: m[1]})
		}
	}
	return targets
}

// initQuintAvailable says whether Kogen's own Quint tool is a readable regular file.
func initQuintAvailable(tools verify.Tools) bool {
	st, err := os.Stat(tools.Quint)
	return err == nil && st.Mode().IsRegular()
}

// initSpecCheckCommand is how the committed spec/check.sh is run when no project wrapper runs
// it: by sh when it is a POSIX sh or shebang-less script, directly when it is another
// executable script, and not at all otherwise.
func initSpecCheckCommand(repo *git.Repo, head string) string {
	text, ok := repo.Show(head, "spec/check.sh")
	if !ok {
		return ""
	}
	first, _, _ := strings.Cut(text, "\n")
	first = strings.TrimSpace(first)
	if !strings.HasPrefix(first, "#!") || initPosixShShebang(first) {
		return "sh spec/check.sh"
	}
	entries, err := repo.TreeEntries(head)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if e.Path == "spec/check.sh" && e.Mode == "100755" {
			return "./spec/check.sh"
		}
	}
	return ""
}

func initPosixShShebang(line string) bool {
	fields := strings.Fields(strings.TrimPrefix(line, "#!"))
	if len(fields) == 0 {
		return false
	}
	cmd := path.Base(fields[0])
	if cmd == "sh" {
		return true
	}
	if cmd != "env" {
		return false
	}
	for _, arg := range fields[1:] {
		if strings.HasPrefix(arg, "-") {
			continue
		}
		return path.Base(arg) == "sh"
	}
	return false
}

// checks are the candidate checks the discovered assets imply: Kogen's own Quint typecheck of
// each model, only when the Quint tool is available, the spec check, and each declared replay
// command as its exact text. taken are the checks already detected, whose names and commands
// are not reused.
func (sp initSpec) checks(quintAvailable bool, taken []project.Check) []project.Check {
	used := map[string]bool{}
	takenRuns := map[string]bool{}
	for _, c := range taken {
		used[c.Name] = true
		takenRuns[initCommandKey(c.Run)] = true
	}
	var checks []project.Check
	if quintAvailable {
		for _, m := range sp.models {
			checks = append(checks, project.Check{
				Name: initSpecName("quint-typecheck", used),
				Run:  `"$KOGEN_NODE" "$KOGEN_QUINT" typecheck ` + initShellQuote(m),
			})
		}
	}
	if sp.check != "" && !takenRuns[initCommandKey(sp.check)] {
		checks = append(checks, project.Check{Name: initSpecName("spec", used), Run: sp.check})
	}
	for _, run := range sp.replay {
		checks = append(checks, project.Check{Name: initSpecName(initSpecReplayName(run), used), Run: run})
	}
	return checks
}

// initSpecName is base, or base with the first free numeric suffix when it is already used.
func initSpecName(base string, used map[string]bool) string {
	name := base
	for i := 2; used[name]; i++ {
		name = base + "-" + strconv.Itoa(i)
	}
	used[name] = true
	return name
}

// initSpecReplayName is the check name of a declared replay command: its script or target name
// as a lowercase check name. The reserved names keep their meaning with a replay- prefix.
func initSpecReplayName(run string) string {
	fields := strings.Fields(run)
	name := strings.ToLower(fields[len(fields)-1])
	var b strings.Builder
	dash := false
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if b.Len() > 0 && !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	name = strings.Trim(b.String(), "-")
	switch name {
	case "":
		return "replay"
	case "acceptance", "model":
		return "replay-" + name
	}
	return name
}

// paths are the discovered paths Init reports, in discovery order.
func (sp initSpec) paths() []string {
	var out []string
	out = append(out, sp.prose...)
	out = append(out, sp.features...)
	if sp.bindings != "" {
		out = append(out, sp.bindings)
	}
	return append(out, sp.models...)
}

// notes reports what discovery could not qualify, each on its own line: a missing replay
// command and an unavailable Quint tool are separate findings.
func (sp initSpec) notes(s *sys.Session, quintAvailable bool) {
	if len(sp.models) == 0 {
		return
	}
	if len(sp.replay) == 0 {
		s.Puts("Note: no replay command is declared for " + strings.Join(sp.models, ", "))
	}
	if !quintAvailable {
		s.Puts("Note: the Quint tool is unavailable; the typecheck of " + strings.Join(sp.models, ", ") + " was not run")
	}
}
