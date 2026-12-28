package setup

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-coordinator/record"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-executor/executor/antigravity"
	"github.com/KogenAI/kogen-executor/executor/claudecode"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
)

var initDefaultRouteModels = map[string]string{
	project.ExecutorClaudeCode:  "claude-sonnet-5-6",
	"anthropic":                 "claude-sonnet-5-6",
	project.ExecutorAntigravity: "gemini-4-neon-xhigh",
}

func initDefaultModel(route string, catalogModels []string) string {
	if model, ok := initDefaultRouteModels[route]; ok {
		return model
	}
	if len(catalogModels) > 0 {
		return catalogModels[0]
	}
	return ""
}

func initValidateModel(model string) error {
	if model == "" {
		return nil
	}
	if strings.TrimSpace(model) == "" {
		return sys.Fail("provider", "invalid_model", "model name must not be empty; pass one model identifier such as claude-sonnet-5-6 or gemini-4-neon-xhigh.", 4)
	}
	for _, r := range model {
		if r <= 0x20 || r == 0x7f {
			return sys.Fail("provider", "invalid_model", "model name must not contain whitespace or control characters; pass one model identifier such as claude-sonnet-5-6 or gemini-4-neon-xhigh.", 4)
		}
	}
	return nil
}

type initRoute struct{ name, model string }

func (r initRoute) selected(s *sys.Session) {
	s.Progress("kogen: selected " + r.name + " for discovery and shape, build and review")
}

func initSelectRoute(s *sys.Session, home string) (initRoute, error) {
	route, _, _, err := initSelectRouteTimed(s, home, "")
	return route, err
}

func initSelectRouteTimed(s *sys.Session, home, modelOverride string) (initRoute, bool, int64, error) {
	applyOverride := func(r initRoute) initRoute {
		if modelOverride != "" {
			r.model = modelOverride
		}
		return r
	}
	if s.Getenv("KOGEN_INIT_ROUTE") == project.ExecutorAntigravity {
		if _, err := exec.LookPath("agy"); err != nil {
			return initRoute{}, false, 0, sys.Fail("provider", "selection_required", "KOGEN_INIT_ROUTE=antigravity requires agy on PATH", 4)
		}
		route := applyOverride(initRoute{project.ExecutorAntigravity, initDefaultModel(project.ExecutorAntigravity, nil)})
		route.selected(s)
		return route, false, 0, nil
	}
	var routes []initRoute
	for _, p := range provider.Catalog() {
		if p.Name == "openai-compatible" {
			continue
		}
		if provider.RequireLogin(home, []provider.Role{{Provider: p.Name}}) == nil {
			model := ""
			if p.Name != "chatgpt" {
				model = initDefaultModel(p.Name, p.Models)
			}
			routes = append(routes, applyOverride(initRoute{p.Name, model}))
		}
	}
	if _, ok := provider.ClaudeCodeToken(home); ok {
		routes = append(routes, applyOverride(initRoute{project.ExecutorClaudeCode, initDefaultModel(project.ExecutorClaudeCode, nil)}))
	}
	if len(routes) == 0 {
		for _, line := range provider.Status(home) {
			if strings.HasPrefix(line, "openai-compatible:") {
				return initRoute{}, false, 0, sys.Fail("provider", "login", "OpenAI-compatible requires a host/base URL and model; a saved key alone is not a route. Sign in with a supported provider using kogen provider login.", 4)
			}
		}
		e := sys.Fail("provider", "login", "not signed in; run kogen provider login for a supported provider", 4)
		e.Lines = initLoginRouteLines()
		return initRoute{}, false, 0, e
	}
	if route, set, err := initRouteFromEnv(s, routes); set {
		return route, false, 0, err
	}
	waited := false
	var waitMS int64
	if len(routes) > 1 {
		s.Progress("Select a route for discovery and the initial shape, build and review roles:")
		for i, r := range routes {
			s.Progress(fmt.Sprintf("%d. %s", i+1, r.name))
		}
		st, err := os.Stdin.Stat()
		if err != nil || st.Mode()&os.ModeCharDevice == 0 {
			return initRoute{}, false, 0, sys.Fail("provider", "selection_required", initRouteNonterminalMessage(routes), 4)
		}
		waitStart := time.Now()
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		waitMS = time.Since(waitStart).Milliseconds()
		if err != nil {
			return initRoute{}, false, 0, sys.Fail("provider", "selection_required", "select a route; no choice was made", 4)
		}
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil || n < 1 || n > len(routes) {
			return initRoute{}, false, 0, sys.Fail("provider", "selection_required", "invalid route selection", 4)
		}
		waited = true
		routes = routes[n-1 : n]
	}
	routes[0].selected(s)
	return routes[0], waited, waitMS, nil
}

// initLoginRouteLines is the fixed detail under the no-login refusal. The variable names are
// literal text: nothing here reads the environment or a stored credential.
func initLoginRouteLines() []string {
	return []string{
		"browser sign-in: kogen provider login chatgpt",
		`no browser, Anthropic API key on standard input: printf '%s' "$ANTHROPIC_API_KEY" | kogen provider login anthropic`,
		`no browser, Claude Code token on standard input: printf '%s' "$CLAUDE_CODE_OAUTH_TOKEN" | kogen provider login claude-code`,
		"kogen provider --help lists every route",
		`sign-in guide: https://github.com/KogenWorks/kogen/blob/main/docs/getting-started.md, section "2. Sign in"`,
	}
}

func (r initRoute) models() map[string]project.Role {
	models := project.DefaultModels()
	if r.name == "chatgpt" {
		for k, v := range models {
			v.Provider = r.name
			if r.model != "" {
				v.Model = r.model
			}
			models[k] = v
		}
		return models
	}
	for _, name := range project.ModelRoles {
		effort := "high"
		if name == "build" {
			effort = "medium"
		}
		role := project.Role{Provider: r.name, Model: r.model, Effort: effort}
		if r.name == project.ExecutorClaudeCode || r.name == project.ExecutorAntigravity {
			role.Provider = ""
			role.Executor = r.name
		}
		models[name] = role
	}
	return models
}

func initRenderModels(route initRoute) string {
	var b strings.Builder
	b.WriteString("models:\n")
	models := route.models()
	for _, name := range project.ModelRoles {
		r := models[name]
		fmt.Fprintf(&b, "  %s:\n", name)
		if r.Provider != "" {
			fmt.Fprintf(&b, "    provider: %s\n", r.Provider)
		}
		if r.Executor != "" {
			fmt.Fprintf(&b, "    executor: %s\n", r.Executor)
		}
		fmt.Fprintf(&b, "    model: %s\n    effort: %s\n", r.Model, r.Effort)
	}
	return b.String()
}

func initExternalConverse(ctx context.Context, s *sys.Session, rec *record.Writer, home string, role project.Role, input []any, vctx InitContext) (InitProposal, []executor.Usage, error) {
	dir, err := os.MkdirTemp("", "kogen-init-executor-")
	if err != nil {
		return InitProposal{}, nil, err
	}
	defer os.RemoveAll(dir)
	schema, err := json.Marshal(submitConfigurationDef()["parameters"])
	if err != nil {
		return InitProposal{}, nil, err
	}
	var a executor.Executor
	root := s.Cwd
	guardCheckout := false
	switch role.Executor {
	case project.ExecutorAntigravity:
		// Discovery consumes only the committed inputs supplied in the brief.
		root = dir
		a = antigravity.New()
	case project.ExecutorClaudeCode:
		guardCheckout = true
		token, _ := provider.ClaudeCodeToken(home)
		exe, err := os.Executable()
		if err != nil {
			return InitProposal{}, nil, err
		}
		a = claudecode.New(claudecode.Options{Home: home, Env: s.Env, Stderr: s.Stderr, Token: token, HookCommand: []string{exe, claudecode.HookSubcommand}})
	default:
		return InitProposal{}, nil, sys.Fail("provider", "selection_required", "unsupported discovery executor", 4)
	}
	var guard *checkoutGuard
	if guardCheckout {
		guard, err = newCheckoutGuard(root, s.Env)
		if err != nil {
			return InitProposal{}, nil, err
		}
	}
	var currentRound atomic.Int64
	currentRound.Store(1)
	var emit executor.Sink
	if rec != nil {
		emit = func(ev map[string]any) {
			name, _ := ev["event"].(string)
			if name == "" {
				return
			}
			if name == "executor_tool" {
				_ = rec.Event("ask", "tool_use", initToolUseFields(int(currentRound.Load()), ev))
				return
			}
			if strings.HasPrefix(name, "executor_") {
				fields := make(map[string]any, len(ev))
				for k, v := range ev {
					if k == "event" {
						continue
					}
					fields[k] = v
				}
				_ = rec.Event("ask", name, fields)
			}
		}
	}
	body, _ := json.Marshal(input)
	session, err := a.Start(ctx, executor.Task{Role: executor.RoleShape, Root: root, Home: home, Dir: dir, Model: role.Model, Effort: role.Effort, Schema: schema, Brief: executor.Brief{Stable: InitInstructions(), Dynamic: string(body)}}, emit)
	if guard != nil {
		if guardErr := guard.check(); guardErr != nil {
			if session != nil {
				session.Close()
			}
			return InitProposal{}, nil, guardErr
		}
	}
	if err != nil {
		return InitProposal{}, nil, err
	}
	defer session.Close()
	var rounds []executor.Usage
	feedback := ""
	var problems []string
	for attempt := 0; attempt < 2; attempt++ {
		round := attempt + 1
		currentRound.Store(int64(round))
		problems = nil
		turnStart := time.Now()
		result, err := session.Round(ctx, executor.Input{Feedback: feedback})
		if rec != nil {
			modelName := result.Usage.Model
			if modelName == "" {
				modelName = role.Model
			}
			_ = rec.Event("ask", "model_turn", map[string]any{
				"role":    "init",
				"round":   round,
				"model":   modelName,
				"effort":  role.Effort,
				"wall_ms": time.Since(turnStart).Milliseconds(),
				"usage":   initExternalUsageMap(result.Usage),
			})
		}
		rounds = append(rounds, result.Usage)
		if guard != nil {
			if guardErr := guard.check(); guardErr != nil {
				return InitProposal{}, rounds, guardErr
			}
		}
		if err != nil {
			if role.Executor == project.ExecutorAntigravity {
				return InitProposal{}, rounds, sys.Fail("provider", "executor_failed", "Antigravity discovery failed: "+err.Error(), 4)
			}
			return InitProposal{}, rounds, err
		}
		var args map[string]any
		if json.Unmarshal(result.Structured, &args) == nil && args != nil {
			var proposal InitProposal
			proposal, problems = Validate(args, vctx)
			if len(problems) == 0 {
				return proposal, rounds, nil
			}
			feedback = "invalid: " + strings.Join(problems, "; ")
		} else {
			feedback = "Answer with a valid configuration."
		}
	}
	return InitProposal{}, rounds, initInvalidError(problems)
}

// initExternalUsageLine is the progress counters for the rounds that ran: their sum in the
// provider.Usage.Line format, or usage=unknown when any round lacks Input, Cached or Output.
// Claude Code reports no reasoning, so a nil Reasoning counts as 0.
func initExternalUsageLine(rounds []executor.Usage) string {
	var sum provider.Usage
	for _, u := range rounds {
		if u.Input == nil || u.Cached == nil || u.Output == nil {
			return "usage=unknown"
		}
		r := provider.Usage{Input: *u.Input, Cached: *u.Cached, Output: *u.Output}
		if u.Reasoning != nil {
			r.Reasoning = *u.Reasoning
		}
		sum = sum.Add(r)
	}
	return sum.Line()
}

func initExternalUsageMap(u executor.Usage) map[string]any {
	opt := func(p *int) any {
		if p == nil {
			return nil
		}
		return *p
	}
	complete := u.Input != nil && u.Cached != nil && u.Output != nil
	write := opt(u.CacheWrite)
	if write == nil && complete {
		write = 0
	}
	reasoning := opt(u.Reasoning)
	if reasoning == nil && complete {
		reasoning = 0
	}
	return map[string]any{
		"input":     opt(u.Input),
		"cached":    opt(u.Cached),
		"write":     write,
		"output":    opt(u.Output),
		"reasoning": reasoning,
	}
}

func initToolUseFields(round int, ev map[string]any) map[string]any {
	name, _ := ev["name"].(string)
	if name == "" {
		name, _ = ev["tool"].(string)
	}
	if name == "" {
		name = "unknown"
	}
	if rn, ok := initInt64Field(ev["round"]); ok && rn >= 0 {
		round = int(rn)
	}
	elapsedMS, _ := initInt64Field(ev["elapsed_ms"])
	if elapsedMS < 0 {
		elapsedMS = 0
	}
	return map[string]any{
		"role":       "init",
		"round":      round,
		"name":       name,
		"elapsed_ms": elapsedMS,
		"status":     initExecutorToolStatus(ev),
	}
}

func initExecutorToolStatus(ev map[string]any) string {
	if denied, _ := ev["denied"].(bool); denied {
		return "refused"
	}
	if resErr, _ := ev["result_error"].(bool); resErr {
		return "failed"
	}
	if isErr, _ := ev["is_error"].(bool); isErr {
		return "failed"
	}
	if unans, _ := ev["unanswered"].(bool); unans {
		return "failed"
	}
	return "ok"
}

func initInt64Field(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	case float64:
		return int64(n), true
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i, true
		}
	}
	return 0, false
}
