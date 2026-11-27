package api

import (
	"errors"
	"math"
	"net"
	"net/http"
	"strconv"
	"time"

	"flowforge/internal/auth"
)

var errRateLimited = errors.New("too many requests")

// tooMany answers 429 and says when to come back. A client that is told when to
// retry does not have to guess, and guessing usually means retrying too soon.
func (s *Server) tooMany(w http.ResponseWriter, r *http.Request, retryAfter time.Duration) {
	seconds := max(1, int(math.Ceil(retryAfter.Seconds())))
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	s.fail(w, r, errRateLimited)
}

// limitCallers applies the per-caller limit. It runs after authentication, so
// one noisy caller cannot use up another's allowance.
func (s *Server) limitCallers(next http.Handler) http.Handler {
	if s.RateLimit == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ok, retryAfter := s.RateLimit.Allow(auth.From(r.Context()).Name); !ok {
			s.tooMany(w, r, retryAfter)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientAddress is the network peer. X-Forwarded-For is not used: any client
// can write it. Behind a trusted proxy this needs revisiting (step 38).
func clientAddress(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
