// Command flowforge validates and runs workflows.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"flowforge/internal/cli"
)

// main stays tiny on purpose: it connects process globals (arguments, streams,
// environment, signals) to cli.Run, which receives them as parameters.
func main() {
	// ctx is cancelled on Ctrl-C or on SIGTERM, the signal that process
	// managers and containers send to ask for a stop.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	// After the first signal, restore the default so that a second one kills the
	// process, in case it is stuck.
	context.AfterFunc(ctx, stop)
	code := cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, os.Getenv)
	stop()
	os.Exit(code) // note: os.Exit skips deferred calls, hence stop() above
}
