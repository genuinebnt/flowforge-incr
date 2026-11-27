package e2e

import (
	"testing"
	"time"

	"flowforge/internal/pgtest"
)

func fanOut(width, ms int) spec {
	s := newSpec(newTask("start"))
	var all []string
	for i := range width {
		id := "p" + string(rune('a'+i))
		s.Tasks = append(s.Tasks, task{ID: id, DurationMS: ms, DependsOn: []string{"start"}})
		all = append(all, id)
	}
	s.Tasks = append(s.Tasks, newTask("zend", all...))
	return s
}

func running(e execution) (n int) {
	for _, t := range e.Tasks {
		if t.Status == "running" {
			n++
		}
	}
	return n
}

func TestIndependentTasksRunTogetherUpToTheLimit(t *testing.T) {
	s := startServer(t, pgtest.Schema(t), "FLOWFORGE_MAX_PARALLEL_TASKS=3")
	s.createWorkflow(fanOut(6, 700))
	began := time.Now()
	e := s.startExecution("w")
	peak := 0
	s.await(e.ID, "success", func(e execution) bool {
		peak = max(peak, running(e))
		return e.Status == "succeeded"
	})
	if peak != 3 {
		t.Fatalf("peak parallelism %d, want 3", peak)
	}
	// Six 700 ms tasks, three at a time: two rounds, not six.
	if took := time.Since(began); took > 3*time.Second {
		t.Fatalf("took %v", took)
	}
}
