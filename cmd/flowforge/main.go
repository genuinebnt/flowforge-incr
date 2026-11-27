// Command flowforge validates and runs workflows.
package main

import (
	"os"

	"flowforge/internal/cli"
)

// main stays tiny on purpose. All behaviour lives in cli.Run, which receives
// its arguments and output streams as parameters, so it never reaches for
// process globals and can be exercised like any other function.
func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
