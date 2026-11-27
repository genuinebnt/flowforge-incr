package api

import (
	"context"
	"errors"
	"math"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"

	"flowforge/internal/auth"
)

var errRateLimited = errors.New("too many requests")

// Limiter decides whether a caller may proceed. A local one keeps its counts in
// memory; a shared one keeps them where every server can see them.
type Limiter interface {
	Allow(ctx context.Context, key string) (ok bool, retryAfter time.Duration, err error)
}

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
		ok, retryAfter, err := s.RateLimit.Allow(r.Context(), auth.From(r.Context()).Name)
		switch {
		case err != nil:
			// Fail open: a broken limiter should not take the whole API down. This
			// is a choice. Where the limit protects something that must never be
			// exceeded, such as money, fail closed instead.
			s.Log.ErrorContext(r.Context(), "rate limiter failed; allowing", "error", err)
		case !ok:
			s.tooMany(w, r, retryAfter)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientAddress is who the request really came from.
//
// X-Forwarded-For can be written by anyone, so it is believed only when the
// network peer is a proxy we were told to trust. Even then only the last entry
// counts: that is the one our proxy added. Earlier ones are the client's claim.
func (s *Server) clientAddress(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil || !slices.ContainsFunc(s.TrustedProxies, func(p netip.Prefix) bool { return p.Contains(peer.Unmap()) }) {
		return host
	}
	forwarded := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	if last, err := netip.ParseAddr(strings.TrimSpace(forwarded[len(forwarded)-1])); err == nil {
		return last.String()
	}
	return host
}
