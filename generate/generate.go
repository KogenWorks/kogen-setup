// Package generate scaffolds applications before setup.Init.
package generate

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-loop/sys"
)

//go:embed templates/phoenix/Makefile
var makefile string

var placeholder = regexp.MustCompile(`{{.*?}}`)
var stackName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
var appName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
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
// appended to the first (create) command.
type Options struct {
	StartingPoint int
	ExtraFlags    []string
}

func shellQuote(arg string) string {
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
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
		return 2, "", fmt.Errorf("app name must match ^[a-z][a-z0-9_]*$")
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
	address := strings.TrimRight(menu, "/") + "/" + stack + ".json"
	req, err := http.NewRequestWithContext(s.Context(), http.MethodGet, address, nil)
	if err != nil {
		return 1, "", fmt.Errorf("fetch %s: %w", address, err)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		if interrupted := s.Err(); interrupted != nil {
			return interrupted.(*sys.Interrupted).ExitCode(), "", interrupted
		}
		return 1, "", fmt.Errorf("fetch %s: %w", address, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return 1, "", fmt.Errorf("fetch %s: %s", address, response.Status)
	}
	var menuFile struct {
		StartingPoints []struct {
			Commands json.RawMessage `json:"commands"`
			RunReady json.RawMessage `json:"run_ready"`
		} `json:"starting_points"`
	}
	if err := json.NewDecoder(response.Body).Decode(&menuFile); err != nil {
		if interrupted := s.Err(); interrupted != nil {
			return interrupted.(*sys.Interrupted).ExitCode(), "", interrupted
		}
		return 1, "", fmt.Errorf("decode %s: %w", address, err)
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
	four := !named && len(commands) == 4
	if four {
		for i, command := range commands {
			if strings.TrimSpace(command) == "" {
				return 1, "", fmt.Errorf("missing command: %s", []string{"create", "build", "test", "run"}[i])
			}
		}
	}
	var ready *runReady
	if (named || four) && selected.RunReady != nil && string(selected.RunReady) != "null" {
		ready, err = parseRunReady(selected.RunReady)
		if err != nil {
			return 1, "", err
		}
	}
	for i, command := range commands {
		commands[i] = strings.ReplaceAll(command, "{{app}}", app)
		if bad := placeholder.FindString(commands[i]); bad != "" {
			return 1, "", fmt.Errorf("unsupported placeholder: %s", bad)
		}
	}
	if len(opts.ExtraFlags) > 0 {
		var b strings.Builder
		b.WriteString(commands[0])
		for _, flag := range opts.ExtraFlags {
			b.WriteByte(' ')
			b.WriteString(shellQuote(flag))
		}
		commands[0] = b.String()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 1, "", err
	}
	root := filepath.Join(dir, app)
	run := func(command, cwd string) error {
		s.Progress(command)
		r, err := s.RunContext(s.Context(), command, cwd, sys.Options{KillGroupOnExit: true})
		fmt.Fprint(s.Stderr, r.Output)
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
	if named || four {
		for i, command := range commands {
			cwd := root
			if i == 0 || four {
				cwd = dir
			}
			if i == 3 && ready != nil {
				err = runUntilReady(s, command, cwd, ready)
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
		if err = requireDirectory(root); err != nil {
			return 1, "", err
		}
		return 0, root, nil
	}
	cwd := dir
	for _, command := range commands {
		if strings.HasPrefix(command, "cd ") {
			next := strings.TrimPrefix(command, "cd ")
			if filepath.IsAbs(next) {
				cwd = next
			} else {
				cwd = filepath.Join(cwd, next)
			}
			continue
		}
		if err = run(command, cwd); err != nil {
			return 1, "", err
		}
	}
	if err = os.WriteFile(filepath.Join(root, "Makefile"), []byte(makefile), 0o644); err != nil {
		return 1, "", err
	}
	for _, env := range []string{"dev", "test"} {
		name := filepath.Join(root, "config", env+".exs")
		var data []byte
		data, err = os.ReadFile(name)
		if err != nil {
			return 1, "", err
		}
		text := string(data)
		if !hostname.MatchString(text) {
			return 1, "", fmt.Errorf("%s: missing hostname: \"localhost\" line", name)
		}
		text = hostname.ReplaceAllStringFunc(text, func(line string) string {
			indent := line[:strings.Index(line, "hostname:")]
			return indent + "hostname: System.get_env(\"PGHOST\", \"localhost\"),\n" + indent + "port: String.to_integer(System.get_env(\"PGPORT\", \"5432\")),"
		})
		if err = os.WriteFile(name, []byte(text), 0o644); err != nil {
			return 1, "", err
		}
	}
	for _, command := range []string{"make check", "git init", "git add -A", "git commit -m 'Initial Phoenix application'"} {
		if strings.HasPrefix(command, "git ") {
			command = git.UnsetPrefix() + command
		}
		if err = run(command, root); err != nil {
			return 1, "", err
		}
	}
	return 0, root, nil
}
