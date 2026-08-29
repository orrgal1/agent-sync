// Command agent-syncd runs the local coordination service.
package main

import (
	"os"

	"github.com/orrgal1/agent-sync/internal/daemon"
)

func main() {
	os.Exit(daemon.Run(os.Args[1:], os.Stdout, os.Stderr))
}
