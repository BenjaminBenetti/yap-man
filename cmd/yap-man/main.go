// Command yap-man is a self-hosted voice dictation client for Linux.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/BenjaminBenetti/yap-man/internal/version"
)

// main runs the command line and exits with its status.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes one command and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "version" {
		_, _ = fmt.Fprintln(stdout, version.Version)
		return 0
	}
	_, _ = fmt.Fprintln(stderr, "usage: yap-man version")
	return 2
}
