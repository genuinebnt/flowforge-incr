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
	"strings"
	"time"

	"flowforge/internal/apitypes"
)

const maxResponseBytes = 32 << 20

// Client is safe for concurrent use.
type Client struct {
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
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string { return e.Message }

// IsRetryable reports whether a request that failed with err might succeed if
// sent again: the server could not be reached, or answered 429 or 5xx.
func IsRetryable(err error) bool {
	if apiErr, ok := errors.AsType[*APIError](err); ok {
		return apiErr.Status == http.StatusTooManyRequests || apiErr.Status >= 500
	}
	_, isTransport := errors.AsType[*url.Error](err)
	return isTransport && !errors.Is(err, context.Canceled)
}

// call sends one request. A nil body sends none, and a nil out ignores the
// response body. It returns the status of a successful response.
func (c *Client) call(ctx context.Context, method, path string, body []byte, out any) (int, error) {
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
		var wrapped apitypes.ErrorBody
		if err := json.Unmarshal(data, &wrapped); err != nil || wrapped.Error.Code == "" {
			// Not ours: perhaps a proxy's error page.
			return res.StatusCode, &APIError{res.StatusCode, "", "the server answered " + res.Status}
		}
		return res.StatusCode, &APIError{res.StatusCode, wrapped.Error.Code, wrapped.Error.Message}
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return res.StatusCode, fmt.Errorf("decode the response: %w", err)
		}
	}
	return res.StatusCode, nil
}

func get[T any](ctx context.Context, c *Client, path string) (T, error) {
	var out T
	_, err := c.call(ctx, http.MethodGet, path, nil, &out)
	return out, err
}

// SaveWorkflow uploads a definition. created is false if nothing changed.
func (c *Client) SaveWorkflow(ctx context.Context, definition []byte) (w apitypes.WorkflowSummary, created bool, err error) {
	status, err := c.call(ctx, http.MethodPost, "/v1/workflows", definition, &w)
	return w, status == http.StatusCreated, err
}

// Workflows lists workflows.
func (c *Client) Workflows(ctx context.Context) (apitypes.WorkflowList, error) {
	return get[apitypes.WorkflowList](ctx, c, "/v1/workflows")
}

// Workflow returns one workflow with its definition.
func (c *Client) Workflow(ctx context.Context, id string) (apitypes.Workflow, error) {
	// PathEscape: an id may contain "/" or "?".
	return get[apitypes.Workflow](ctx, c, "/v1/workflows/"+url.PathEscape(id))
}

// StartExecution starts a run of the workflow's latest version.
func (c *Client) StartExecution(ctx context.Context, workflowID string) (apitypes.Execution, error) {
	var out apitypes.Execution
	_, err := c.call(ctx, http.MethodPost, "/v1/workflows/"+url.PathEscape(workflowID)+"/executions", nil, &out)
	return out, err
}

// Execution returns one execution and its tasks.
func (c *Client) Execution(ctx context.Context, id string) (apitypes.Execution, error) {
	return get[apitypes.Execution](ctx, c, "/v1/executions/"+url.PathEscape(id))
}

// Executions lists executions.
func (c *Client) Executions(ctx context.Context) (apitypes.ExecutionList, error) {
	return get[apitypes.ExecutionList](ctx, c, "/v1/executions")
}
