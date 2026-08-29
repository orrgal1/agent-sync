// Command agent-sync is the CLI agents shell out to for coordination.
package main

import (
	"os"

	"github.com/orrgal1/agent-sync/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
