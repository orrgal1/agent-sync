// Package cli implements the agent-sync command-line interface.
package cli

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

const usage = `agent-sync coordinates coding agents on one machine.

Usage:
  agent-sync <command> [arguments]

Commands:
  lock <resource>        acquire a named lock
  unlock <resource>      release a named lock
  locks                  list held locks
  port claim <project>   claim the project's stable port
  port ls                list project -> port mappings
  port release <project> release the project's port
  help                   show this help
`

// Run dispatches CLI arguments (without the program name) and returns an exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return ExitUsage
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return ExitOK
	case "lock", "unlock", "locks":
		return notImplemented(stderr, args[0])
	case "port":
		return runPort(args[1:], stderr)
	default:
		fmt.Fprintf(stderr, "agent-sync: unknown command %q\n\n", args[0])
		fmt.Fprint(stderr, usage)
		return ExitUsage
	}
}

func runPort(args []string, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stderr, "agent-sync: port requires a subcommand (claim, ls, release)\n")
		return ExitUsage
	}
	switch args[0] {
	case "claim", "ls", "release":
		return notImplemented(stderr, "port "+args[0])
	default:
		fmt.Fprintf(stderr, "agent-sync: unknown port subcommand %q\n", args[0])
		return ExitUsage
	}
}

func notImplemented(stderr io.Writer, cmd string) int {
	fmt.Fprintf(stderr, "agent-sync: %s: not implemented\n", cmd)
	return ExitNotImplemented
}
