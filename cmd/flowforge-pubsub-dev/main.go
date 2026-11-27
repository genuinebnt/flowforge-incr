// Command flowforge-pubsub-dev runs an in-memory Pub/Sub for local
// development. It keeps nothing, and must never be used in production.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"cloud.google.com/go/pubsub/v2/pstest"
)

func main() {
	address := os.Getenv("FLOWFORGE_PUBSUB_LISTEN")
	if address == "" {
		address = "127.0.0.1:8085"
	}
	server := pstest.NewServerWithAddress(address)
	defer server.Close()
	fmt.Printf("listening on %s\n", server.Addr)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
}
