// Package cli implements the ContextKit command line interface.
package cli

import (
	"context"
	"fmt"
	"io"
)

const Version = "1.0.0"

// Run executes a command and returns its process exit status.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprint(stdout, Help)
		return 0
	}
	if args[0] == "version" || args[0] == "--version" {
		fmt.Fprintln(stdout, Version)
		return 0
	}
	fmt.Fprintf(stderr, "unknown command %q; run contextkit --help\n", args[0])
	return 2
}

const Help = `ContextKit — local repository context for coding assistants

Usage: contextkit <command> [options]

Commands:
  init       Write a default configuration
  analyze    Summarize the repository
  map        Show the repository structure
  context    Generate a context package
  integrate  Write assistant integration artifacts
  watch      Update the index when files change
  version    Print the version

Run contextkit <command> --help for command options.
`
