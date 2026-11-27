package workerapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"flowforge/internal/engine"
	"flowforge/internal/jobs"
	"flowforge/internal/workflow"
)

type fake struct {
	ttl     time.Duration
	failure string
}

func (f *fake) Lease(_ context.Context, worker string, ttl time.Duration) (jobs.Lease, error) {
	f.ttl = ttl
	if worker == "idle" {
		return jobs.Lease{}, jobs.ErrNoWork
	}
	return jobs.Lease{JobID: "ex/2/a/b", Token: 7, TTL: ttl, Job: engine.Job{
		ExecutionID: "ex", Attempt: 2,
		Task: workflow.Task{ID: "a/b", DurationMS: 5, DependsOn: []string{"z"}, TimeoutMS: 9},
	}}, nil
}

func (f *fake) Heartbeat(_ context.Context, _ string, token int64, _ time.Duration) error {
	if token != 7 {
		return jobs.ErrLeaseLost
	}
	return nil
}

func (f *fake) Complete(_ context.Context, _ string, _ int64, failure string) error {
	f.failure = failure
	return errors.New("database at 10.0.0.1 is down")
}

// The client must behave like the Source it stands for, errors included.
func TestRoundTrip(t *testing.T) {
	source := &fake{}
	server := httptest.NewServer(Handler(source, slog.New(slog.DiscardHandler)))
	defer server.Close()
	c := &Client{BaseURL: server.URL}
	ctx := t.Context()

	lease, err := c.Lease(ctx, "w", time.Second)
	if err != nil || lease.Token != 7 || lease.Job.Attempt != 2 || lease.Job.Task.ID != "a/b" || lease.Job.Task.TimeoutMS != 9 {
		t.Fatalf("%+v %v", lease, err)
	}
	if _, err := c.Lease(ctx, "idle", time.Second); !errors.Is(err, jobs.ErrNoWork) {
		t.Fatal(err)
	}
	if _, err := c.Lease(ctx, "w", 24*time.Hour); err != nil || source.ttl != maxTTL {
		t.Fatalf("ttl not clamped: %v", source.ttl)
	}
	if err := c.Heartbeat(ctx, "j", 7, time.Second); err != nil {
		t.Fatal(err)
	}
	if err := c.Heartbeat(ctx, "j", 6, time.Second); !errors.Is(err, jobs.ErrLeaseLost) {
		t.Fatal(err)
	}
	err = c.Complete(ctx, "j", 7, "boom")
	if err == nil || source.failure != "boom" || strings.Contains(err.Error(), "10.0.0.1") {
		t.Fatalf("%v %q", err, source.failure)
	}
}
