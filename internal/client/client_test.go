package client

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
)

// Every retry must carry the same key, or retrying would create duplicates.
func TestStartRetriesWithOneKey(t *testing.T) {
	var mu sync.Mutex
	var keys []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		if len(keys) < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"id":"ex-1"}`))
	}))
	defer server.Close()
	c, err := New(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	e, err := c.StartExecution(t.Context(), "w", "")
	if err != nil || e.ID != "ex-1" || len(keys) != 3 || keys[0] == "" || len(slices.Compact(keys)) != 1 {
		t.Fatalf("%+v %v keys %q", e, err, keys)
	}
}

func TestStartDoesNotRetryClientErrors(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":"not_found","message":"no such workflow"}}`))
	}))
	defer server.Close()
	c, err := New(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.StartExecution(t.Context(), "w", ""); err == nil || calls != 1 {
		t.Fatalf("err %v, calls %d", err, calls)
	}
}
