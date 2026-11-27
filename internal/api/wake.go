package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"

	"flowforge/internal/cloudtasks"
)

// wakeHook makes the dispatcher look for work now. The most a caller can do
// with it is cause an early poll, and it still requires a secret.
//
// It is outside /v1: it belongs to the infrastructure, not to API users.
func (s *Server) wakeHook(w http.ResponseWriter, r *http.Request) {
	given := sha256.Sum256([]byte(r.Header.Get(cloudtasks.TokenHeader)))
	want := sha256.Sum256([]byte(s.WakeToken))
	// Hashing first gives equal lengths, which constant-time comparison needs.
	if subtle.ConstantTimeCompare(given[:], want[:]) != 1 {
		writeError(w, http.StatusUnauthorized, "unauthenticated", "invalid wake token")
		return
	}
	if s.Wake != nil {
		s.Wake()
	}
	w.WriteHeader(http.StatusNoContent)
}
