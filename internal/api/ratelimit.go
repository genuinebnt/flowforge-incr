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
// X-Forwarded-For can be written by anyone, so it is read only when the network
// peer is a proxy we were told to trust. Each proxy appends the address it
// received the request from, so the list is read from the right: entries naming
// our own proxies are stepped over, and the first other address is the client.
// Everything further left is merely what that client claimed.
//
// More than one entry can be ours. A cloud load balancer appends the client and
// then its own address, so taking just the last entry would find the balancer,
// and every caller would look like one (step 56).
func (s *Server) clientAddress(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil || !s.trusted(peer) {
		return host
	}
	forwarded := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for _, entry := range slices.Backward(forwarded) {
		address, err := netip.ParseAddr(strings.TrimSpace(entry))
		if err != nil {
			break // nothing left of an unreadable entry can be relied on
		}
		if !s.trusted(address) {
			return address.String()
		}
	}
	return host
}

func (s *Server) trusted(address netip.Addr) bool {
	return slices.ContainsFunc(s.TrustedProxies, func(p netip.Prefix) bool { return p.Contains(address.Unmap()) })
}
