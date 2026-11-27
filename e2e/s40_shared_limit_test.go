package e2e

import (
	"testing"

	"flowforge/internal/pgtest"
)

// Requests alternate between two servers. With a shared store the caller gets
// one allowance in total; with local limiters it would get one per server.
func TestLimitIsSharedBetweenServers(t *testing.T) {
	for store, want := range map[string]int{"shared": 6, "local": 12} {
		t.Run(store, func(t *testing.T) {
			db := pgtest.Schema(t)
			env := []string{"FLOWFORGE_RATE_LIMIT=0.001:6", "FLOWFORGE_RATE_LIMIT_STORE=" + store}
			servers := []*server{startServer(t, db, env...), startServer(t, db, env...)}
			allowed := 0
			for i := range 20 {
				if servers[i%2].send("GET", "/v1/executions", "").status == 200 {
					allowed++
				}
			}
			if allowed != want {
				t.Fatalf("allowed %d, want %d", allowed, want)
			}
		})
	}
}
