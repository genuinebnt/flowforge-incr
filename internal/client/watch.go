package client

import (
	"bufio"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"flowforge/internal/event"
)

// maxEventBytes bounds one line of a stream.
const maxEventBytes = 1 << 20

// maxReconnects is how many attempts in a row may fail without any event.
const maxReconnects = 30

// Watch calls handle for every event of an execution after the given sequence
// number, in order and exactly once, until the final event. It reconnects when
// the stream breaks, asking only for what it has not yet seen.
//
// handle is never called twice for one event, even if the server repeats some.
func (c *Client) Watch(ctx context.Context, id string, after int64, handle func(event.Event) error) error {
	failures := 0
	for {
		before := after
		final, err := c.stream(ctx, id, &after, handle)
		if final {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil && !IsRetryable(err) && !isBrokenStream(err) {
			return err
		}
		if after > before {
			failures = 0 // progress was made
		} else if failures++; failures > maxReconnects {
			return fmt.Errorf("gave up watching after %d attempts: %v", maxReconnects, err)
		}
		select {
		case <-time.After(min(time.Duration(failures+1)*200*time.Millisecond, 3*time.Second)):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

type brokenStream struct{ cause error }

func (b *brokenStream) Error() string { return "event stream broke: " + b.cause.Error() }

func isBrokenStream(err error) bool { _, ok := err.(*brokenStream); return ok }

// stream reads one connection. final is true once the last event is handled.
func (c *Client) stream(ctx context.Context, id string, after *int64, handle func(event.Event) error) (final bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.base+"/v1/executions/"+url.PathEscape(id)+"/events", nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Last-Event-ID", strconv.FormatInt(*after, 10))
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	// A client timeout covers reading the whole body, which would end every
	// stream. The context is what bounds a watch.
	res, err := (&http.Client{Transport: c.http.Transport}).Do(req)
	if err != nil {
		return false, fmt.Errorf("call the API: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(io.LimitReader(res.Body, maxEventBytes))
		return false, apiError(res, data)
	}

	lines := bufio.NewScanner(res.Body)
	lines.Buffer(nil, maxEventBytes)
	var data strings.Builder
	for lines.Scan() {
		line := lines.Text()
		switch {
		case line == "": // a blank line ends one message
			if data.Len() == 0 {
				continue
			}
			var e event.Event
			if err := json.Unmarshal([]byte(data.String()), &e); err != nil {
				return false, fmt.Errorf("decode an event: %w", err)
			}
			data.Reset()
			if e.Seq <= *after {
				continue // already handled
			}
			if err := handle(e); err != nil {
				return false, err
			}
			*after = e.Seq // advanced only after handling succeeded
			if e.Type.Final() {
				return true, nil
			}
		case strings.HasPrefix(line, "data:"):
			data.WriteString(strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " "))
		}
		// "id:", "event:" and comments repeat what is in data, or are keep-alives.
	}
	if err := lines.Err(); err != nil {
		return false, &brokenStream{err}
	}
	return false, nil // ended early, for example because the server is draining
}
