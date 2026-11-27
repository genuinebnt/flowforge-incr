package analysis

import (
	"strings"
	"testing"

	"flowforge/internal/workflow"
)

func progress(id, status string, ms uint64, deps ...string) Progress {
	return Progress{Task: workflow.Task{ID: id, DurationMS: ms, DependsOn: deps}, Status: status, Attempts: 1}
}

func TestExplain(t *testing.T) {
	got := Explain([]Progress{
		progress("done", "succeeded", 1),
		progress("busy", "running", 1),
		progress("small", "pending", 1, "done"),
		progress("big", "pending", 50, "done"),
		progress("stuck", "pending", 1, "small", "busy", "done"),
	}, CriticalPathFirst, 1)

	byID := map[string]Explanation{}
	for _, e := range got {
		byID[e.ID] = e
	}
	if byID["big"].Rank != 1 || byID["small"].Rank != 2 || byID["big"].State != Ready {
		t.Fatalf("%+v", got)
	}
	if !strings.Contains(byID["big"].Reason, "all 1 slots") {
		t.Fatal(byID["big"].Reason)
	}
	if s := byID["stuck"]; s.State != Blocked || s.Reason != "waiting for busy, small" {
		t.Fatalf("%+v", s)
	}
}

func TestExplainNamesTheFailure(t *testing.T) {
	got := Explain([]Progress{progress("a", "failed", 1), progress("b", "skipped", 1, "a")}, InOrder, 1)
	if got[1].Reason != "never started: a failed" {
		t.Fatal(got[1].Reason)
	}
}
