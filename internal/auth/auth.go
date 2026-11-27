// Package auth identifies callers and decides what they may do.
//
// Authentication answers "who is this?" and authorization answers "may they do
// that?". They are separate functions here so that either can change alone.
//
// This is deliberately basic: static API tokens with two roles. It has no
// expiry or revocation short of a restart.
package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
)

// Role is what a caller is allowed to do.
type Role string

// Viewers may read. Operators may also change things.
const (
	Viewer   Role = "viewer"
	Operator Role = "operator"
)

// CanWrite reports whether the role may change anything. An unknown role may
// not: permissions are granted, never assumed.
func (r Role) CanWrite() bool { return r == Operator }

// Principal is an authenticated caller.
type Principal struct {
	Name string
	Role Role
}

// minTokenBytes rejects tokens short enough to guess.
const minTokenBytes = 16

// Tokens maps API tokens to principals.
type Tokens struct {
	// Keys are SHA-256 hashes of tokens. The server then never keeps a token it
	// could leak, and looking up a hash reveals nothing through timing: an
	// attacker cannot choose hashes that share a prefix with a real one.
	byHash map[[sha256.Size]byte]Principal
}

// Parse reads "name:role:token" entries separated by commas.
func Parse(config string) (*Tokens, error) {
	t := &Tokens{byHash: map[[sha256.Size]byte]Principal{}}
	names := map[string]bool{}
	for i, entry := range strings.Split(config, ",") {
		parts := strings.SplitN(strings.TrimSpace(entry), ":", 3)
		// Error messages must never quote the entry: it holds a secret.
		if len(parts) != 3 || parts[0] == "" {
			return nil, fmt.Errorf("token entry %d: want name:role:token", i+1)
		}
		name, role, token := parts[0], Role(parts[1]), parts[2]
		switch {
		case role != Viewer && role != Operator:
			return nil, fmt.Errorf("token entry %d: role must be %s or %s", i+1, Viewer, Operator)
		case len(token) < minTokenBytes:
			return nil, fmt.Errorf("token entry %d: the token must be at least %d characters", i+1, minTokenBytes)
		case names[name]:
			return nil, fmt.Errorf("token entry %d: the name %q is used twice", i+1, name)
		}
		hash := sha256.Sum256([]byte(token))
		if _, taken := t.byHash[hash]; taken {
			return nil, errors.New("two entries share one token")
		}
		names[name] = true
		t.byHash[hash] = Principal{name, role}
	}
	return t, nil
}

// Authenticate returns the principal a token belongs to.
func (t *Tokens) Authenticate(token string) (Principal, bool) {
	p, ok := t.byHash[sha256.Sum256([]byte(token))]
	return p, ok
}

type contextKey struct{} // unexported, so no other package can set the value

// WithPrincipal attaches the caller to a context.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, contextKey{}, p)
}

// From returns the caller attached to ctx. The zero Principal may not write.
//
// Port note: Rust frameworks usually pass this as a typed extractor, which the
// compiler can require. This lookup can silently come back empty.
func From(ctx context.Context) Principal {
	p, _ := ctx.Value(contextKey{}).(Principal)
	return p
}
