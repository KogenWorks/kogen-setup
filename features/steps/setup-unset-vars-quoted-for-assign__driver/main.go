package main

import (
	"encoding/json"
	"os"

	"github.com/KogenAI/kogen-setup/setup"
)

func main() {
	args := map[string]any{"checks": []any{map[string]any{"name": "t", "run": os.Args[1]}}}
	_, problems := setup.Validate(args, setup.InitContext{Env: []string{}})
	if err := json.NewEncoder(os.Stdout).Encode(append([]string{}, problems...)); err != nil {
		panic(err)
	}
}
