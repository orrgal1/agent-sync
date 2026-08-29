// Package daemon implements the agent-syncd background service.
package daemon

import (
	"fmt"
	"io"
)

// Exit codes.
const (
	ExitOK             = 0
	ExitUsage          = 2
	ExitNotImplemented = 3
)

const usage = `agent-syncd is the local coordination service for coding agents.

Usage:
  agent-syncd [flags]

Flags:
  -h, --help   show this help

The daemon serves lock and port-registry requests from the agent-sync CLI.
`

// Run parses daemon arguments (without the program name) and returns an exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	for _, a := range args {
		switch a {
		case "-h", "--help", "help":
			fmt.Fprint(stdout, usage)
			return ExitOK
		default:
			fmt.Fprintf(stderr, "agent-syncd: unknown argument %q\n\n", a)
			fmt.Fprint(stderr, usage)
			return ExitUsage
		}
	}
	fmt.Fprintln(stderr, "agent-syncd: not implemented")
	return ExitNotImplemented
}
