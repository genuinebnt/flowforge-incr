package e2e

import (
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

// The exact bound is proved with a fake clock in the engine's tests. From
// outside, counting running tasks over several requests is not one snapshot and
// would be flaky. Elapsed time is reliable: if only two tasks may run at once,
// eight 400 ms tasks cannot finish in under 1.6 s.
func TestWorkerPoolSpansExecutions(t *testing.T) {
	s := startServer(t, pgtest.Schema(t), "FLOWFORGE_WORKERS=2")
	s.createWorkflow(newSpec(task{ID: "a", DurationMS: 400}, task{ID: "b", DurationMS: 400}))
	began := time.Now()
	var ids []string
	for range 4 {
		ids = append(ids, s.startExecution("w").ID)
	}
	for _, id := range ids {
		s.awaitStatus(id, "succeeded")
	}
	// The upper bound is below the 3.2 s that one task at a time would need.
	if took := time.Since(began); took < 1600*time.Millisecond || took > 3100*time.Millisecond {
		t.Fatalf("took %v", took)
	}
}
