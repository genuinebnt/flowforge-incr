package api

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Server-Sent Events: one long HTTP response, written to as things happen.
//
//	id: 4
//	event: task.succeeded
//	data: {"seq":4,...}
//	(blank line)
//
// A line starting with ":" is a comment. SSE suits this because the traffic
// goes one way, it is ordinary HTTP, and it has resumption built in: a client
// that reconnects sends the last id it saw as Last-Event-ID.

const (
	defaultStreamPoll      = 200 * time.Millisecond
	defaultStreamHeartbeat = 15 * time.Second
	// streamWriteTimeout is how long one write may block. A client that stops
	// reading is disconnected; it can reconnect and continue where it was.
	streamWriteTimeout = 10 * time.Second
)

func wantsStream(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "text/event-stream")
}

// streamEvents sends the execution's past events, then new ones as they are
// recorded, and ends after the final one.
//
// # Slow clients
//
// There is no per-client queue to overflow. The database is the buffer: the
// next batch is read only after the previous one has been written, so a slow
// client simply reads more slowly, and memory per client stays at one batch.
//
// # Finding new events
//
// The log is polled. That costs one query per stream per interval. The
// alternative, being notified (PostgreSQL LISTEN/NOTIFY), is quicker and
// cheaper when idle, but a lost notification must still be covered by a poll.
func (s *Server) streamEvents(w http.ResponseWriter, r *http.Request) {
	// The header wins: on reconnect it is newer than the original URL.
	cursor := r.Header.Get("Last-Event-ID")
	if cursor == "" {
		cursor = r.URL.Query().Get("after")
	}
	after, err := eventCursor(cursor)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id := r.PathValue("id")
	// Read once before sending headers, so an unknown execution is a plain 404.
	events, err := s.Store.Events(r.Context(), id, after, maxPageSize)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	control := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)

	send := func(text string) error {
		// This replaces the server's overall write timeout, which would cut every
		// stream off, with a limit on each write.
		if err := control.SetWriteDeadline(time.Now().Add(streamWriteTimeout)); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return err
		}
		if _, err := fmt.Fprint(w, text); err != nil {
			return err
		}
		return control.Flush() // or it sits in a buffer until the response ends
	}
	if err := send(": connected\n\n"); err != nil {
		return
	}

	poll := time.NewTicker(orDefault(s.StreamPoll, defaultStreamPoll))
	defer poll.Stop()
	heartbeat := orDefault(s.StreamHeartbeat, defaultStreamHeartbeat)
	lastSent := time.Now()
	for {
		for _, e := range events {
			data, err := json.Marshal(e) // one line: JSON escapes newlines
			if err != nil {
				s.Log.ErrorContext(r.Context(), "encode event", "error", err)
				return
			}
			if err := send(fmt.Sprintf("id: %d\nevent: %s\ndata: %s\n\n", e.Seq, e.Type, data)); err != nil {
				return
			}
			after, lastSent = e.Seq, time.Now()
			if e.Type.Final() {
				return
			}
		}
		if len(events) < maxPageSize {
			// Caught up. A comment now and then keeps proxies from closing an idle
			// connection, and finds out that the client has gone.
			if time.Since(lastSent) >= heartbeat {
				if err := send(": heartbeat\n\n"); err != nil {
					return
				}
				lastSent = time.Now()
			}
			// A client that already has the final event gets an empty, ended
			// stream instead of waiting for ever.
			if done, err := s.finished(r.Context(), id, after); err != nil || done {
				return
			}
			select {
			case <-r.Context().Done():
				return
			case <-s.drainSignal(): // or open streams would hold up shutdown
				return
			case <-poll.C:
			}
		}
		if events, err = s.Store.Events(r.Context(), id, after, maxPageSize); err != nil {
			if r.Context().Err() == nil {
				s.Log.ErrorContext(r.Context(), "read events", "error", err)
			}
			return
		}
	}
}

// finished reports whether the execution has ended and everything it produced is
// at or before after.
func (s *Server) finished(ctx context.Context, id string, after int64) (bool, error) {
	if after == 0 {
		return false, nil
	}
	last, err := s.Store.Events(ctx, id, after-1, 1)
	return err == nil && len(last) == 1 && last[0].Seq == after && last[0].Type.Final(), err
}

func (s *Server) drainSignal() <-chan struct{} { return s.Drain }

func orDefault(d, fallback time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return fallback
}
