package api

import (
	"crypto/sha256"
	"net/http"

	"flowforge/internal/store/postgres"
)

// IdempotencyHeader lets a client repeat a request safely.
//
// The problem: a client sends "start", and the connection drops before the
// answer arrives. Did it happen? Retrying might start the work twice; not
// retrying might mean it never starts. With a key chosen by the client, the
// server recognises the retry and gives the first answer again.
const IdempotencyHeader = "Idempotency-Key"

const maxKeyBytes = 200

// anonymous owns keys until callers have identities (step 16).
const anonymous = "anonymous"

// idempotencyKey returns nil when the client sent no key.
//
// The hash covers what the request means (method and path). Reusing a key for a
// different request is a client bug, and answering it with the earlier result
// would hide that bug.
func idempotencyKey(r *http.Request, principal string) (*postgres.IdempotencyKey, error) {
	key := r.Header.Get(IdempotencyHeader)
	if key == "" {
		return nil, nil
	}
	if len(key) > maxKeyBytes {
		return nil, badRequest("%s must be at most %d bytes", IdempotencyHeader, maxKeyBytes)
	}
	hash := sha256.Sum256([]byte(r.Method + " " + r.URL.EscapedPath()))
	return &postgres.IdempotencyKey{Principal: principal, Key: key, RequestHash: hash[:]}, nil
}
