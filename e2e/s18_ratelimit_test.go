package e2e

import (
	"strconv"
	"testing"

	"flowforge/internal/pgtest"
)

func TestRateLimitIsPerCaller(t *testing.T) {
	s := startServer(t, pgtest.Schema(t), "FLOWFORGE_RATE_LIMIT=0.5:5", "FLOWFORGE_AUTH=",
		"FLOWFORGE_API_TOKENS=noisy:viewer:"+viewerToken+",calm:operator:"+operatorToken)
	get := func(token string) response {
		return s.send("GET", "/v1/workflows", "", "Authorization", "Bearer "+token)
	}
	for range 5 {
		s.expect(get(viewerToken), 200, nil)
	}
	r := get(viewerToken)
	s.expectError(r, 429, "rate_limited")
	if n, err := strconv.Atoi(r.header.Get("Retry-After")); err != nil || n < 1 || n > 3 {
		t.Fatalf("Retry-After = %q", r.header.Get("Retry-After"))
	}
	s.expect(get(operatorToken), 200, nil)
	for range 20 {
		s.expect(s.send("GET", "/healthz", ""), 204, nil) // probes are never limited
	}
}

func TestTokenGuessingIsThrottled(t *testing.T) {
	s := startServer(t, pgtest.Schema(t), "FLOWFORGE_AUTH=",
		"FLOWFORGE_API_TOKENS=ci:operator:"+operatorToken)
	guess := func(i int) response {
		return s.send("GET", "/v1/workflows", "", "Authorization", "Bearer guess-number-"+strconv.Itoa(i))
	}
	for i := range 10 {
		s.expectError(guess(i), 401, "unauthenticated")
	}
	s.expectError(guess(11), 429, "rate_limited")
	// Once blocked, even a correct guess reveals nothing.
	s.expectError(s.send("GET", "/v1/workflows", "", "Authorization", "Bearer "+operatorToken), 429, "rate_limited")
}
