package main

import (
	"encoding/json"
	"os"

	"github.com/KogenAI/kogen-setup/setup"
)

func main() {
	var in struct {
		Role    string   `json:"role"`
		Command string   `json:"command"`
		Env     []string `json:"env"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&in); err != nil {
		panic(err)
	}
	args := map[string]any{}
	if in.Role == "check" {
		args["checks"] = []any{map[string]any{"name": "t", "run": in.Command}}
	} else {
		args[in.Role] = []any{in.Command}
	}
	_, problems := setup.Validate(args, setup.InitContext{Env: in.Env})
	if problems == nil {
		problems = []string{}
	}
	if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"problems": problems}); err != nil {
		panic(err)
	}
}
