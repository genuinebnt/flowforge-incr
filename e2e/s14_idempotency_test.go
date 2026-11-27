package e2e

import (
	"sync"
	"testing"

	"flowforge/internal/pgtest"
)

func TestIdempotencyKey(t *testing.T) {
	db := pgtest.Schema(t)
	a, b := startServer(t, db), startServer(t, db)
	a.createWorkflow(newSpec(newTask("a")))
	other := newSpec(newTask("a"))
	other.Name = "other"
	a.createWorkflow(other)

	// Ten identical requests, spread over two servers, at the same moment.
	var wg sync.WaitGroup
	ids := make([]string, 10)
	for i := range ids {
		wg.Go(func() {
			s := []*server{a, b}[i%2]
			r := s.send("POST", "/v1/workflows/w/executions", "", "Idempotency-Key", "order-42")
			if r.status == 202 {
				var e execution
				s.expect(r, 202, &e)
				ids[i] = e.ID
			}
		})
	}
	wg.Wait()
	for _, id := range ids {
		if id == "" || id != ids[0] {
			t.Fatalf("ids differ: %v", ids)
		}
	}
	r := a.send("POST", "/v1/workflows/w/executions", "", "Idempotency-Key", "order-42")
	if r.header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("%+v", r)
	}
	var list struct {
		Items []execution `json:"items"`
	}
	r = a.send("GET", "/v1/executions", "")
	a.expect(r, 200, &list)
	if len(list.Items) != 1 {
		t.Fatalf("%d executions", len(list.Items))
	}
	a.expectError(a.send("POST", "/v1/workflows/other/executions", "", "Idempotency-Key", "order-42"),
		422, "idempotency_key_reused")
}
