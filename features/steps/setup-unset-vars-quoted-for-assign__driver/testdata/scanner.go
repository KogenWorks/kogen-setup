package main

import (
	"encoding/json"
	"os"

	"github.com/KogenAI/kogen-setup/setup"
)

func main() {
	names := setup.ObserveQuotedUnsetVariables(os.Args[1])
	if err := json.NewEncoder(os.Stdout).Encode(append([]string{}, names...)); err != nil {
		panic(err)
	}
}
