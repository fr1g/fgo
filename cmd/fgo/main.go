package main

import (
	"os"

	"github.com/fr1g/fgo/internal/cli"
)

/// Agent:::main run the fgo command line
func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
