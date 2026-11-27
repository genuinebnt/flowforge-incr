package api

import (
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
