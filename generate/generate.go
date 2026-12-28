// Package generate scaffolds applications before setup.Init.
package generate

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/KogenAI/kogen-loop/sys"
)

//go:embed templates/phoenix/Makefile
var makefile string

//go:embed templates/capture/ios-capture-screen
var iosCaptureScript string

//go:embed templates/capture/ios-screen
var iosScreenScript string

//go:embed templates/capture/browser-capture-screen
var browserCaptureScript string

//go:embed templates/capture/ios-README.md
var iosCaptureReadme string

//go:embed templates/capture/web-README.md
var webCaptureReadme string

//go:embed templates/screen
var screenTemplates embed.FS

func writeScreenSentences(app, root string) error {
	for _, file := range [][2]string{
		{"steps.js", "features/screen/steps.js"},
		{"driver.js", "features/screen/driver.js"},
		{"image.swift", "features/screen/image.swift"},
		{"driver/Host.swift", "features/screen/driver/Host.swift"},
		{"driver/project.yml", "features/screen/driver/project.yml"},
		{"driver/ScreenDriverUITests.swift", "features/screen/driver/ScreenDriverUITests.swift"},
		{"load.js", "features/steps/screen.js"},
		{"README.md", "features/screen/README.md"},
	} {
		data, err := screenTemplates.ReadFile("templates/screen/" + file[0])
		if err != nil {
			return err
		}
		name := filepath.Join(root, filepath.FromSlash(file[1]))
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(name, []byte(strings.ReplaceAll(string(data), "{{app}}", app)), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func writeCaptureScripts(stack, app, root string) error {
	var script, readme string
	switch stack {
	case "swift-swiftui-ios":
		script = strings.ReplaceAll(iosCaptureScript, "{{app}}", app)
		readme = iosCaptureReadme
	case "typescript-next-node":
		script = strings.ReplaceAll(browserCaptureScript, "{{default_url}}", "http://127.0.0.1:3000")
		readme = webCaptureReadme
	case "typescript-react-vite-browser":
		script = strings.ReplaceAll(browserCaptureScript, "{{default_url}}", "http://127.0.0.1:5173")
		readme = webCaptureReadme
	case "elixir-phoenix-liveview":
		script = strings.ReplaceAll(browserCaptureScript, "{{default_url}}", "http://127.0.0.1:4000")
		readme = webCaptureReadme
	default:
		return nil
	}
	dir := filepath.Join(root, "scripts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "capture-screen"), []byte(script), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(readme), 0o644); err != nil {
		return err
	}
	if stack != "swift-swiftui-ios" {
		return nil
	}
	if err := os.WriteFile(filepath.Join(dir, "screen"), []byte(iosScreenScript), 0o755); err != nil {
		return err
	}
	return writeScreenSentences(app, root)
}

var placeholder = regexp.MustCompile(`{{.*?}}`)
var stackName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
var appName = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9_-]|\.[A-Za-z0-9_-])*$`)
var hostname = regexp.MustCompile(`(?m)^([\t ]*)hostname: "localhost",[\t ]*$`)

func requireDirectory(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("app directory %s: %w", path, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("app directory %s is not a directory", path)
	}
	return nil
}

// Options selects the 1-based starting point and extra generator flags
// appended to the app-creating command.
type Options struct {
	StartingPoint int
	ExtraFlags    []string
}

type commandDetail struct {
	Run string `json:"run"`
}

type startingPointEntry struct {
	Commands       json.RawMessage `json:"commands"`
	RunReady       json.RawMessage `json:"run_ready"`
	CommandDetails []commandDetail `json:"command_details"`
}

type menuDocument struct {
	StartingPoints []startingPointEntry `json:"starting_points"`
}

func shellQuote(arg string) string {
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}

func isHelpCommand(command string) bool {
	for _, token := range strings.Fields(command) {
		if token == "help" || token == "--help" || token == "-h" {
			return true
		}
	}
	return false
}

const menuFetchTimeout = 30 * time.Second

func fetchMenu(s *sys.Session, stack, menu string) (address string, doc menuDocument, exit int, err error) {
	return fetchMenuWithTimeout(s, stack, menu, menuFetchTimeout)
}

func fetchMenuWithTimeout(s *sys.Session, stack, menu string, timeout time.Duration) (address string, doc menuDocument, exit int, err error) {
	address = strings.TrimRight(menu, "/") + "/" + stack + ".json"
	ctx, cancel := context.WithTimeout(s.Context(), timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return address, doc, 1, fmt.Errorf("fetch %s: %w", address, err)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		if interrupted := s.Err(); interrupted != nil {
			return address, doc, interrupted.(*sys.Interrupted).ExitCode(), interrupted
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return address, doc, 1, fmt.Errorf("fetch %s: did not answer after %s: %w", address, timeout, context.DeadlineExceeded)
		}
		return address, doc, 1, fmt.Errorf("fetch %s: %w", address, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return address, doc, 1, fmt.Errorf("fetch %s: %s", address, response.Status)
	}
	if err := json.NewDecoder(response.Body).Decode(&doc); err != nil {
		if interrupted := s.Err(); interrupted != nil {
			return address, doc, interrupted.(*sys.Interrupted).ExitCode(), interrupted
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return address, doc, 1, fmt.Errorf("fetch %s: did not answer after %s: %w", address, timeout, context.DeadlineExceeded)
		}
		return address, doc, 1, fmt.Errorf("decode %s: %w", address, err)
	}
	return address, doc, 0, nil
}

// Help runs each generator help command listed under command_details for the
// selected 1-based starting point without creating an app directory.
func Help(s *sys.Session, stack, menu string, startingPoint int) (exit int, err error) {
	if startingPoint < 1 {
		return 2, fmt.Errorf("starting point %d out of range", startingPoint)
	}
	if !stackName.MatchString(stack) {
		return 2, fmt.Errorf("unsupported stack: %s", stack)
	}
	address, menuFile, fetchExit, err := fetchMenu(s, stack, menu)
	if err != nil {
		return fetchExit, err
	}
	if len(menuFile.StartingPoints) == 0 {
		return 2, fmt.Errorf("starting point %d out of range: %s has no starting points", startingPoint, address)
	}
	if startingPoint > len(menuFile.StartingPoints) {
		return 2, fmt.Errorf("starting point %d out of range (1..%d)", startingPoint, len(menuFile.StartingPoints))
	}
	selected := menuFile.StartingPoints[startingPoint-1]
	var helpCommands []string
	for _, detail := range selected.CommandDetails {
		if isHelpCommand(detail.Run) {
			helpCommands = append(helpCommands, detail.Run)
		}
	}
	if len(helpCommands) == 0 {
		fmt.Fprintf(s.Stderr, "no generator help commands listed for %s starting point %d\n", stack, startingPoint)
		return 0, nil
	}
	defer func() {
		var interrupted *sys.Interrupted
		if errors.As(err, &interrupted) {
			exit = interrupted.ExitCode()
		}
	}()
	for _, command := range helpCommands {
		s.Progress(command)
		r, runErr := s.RunContext(s.Context(), command, s.Cwd, sys.Options{KillGroupOnExit: true})
		fmt.Fprint(s.Stderr, r.Output)
		if runErr != nil {
			return 1, fmt.Errorf("%s: %w", command, runErr)
		}
		if r.Status != 0 {
			return 1, fmt.Errorf("%s exited %d", command, r.Status)
		}
	}
	return 0, nil
}

// Generate creates dir/app using the first starting point and no extra flags.
// Refusals return exit 2; execution failures return 1; interruptions retain their code.
func Generate(s *sys.Session, stack, app, dir, menu string) (exit int, path string, err error) {
	return GenerateWith(s, stack, app, dir, menu, Options{StartingPoint: 1})
}

// GenerateWith creates dir/app using the selected starting point and extra generator flags.
// Refusals return exit 2; execution failures return 1; interruptions retain their code.
func GenerateWith(s *sys.Session, stack, app, dir, menu string, opts Options) (exit int, path string, err error) {
	if opts.StartingPoint < 1 {
		return 2, "", fmt.Errorf("starting point %d out of range", opts.StartingPoint)
	}
	if !stackName.MatchString(stack) {
		return 2, "", fmt.Errorf("unsupported stack: %s", stack)
	}
	if !appName.MatchString(app) {
		return 2, "", fmt.Errorf("app name may contain only ASCII letters, digits, underscores, hyphens and dots, must start with a letter or digit, and must not end with or repeat dots")
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(s.Cwd, dir)
	}
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return 2, "", err
	}
	if len(entries) != 0 {
		return 2, "", fmt.Errorf("target directory is not empty: %s", dir)
	}
	address, menuFile, fetchExit, err := fetchMenu(s, stack, menu)
	if err != nil {
		return fetchExit, "", err
	}
	if len(menuFile.StartingPoints) == 0 {
		if opts.StartingPoint == 1 {
			return 1, "", fmt.Errorf("%s: missing commands", address)
		}
		return 2, "", fmt.Errorf("starting point %d out of range: %s has no starting points", opts.StartingPoint, address)
	}
	if opts.StartingPoint > len(menuFile.StartingPoints) {
		return 2, "", fmt.Errorf("starting point %d out of range (1..%d)", opts.StartingPoint, len(menuFile.StartingPoints))
	}
	selected := menuFile.StartingPoints[opts.StartingPoint-1]
	raw := selected.Commands
	var commands []string
	named := len(raw) > 0 && raw[0] == '{'
	if named {
		var entries map[string]string
		if err := json.Unmarshal(raw, &entries); err != nil {
			return 1, "", fmt.Errorf("decode %s: %w", address, err)
		}
		if len(entries) == 0 {
			return 1, "", fmt.Errorf("%s: missing commands", address)
		}
		for _, name := range []string{"create", "build", "test", "run"} {
			command := entries[name]
			if strings.TrimSpace(command) == "" {
				return 1, "", fmt.Errorf("missing command: %s", name)
			}
			commands = append(commands, command)
		}
	} else if len(raw) != 0 {
		if err := json.Unmarshal(raw, &commands); err != nil {
			return 1, "", fmt.Errorf("decode %s: %w", address, err)
		}
	}
	if len(commands) == 0 {
		return 1, "", fmt.Errorf("%s: missing commands", address)
	}
	var ready *runReady
	if selected.RunReady != nil && string(selected.RunReady) != "null" {
		ready, err = parseRunReady(selected.RunReady)
		if err != nil {
			return 1, "", err
		}
	}
	flagTarget := 0
	if !named {
		for i, command := range commands {
			if !strings.HasPrefix(command, "cd ") && strings.Contains(command, "{{app}}") {
				flagTarget = i
				break
			}
		}
	}
	for i, command := range commands {
		substituted := prepareStackCommand(stack, app, command)
		if bad := placeholder.FindString(substituted); bad != "" {
			return 1, "", fmt.Errorf("unsupported placeholder: %s", bad)
		}
		commands[i] = substituted
	}
	if len(opts.ExtraFlags) > 0 {
		var b strings.Builder
		b.WriteString(commands[flagTarget])
		for _, flag := range opts.ExtraFlags {
			b.WriteByte(' ')
			b.WriteString(shellQuote(flag))
		}
		commands[flagTarget] = b.String()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 1, "", err
	}
	root := filepath.Join(dir, app)
	origEnv := s.Env
	runEnv := slices.Clone(origEnv)
	if _, ok := s.LookupEnv("ASTRO_TELEMETRY_DISABLED"); !ok {
		runEnv = append(runEnv, "ASTRO_TELEMETRY_DISABLED=1")
	}
	if _, ok := s.LookupEnv("NEXT_TELEMETRY_DISABLED"); !ok {
		runEnv = append(runEnv, "NEXT_TELEMETRY_DISABLED=1")
	}
	if _, ok := s.LookupEnv("EXPO_NO_TELEMETRY"); !ok {
		runEnv = append(runEnv, "EXPO_NO_TELEMETRY=1")
	}
	s.Env = runEnv
	defer func() {
		s.Env = origEnv
	}()
	run := func(command, cwd string) error {
		s.Progress(command)
		beforeGroups := s.Groups()
		findRoot := func() int {
			for _, g := range s.Groups() {
				if !slices.Contains(beforeGroups, g) {
					return g
				}
			}
			return 0
		}
		tracker := startDescendantTracker(findRoot)
		r, err := s.RunContext(s.Context(), command, cwd, sys.Options{KillGroupOnExit: true})
		reapErr := tracker.stopAndReap(findRoot)
		fmt.Fprint(s.Stderr, r.Output)
		if err == nil {
			err = reapErr
		}
		if err != nil {
			return fmt.Errorf("%s: %w", command, err)
		}
		if r.Status != 0 {
			return fmt.Errorf("%s exited %d", command, r.Status)
		}
		return nil
	}
	defer func() {
		var interrupted *sys.Interrupted
		if errors.As(err, &interrupted) {
			exit = interrupted.ExitCode()
		}
	}()
	if named {
		for i, command := range commands {
			cwd := root
			if i == 0 {
				cwd = dir
			}
			stepReady := ready
			if i == 3 && stepReady == nil {
				stepReady = defaultRunReady(stack, command)
			}
			if i == 3 && stepReady != nil {
				err = runUntilReady(s, command, cwd, stepReady)
			} else {
				err = run(command, cwd)
			}
			if err != nil {
				return 1, "", fmt.Errorf("%s: %w", []string{"create", "build", "test", "run"}[i], err)
			}
			if i == 0 {
				if err = requireDirectory(root); err != nil {
					return 1, "", err
				}
			}
		}
	} else {
		lastCmdIdx := -1
		for i, command := range commands {
			if !strings.HasPrefix(command, "cd ") {
				lastCmdIdx = i
			}
		}
		cwd := dir
		for i, command := range commands {
			if strings.HasPrefix(command, "cd ") {
				next := strings.TrimPrefix(command, "cd ")
				if filepath.IsAbs(next) {
					cwd = next
				} else {
					cwd = filepath.Join(cwd, next)
				}
				continue
			}
			stepReady := ready
			if i != lastCmdIdx {
				stepReady = nil
			} else if stepReady == nil {
				stepReady = defaultRunReady(stack, command)
			}
			if stepReady != nil {
				err = runUntilReady(s, command, cwd, stepReady)
			} else {
				err = run(command, cwd)
			}
			if err != nil {
				return 1, "", err
			}
			if stack == "expo-react-native" {
				if err = fixupExpoAppJSON(root, app); err != nil {
					return 1, "", err
				}
			}
		}
	}
	if err = requireDirectory(root); err != nil {
		return 1, "", err
	}
	if err = fixupGeneratedProject(stack, app, root); err != nil {
		return 1, "", err
	}
	if err = writeCaptureScripts(stack, stackTargetName(stack, app), root); err != nil {
		return 1, "", err
	}
	if err = writeSpec(stack, app, root); err != nil {
		return 1, "", err
	}
	if err = ensureGitignore(stack, app, root); err != nil {
		return 1, "", err
	}
	if stack == "elixir-phoenix-liveview" && !named {
		if err = os.WriteFile(filepath.Join(root, "Makefile"), []byte(makefile), 0o644); err != nil {
			return 1, "", err
		}
		for _, env := range []string{"dev", "test"} {
			name := filepath.Join(root, "config", env+".exs")
			var data []byte
			data, err = os.ReadFile(name)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					err = nil
					continue
				}
				return 1, "", err
			}
			text := string(data)
			if !hostname.MatchString(text) {
				continue
			}
			text = hostname.ReplaceAllStringFunc(text, func(line string) string {
				indent := line[:strings.Index(line, "hostname:")]
				return indent + "hostname: System.get_env(\"PGHOST\", \"localhost\"),\n" + indent + "port: String.to_integer(System.get_env(\"PGPORT\", \"5432\")),"
			})
			if err = os.WriteFile(name, []byte(text), 0o644); err != nil {
				return 1, "", err
			}
		}
	}
	if err = cleanBuildOutputs(stack, app, root); err != nil {
		return 1, "", err
	}
	if err = runStackChecks(run, stack, root, named); err != nil {
		return 1, "", err
	}
	if err = cleanBuildOutputs(stack, app, root); err != nil {
		return 1, "", err
	}
	if err = initGitRepo(run, stack, root); err != nil {
		return 1, "", err
	}
	return 0, root, nil
}
