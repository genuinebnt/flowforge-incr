package client

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"

	"flowforge/internal/event"
)

// A server that drops the connection after every two events and repeats the
// last one it sent. The watcher must still see 1..7 once each.
func TestWatchResumesWithoutGapsOrDuplicates(t *testing.T) {
	var resumedFrom []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		last := r.Header.Get("Last-Event-ID")
		resumedFrom = append(resumedFrom, last)
		after, _ := strconv.Atoi(last)
		fmt.Fprint(w, ": connected\n\n")
		for seq := max(1, after); seq <= min(7, after+2); seq++ { // includes a repeat
			kind := event.TaskStarted
			if seq == 7 {
				kind = event.ExecutionSucceeded
			}
			fmt.Fprintf(w, "id: %d\nevent: %s\ndata: {\"seq\":%d,\"type\":%q}\n\n", seq, kind, seq, kind)
		}
	}))
	defer server.Close()
	c, err := New(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	var seen []int64
	err = c.Watch(t.Context(), "ex", 0, func(e event.Event) error { seen = append(seen, e.Seq); return nil })
	if err != nil || !slices.Equal(seen, []int64{1, 2, 3, 4, 5, 6, 7}) {
		t.Fatalf("seen %v, err %v, resumed from %v", seen, err, resumedFrom)
	}
}

func TestWatchStopsOnAClientError(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":"not_found","message":"no such execution"}}`))
	}))
	defer server.Close()
	c, err := New(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Watch(t.Context(), "ex", 0, nil); err == nil || err.Error() != "no such execution" || calls != 1 {
		t.Fatalf("%v after %d calls", err, calls)
	}
}
