// Command kogen-setup exposes the Init workflow to developers as JSON.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor/claudecode"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-setup/generate"
	"github.com/KogenAI/kogen-setup/setup"
	"github.com/KogenAI/kogen-verification/verify"
)

type configuration struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type result struct {
	Exit          int            `json:"exit"`
	Configuration *configuration `json:"configuration"`
	Error         *string        `json:"error"`
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == claudecode.HookSubcommand {
		os.Exit(claudecode.RunHook(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
	sys.MaybeSupervise(os.Args[1:])
	sys.EnableSupervisor()
	if len(os.Args) > 1 && os.Args[1] == "generate" {
		os.Exit(runGenerate(os.Args[2:]))
	}
	if len(os.Args) != 2 {
		message := "usage: kogen-setup <checkout>"
		fmt.Fprintln(os.Stderr, message)
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(result{Exit: 2, Error: &message}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(2)
	}
	env := os.Environ()
	s := sys.NewWith(env, os.Args[1])
	s.Stdout, s.Stderr = os.Stderr, os.Stderr
	exit, err := setup.Init(s.Context(), s, setup.InitInput{
		Client:       provider.NewClient("dev"),
		Tools:        verify.Tools{Node: os.Getenv("KOGEN_NODE"), Quint: os.Getenv("KOGEN_QUINT"), Cucumber: os.Getenv("KOGEN_CUCUMBER")},
		KogenVersion: "dev",
	})
	r := result{Exit: exit}
	if err != nil {
		message := err.Error()
		r.Error = &message
		if se, ok := sys.AsError(err); ok {
			fmt.Fprint(os.Stderr, se.Render())
		} else {
			fmt.Fprintln(os.Stderr, message)
		}
	}
	if repo, err := git.Open(s.Cwd, s.Env); err == nil {
		if _, err := project.LoadConfig(repo.Dir); err == nil {
			if content, err := os.ReadFile(filepath.Join(repo.Dir, project.ConfigPath)); err == nil && utf8.Valid(content) {
				r.Configuration = &configuration{Path: project.ConfigPath, Content: string(content)}
			}
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(r); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(exit)
}

const generateUsage = "usage: kogen-setup generate [--menu <prefix>] [--starting-point <n>] [--generator-help] <stack> [<app> <dir> [-- <generator-flag>...]]"

// runGenerate keeps scaffold output separate from Init's configuration report.
func runGenerate(args []string) int {
	r := struct {
		Exit  int     `json:"exit"`
		Path  *string `json:"path"`
		Error *string `json:"error"`
	}{}
	var err error
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	menu := flags.String("menu", "https://stack.menu/generators/", "generator menu prefix")
	startingPoint := flags.Int("starting-point", 1, "1-based starting point index")
	generatorHelp := flags.Bool("generator-help", false, "print generator help commands without creating an app")
	parseErr := flags.Parse(args)
	rest := flags.Args()
	var extraFlags []string
	var validArgs bool
	if *generatorHelp {
		validArgs = parseErr == nil && len(rest) == 1
	} else {
		validArgs = parseErr == nil && (len(rest) == 3 || (len(rest) >= 4 && rest[3] == "--"))
		if validArgs && len(rest) >= 4 {
			extraFlags = rest[4:]
		}
	}
	if !validArgs {
		r.Exit = 2
		err = fmt.Errorf("%s", generateUsage)
	} else {
		cwd, cwdErr := os.Getwd()
		if cwdErr != nil {
			r.Exit, err = 1, cwdErr
		} else {
			s := sys.NewWith(os.Environ(), cwd)
			s.Stdout, s.Stderr = os.Stderr, os.Stderr
			stop := s.WatchSignals()
			defer stop()
			defer func() { sys.Terminate(s.Groups()) }()
			if *generatorHelp {
				r.Exit, err = generate.Help(s, rest[0], *menu, *startingPoint)
			} else {
				var path string
				r.Exit, path, err = generate.GenerateWith(s, rest[0], rest[1], rest[2], *menu, generate.Options{
					StartingPoint: *startingPoint,
					ExtraFlags:    extraFlags,
				})
				if path != "" {
					r.Path = &path
				}
			}
		}
	}
	if err != nil {
		message := err.Error()
		r.Error = &message
		fmt.Fprintln(os.Stderr, message)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(r); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return r.Exit
}
