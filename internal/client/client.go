// Package client calls the FlowForge HTTP API.
//
// It depends only on the API's JSON types, never on the engine or the database.
// Anything the command line can do, any other program can do too.
package client

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"uuid"

	"flowforge/internal/apitypes"
)

const (
	maxResponseBytes = 32 << 20
	startAttempts    = 3
)

// Client is safe for concurrent use.
type Client struct {
	// Token, if set, is sent as a bearer token.
	Token string

	base string
	http *http.Client
}

// New returns a client for the server at baseURL.
func New(baseURL string) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("invalid API URL %q", baseURL)
	}
	// Never rely on the default client: it has no timeout at all.
	return &Client{base: strings.TrimRight(baseURL, "/"), http: &http.Client{Timeout: 30 * time.Second}}, nil
}

// APIError is an error answer from the server. Code is stable; Message is for
// people.
type APIError struct {
	Status    int
	Code      string
	Message   string
	RequestID string
}

func (e *APIError) Error() string {
	// For a server fault, the id is what an operator needs to find the cause.
	if e.Status >= 500 && e.RequestID != "" {
		return e.Message + " (request id " + e.RequestID + ")"
	}
	return e.Message
}

// IsRetryable reports whether a request that failed with err might succeed if
// sent again: the server could not be reached, or answered 429 or 5xx.
func IsRetryable(err error) bool {
	if apiErr, ok := errors.AsType[*APIError](err); ok {
		return apiErr.Status == http.StatusTooManyRequests || apiErr.Status >= 500
	}
	_, isTransport := errors.AsType[*url.Error](err)
	return isTransport && !errors.Is(err, context.Canceled)
}

// call sends one request. headers are name, value pairs. A nil body sends
// none, and a nil out ignores the response body. It returns the status of a successful response.
func (c *Client) call(ctx context.Context, method, path string, body []byte, out any, headers ...string) (int, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, reader)
	if err != nil {
		return 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := c.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("call the API: %w", err)
	}
	defer res.Body.Close() // required, or the connection is never reused
	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes))
	if err != nil {
		return 0, fmt.Errorf("read the response: %w", err)
	}
	// http.Client does not treat 4xx or 5xx as an error. We do.
	if res.StatusCode >= 300 {
		return res.StatusCode, apiError(res, data)
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return res.StatusCode, fmt.Errorf("decode the response: %w", err)
		}
	}
	return res.StatusCode, nil
}

// apiError turns an unsuccessful response into an *APIError.
func apiError(res *http.Response, data []byte) *APIError {
	var wrapped apitypes.ErrorBody
	if err := json.Unmarshal(data, &wrapped); err != nil || wrapped.Error.Code == "" {
		// Not ours: perhaps a proxy's error page.
		return &APIError{Status: res.StatusCode, Message: "the server answered " + res.Status}
	}
	return &APIError{res.StatusCode, wrapped.Error.Code, wrapped.Error.Message, wrapped.Error.RequestID}
}

func get[T any](ctx context.Context, c *Client, path string) (T, error) {
	var out T
	_, err := c.call(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// CreateWorkflow uploads a new workflow.
func (c *Client) CreateWorkflow(ctx context.Context, definition []byte) (apitypes.WorkflowSummary, error) {
	var out apitypes.WorkflowSummary
	_, err := c.call(ctx, http.MethodPost, "/v1/workflows", definition, &out)
	return out, err
}

// UpdateWorkflow replaces the version the caller edited.
func (c *Client) UpdateWorkflow(ctx context.Context, id string, version int, definition []byte) (apitypes.WorkflowSummary, error) {
	var out apitypes.WorkflowSummary
	_, err := c.call(ctx, http.MethodPut, "/v1/workflows/"+url.PathEscape(id), definition, &out,
		"If-Match", `"`+strconv.Itoa(version)+`"`)
	return out, err
}

// Workflows returns one page. Pass "" for the first page.
func (c *Client) Workflows(ctx context.Context, cursor string) (apitypes.WorkflowList, error) {
	return get[apitypes.WorkflowList](ctx, c, "/v1/workflows?"+url.Values{"cursor": {cursor}}.Encode())
}

// Workflow returns one workflow with its definition.
func (c *Client) Workflow(ctx context.Context, id string) (apitypes.Workflow, error) {
	// PathEscape: an id may contain "/" or "?".
	return get[apitypes.Workflow](ctx, c, "/v1/workflows/"+url.PathEscape(id))
}

// Analysis returns the timing analysis of a workflow's latest version.
func (c *Client) Analysis(ctx context.Context, id string) (apitypes.Analysis, error) {
	return get[apitypes.Analysis](ctx, c, "/v1/workflows/"+url.PathEscape(id)+"/analysis")
}

// Impact says what delaying or failing one task of a workflow would affect.
func (c *Client) Impact(ctx context.Context, id, task string, delayMS uint64) (apitypes.Impact, error) {
	query := url.Values{"task": {task}, "delay_ms": {strconv.FormatUint(delayMS, 10)}}
	return get[apitypes.Impact](ctx, c, "/v1/workflows/"+url.PathEscape(id)+"/impact?"+query.Encode())
}

// StartExecution starts a run of the workflow's latest version.
//
// It may retry, which is only safe because every attempt carries the same
// idempotency key: the server creates at most one execution for it. Pass "" to
// have a key generated.
func (c *Client) StartExecution(ctx context.Context, workflowID, idempotencyKey string) (apitypes.Execution, error) {
	if idempotencyKey == "" {
		idempotencyKey = uuid.NewV4().String()
	}
	path := "/v1/workflows/" + url.PathEscape(workflowID) + "/executions"
	var out apitypes.Execution
	var err error
	for attempt := range startAttempts {
		if attempt > 0 {
			select {
			case <-time.After(time.Duration(attempt) * 200 * time.Millisecond):
			case <-ctx.Done():
				return out, err
			}
		}
		_, err = c.call(ctx, http.MethodPost, path, nil, &out, "Idempotency-Key", idempotencyKey)
		if !IsRetryable(err) {
			break
		}
	}
	return out, err
}

// Execution returns one execution and its tasks.
func (c *Client) Execution(ctx context.Context, id string) (apitypes.Execution, error) {
	return get[apitypes.Execution](ctx, c, "/v1/executions/"+url.PathEscape(id))
}

// Explain says why each task of an execution is where it is.
func (c *Client) Explain(ctx context.Context, id string) (apitypes.Explanations, error) {
	return get[apitypes.Explanations](ctx, c, "/v1/executions/"+url.PathEscape(id)+"/explain")
}

// CancelExecution asks for an execution to be cancelled.
func (c *Client) CancelExecution(ctx context.Context, id string) (apitypes.Execution, error) {
	var out apitypes.Execution
	_, err := c.call(ctx, http.MethodPost, "/v1/executions/"+url.PathEscape(id)+"/cancel", nil, &out)
	return out, err
}

// Executions returns one page, newest first. Empty arguments match everything.
func (c *Client) Executions(ctx context.Context, workflowID, status, cursor string) (apitypes.ExecutionList, error) {
	query := url.Values{"workflow": {workflowID}, "status": {status}, "cursor": {cursor}}
	return get[apitypes.ExecutionList](ctx, c, "/v1/executions?"+query.Encode())
}
