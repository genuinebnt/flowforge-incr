package api

import (
	"errors"
	"net/http"
	"strings"

	"flowforge/internal/auth"
)

var (
	errUnauthenticated = errors.New("a valid bearer token is required")
	errForbidden       = errors.New("your role does not allow this")
)

// authenticate identifies the caller and enforces what their role allows. It
// wraps the whole /v1 tree, so a new route is protected without anyone having
// to remember to protect it.
func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal := auth.Principal{Name: "anonymous", Role: auth.Operator}
		if s.Tokens != nil {
			address := s.clientAddress(r)
			if s.AuthFailures != nil {
				// Checked before the token, or a blocked guesser could keep testing.
				if blocked, retryAfter := s.AuthFailures.Exhausted(address); blocked {
					s.tooMany(w, r, retryAfter)
					return
				}
			}
			scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
			found, ok := s.Tokens.Authenticate(token)
			if !strings.EqualFold(scheme, "Bearer") || !ok {
				if s.AuthFailures != nil {
					s.AuthFailures.Allow(address) // only failures use up this allowance
				}
				w.Header().Set("WWW-Authenticate", "Bearer")
				s.fail(w, r, errUnauthenticated)
				return
			}
			principal = found
		}
		// Deny by default: anything that is not a read needs write permission.
		if r.Method != http.MethodGet && r.Method != http.MethodHead && !principal.Role.CanWrite() {
			s.fail(w, r, errForbidden)
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), principal)))
	})
}
