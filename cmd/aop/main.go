package main

import (
	"fmt"
	"os"

	"github.com/Suthankan1/agent-orchestration-platform/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
