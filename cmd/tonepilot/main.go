// Command tonepilot compares local guitar recordings and safely edits copies
// of BOSS GX-1 Livesets.
package main

import (
	"fmt"
	"io"
	"os"
)

const (
	exitOK      = 0
	exitFailure = 1 // refusal or failed operation
	exitUsage   = 2
)

const usage = `tonepilot compares local guitar recordings and safely edits copies of BOSS GX-1 Livesets.

Usage:

	tonepilot <command> [flags]

Commands:

	diff	Compare two Livesets and refuse unexpected differences
	edit	Create a copy of a Liveset with one changed parameter
	help	Show this help
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the command named by args[0] and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}

	switch args[0] {
	case "diff":
		return diff(args[1:], stdout, stderr)
	case "edit":
		return edit(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return exitOK
	default:
		fmt.Fprintf(stderr, "tonepilot: unknown command %q\n\n%s", args[0], usage)
		return exitUsage
	}
}
