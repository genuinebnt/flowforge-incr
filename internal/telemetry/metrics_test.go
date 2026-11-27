package telemetry

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"flowforge/internal/engine"
)

func scrape(t *testing.T, m *Metrics) string {
	t.Helper()
	rec := httptest.NewRecorder()
	m.Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))
	body, _ := io.ReadAll(rec.Body)
	return string(body)
}

func TestRunnerCountsOutcomes(t *testing.T) {
	m := New()
	if !strings.Contains(scrape(t, m), `flowforge_task_attempts_total{outcome="failed"} 0`) {
		t.Fatal("series must exist before the first event")
	}
	run := func(ctx context.Context, err error) {
		_ = m.Runner(engine.RunnerFunc(func(context.Context, engine.Job) error { return err })).Run(ctx, engine.Job{})
	}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	run(t.Context(), nil)
	run(t.Context(), errors.New("x"))
	run(cancelled, context.Canceled)
	got := scrape(t, m)
	for _, outcome := range []string{"succeeded", "failed", "cancelled"} {
		if !strings.Contains(got, `flowforge_task_attempts_total{outcome="`+outcome+`"} 1`) {
			t.Fatalf("%s missing:\n%s", outcome, got)
		}
	}
}

func TestABrokenBacklogDoesNotHideOtherMetrics(t *testing.T) {
	m := New()
	m.WatchBacklogs(Backlogs{
		"jobs":   func(context.Context) (Backlog, error) { return Backlog{3, 2 * time.Second}, nil },
		"outbox": func(context.Context) (Backlog, error) { return Backlog{}, errors.New("db down") },
	})
	got := scrape(t, m)
	if !strings.Contains(got, `flowforge_backlog_items{queue="jobs"} 3`) || !strings.Contains(got, "flowforge_tasks_running") ||
		strings.Contains(got, `queue="outbox"`) {
		t.Fatal(got)
	}
}
