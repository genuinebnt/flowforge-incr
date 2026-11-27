// Package workerapi is the HTTP protocol between the scheduler and its workers:
// jobs.Source carried over the network.
//
// It is an internal API on its own port, so that a public load balancer cannot
// reach it by a routing mistake.
//
// Workers pull. Nothing needs to know which workers exist or where they are, so
// adding one means only starting it, and a busy one simply stops asking.
package workerapi

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"flowforge/internal/engine"
	"flowforge/internal/jobs"
	"flowforge/internal/workflow"
)

const (
	pathLease     = "/internal/v1/jobs/lease"
	pathHeartbeat = "/internal/v1/jobs/heartbeat"
	pathComplete  = "/internal/v1/jobs/complete"

	// A worker may not choose any lease length it likes: a huge one would keep a
	// dead worker's job for ever.
	minTTL, maxTTL = 100 * time.Millisecond, 5 * time.Minute
	maxBody        = 64 << 10
	maxFailure     = 4 << 10
)

type leaseRequest struct {
	Worker string `json:"worker"`
	TTLMS  int64  `json:"ttl_ms"`
}

type leaseResponse struct {
	JobID       string        `json:"job_id"`
	Token       int64         `json:"token"`
	TTLMS       int64         `json:"ttl_ms"`
	ExecutionID string        `json:"execution_id"`
	Attempt     int           `json:"attempt"`
	Task        workflow.Task `json:"task"`
	TraceParent string        `json:"trace_parent,omitzero"`
}

type updateRequest struct {
	// The job id travels in the body, since it contains slashes.
	JobID   string `json:"job_id"`
	Token   int64  `json:"token"`
	TTLMS   int64  `json:"ttl_ms,omitzero"`
	Failure string `json:"failure,omitzero"`
}

func clampTTL(ms int64) time.Duration {
	return min(max(time.Duration(ms)*time.Millisecond, minTTL), maxTTL)
}

// Handler serves the protocol on top of a jobs.Source.
func Handler(source jobs.Source, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	handle := func(path string, serve func(w http.ResponseWriter, r *http.Request) error) {
		mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBody)
			switch err := serve(w, r); {
			case err == nil:
			case errors.Is(err, jobs.ErrLeaseLost):
				http.Error(w, err.Error(), http.StatusConflict)
			case errors.Is(err, errBadRequest):
				http.Error(w, err.Error(), http.StatusBadRequest)
			default:
				log.ErrorContext(r.Context(), "worker request failed", "path", path, "error", err)
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		})
	}
	handle(pathLease, func(w http.ResponseWriter, r *http.Request) error {
		var req leaseRequest
		if err := read(r, &req); err != nil || req.Worker == "" {
			return errBadRequest
		}
		lease, err := source.Lease(r.Context(), req.Worker, clampTTL(req.TTLMS))
		if errors.Is(err, jobs.ErrNoWork) {
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
		if err != nil {
			return err
		}
		data, err := json.Marshal(leaseResponse{
			JobID: lease.JobID, Token: lease.Token, TTLMS: lease.TTL.Milliseconds(),
			ExecutionID: lease.Job.ExecutionID, Attempt: lease.Job.Attempt, Task: lease.Job.Task,
			TraceParent: lease.Job.TraceParent,
		})
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data) // if lost, the lease expires and is given out again
		return nil
	})
	update := func(apply func(context.Context, updateRequest) error) func(http.ResponseWriter, *http.Request) error {
		return func(w http.ResponseWriter, r *http.Request) error {
			var req updateRequest
			if err := read(r, &req); err != nil || req.JobID == "" {
				return errBadRequest
			}
			if err := apply(r.Context(), req); err != nil {
				return err
			}
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
	}
	handle(pathHeartbeat, update(func(ctx context.Context, u updateRequest) error {
		return source.Heartbeat(ctx, u.JobID, u.Token, clampTTL(u.TTLMS))
	}))
	handle(pathComplete, update(func(ctx context.Context, u updateRequest) error {
		return source.Complete(ctx, u.JobID, u.Token, strings.ToValidUTF8(u.Failure[:min(len(u.Failure), maxFailure)], ""))
	}))
	return mux
}

var errBadRequest = errors.New("bad request")

func read(r *http.Request, into any) error {
	data, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, into)
}

// Client is a jobs.Source that calls a remote scheduler.
type Client struct {
	BaseURL string
	HTTP    *http.Client
	// Sign, if set, adds credentials to each request.
	Sign func(*http.Request) error
}

var _ jobs.Source = (*Client)(nil)

func (c *Client) post(ctx context.Context, path string, in, out any) (int, error) {
	body, err := json.Marshal(in)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+path, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Sign != nil {
		if err := c.Sign(req); err != nil {
			return 0, err
		}
	}
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return 0, err
	}
	switch {
	case res.StatusCode == http.StatusConflict:
		return res.StatusCode, jobs.ErrLeaseLost
	case res.StatusCode >= 300:
		return res.StatusCode, fmt.Errorf("scheduler answered %s: %s", res.Status, strings.TrimSpace(string(data)))
	case out != nil && res.StatusCode == http.StatusOK:
		return res.StatusCode, json.Unmarshal(data, out)
	}
	return res.StatusCode, nil
}

// Lease implements jobs.Source.
func (c *Client) Lease(ctx context.Context, worker string, ttl time.Duration) (jobs.Lease, error) {
	var res leaseResponse
	status, err := c.post(ctx, pathLease, leaseRequest{worker, ttl.Milliseconds()}, &res)
	if err != nil {
		return jobs.Lease{}, err
	}
	if status == http.StatusNoContent {
		return jobs.Lease{}, jobs.ErrNoWork
	}
	return jobs.Lease{
		JobID: res.JobID, Token: res.Token, TTL: time.Duration(res.TTLMS) * time.Millisecond,
		Job: engine.Job{ExecutionID: res.ExecutionID, Attempt: res.Attempt, Task: res.Task, TraceParent: res.TraceParent},
	}, nil
}

// Heartbeat implements jobs.Source.
func (c *Client) Heartbeat(ctx context.Context, jobID string, token int64, ttl time.Duration) error {
	_, err := c.post(ctx, pathHeartbeat, updateRequest{JobID: jobID, Token: token, TTLMS: ttl.Milliseconds()}, nil)
	return err
}

// Complete implements jobs.Source.
func (c *Client) Complete(ctx context.Context, jobID string, token int64, failure string) error {
	_, err := c.post(ctx, pathComplete, updateRequest{JobID: jobID, Token: token, Failure: failure}, nil)
	return err
}
