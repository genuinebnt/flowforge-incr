// Package serviceauth authenticates one service to another with short-lived
// signed tokens.
//
// Why not a static key, as users have (step 16)? A service token crosses the
// network on every request. One that expires in a minute and is only good for
// one audience is worth far less if it leaks.
//
// A token is two base64 parts, a payload and its HMAC-SHA256:
//
//	base64(payload) "." base64(hmac(key, payload part))
//
// HMAC uses one shared key, so anyone who can check a token can also make one.
// That is acceptable between two services of one system. Where it is not, use
// signatures with a public key, such as the OIDC identity tokens a cloud
// platform issues to services. This package is not a JWT implementation, and
// deliberately has no algorithm field to be tricked with.
package serviceauth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	// TTL is how long a token made by Sign is valid.
	TTL = time.Minute
	// leeway forgives small differences between two machines' clocks.
	leeway = 10 * time.Second
	// MinKeyBytes rejects keys short enough to guess.
	MinKeyBytes = 32
	// SchedulerAudience names the scheduler's internal API.
	SchedulerAudience = "flowforge-scheduler"
)

// ErrInvalid is returned for any token that is not acceptable. It does not say
// why: that would help someone forging one.
var ErrInvalid = errors.New("invalid service token")

type claims struct {
	Subject  string `json:"sub"`
	Audience string `json:"aud"`
	IssuedAt int64  `json:"iat"`
	Expires  int64  `json:"exp"`
}

var encoding = base64.RawURLEncoding

// Keys signs with the first key and accepts any. Two keys allow rotation with
// no outage: add the new one everywhere as second, then make it first, then
// drop the old one.
type Keys [][]byte

// ParseKeys reads keys separated by commas.
func ParseKeys(config string) (Keys, error) {
	var keys Keys
	for _, k := range strings.Split(config, ",") {
		if k = strings.TrimSpace(k); len(k) < MinKeyBytes {
			return nil, fmt.Errorf("each service key must be at least %d characters", MinKeyBytes)
		}
		keys = append(keys, []byte(k))
	}
	return keys, nil
}

func mac(key []byte, part string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(part))
	return h.Sum(nil)
}

// Sign makes a token saying that subject is calling audience.
func (k Keys) Sign(subject, audience string, now time.Time) (string, error) {
	payload, err := json.Marshal(claims{subject, audience, now.Unix(), now.Add(TTL).Unix()})
	if err != nil {
		return "", err
	}
	part := encoding.EncodeToString(payload)
	return part + "." + encoding.EncodeToString(mac(k[0], part)), nil
}

// Verify checks a token for the given audience and returns its subject.
func (k Keys) Verify(token, audience string, now time.Time) (string, error) {
	part, signature, ok := strings.Cut(token, ".")
	if !ok {
		return "", ErrInvalid
	}
	given, err := encoding.DecodeString(signature)
	if err != nil {
		return "", ErrInvalid
	}
	// The signature is checked before the payload is even parsed.
	genuine := false
	for _, key := range k {
		// hmac.Equal takes the same time however much matches. An ordinary
		// comparison would let an attacker find a signature byte by byte.
		genuine = genuine || hmac.Equal(given, mac(key, part))
	}
	if !genuine {
		return "", ErrInvalid
	}
	payload, err := encoding.DecodeString(part)
	if err != nil {
		return "", ErrInvalid
	}
	var c claims
	if err := json.Unmarshal(payload, &c); err != nil {
		return "", ErrInvalid
	}
	switch {
	case c.Audience != audience, // a token for another service is useless here
		now.After(time.Unix(c.Expires, 0).Add(leeway)),
		now.Before(time.Unix(c.IssuedAt, 0).Add(-leeway)),
		c.Expires-c.IssuedAt > int64(TTL.Seconds()), // refuse long-lived tokens
		c.Subject == "":
		return "", ErrInvalid
	}
	return c.Subject, nil
}

// Signer returns a function that adds a fresh token to a request.
func (k Keys) Signer(subject, audience string) func(*http.Request) error {
	return func(r *http.Request) error {
		token, err := k.Sign(subject, audience, time.Now())
		if err != nil {
			return err
		}
		r.Header.Set("Authorization", "Bearer "+token)
		return nil
	}
}

// Require lets through only requests with a valid token for audience.
func (k Keys) Require(audience string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if _, err := k.Verify(token, audience, time.Now()); err != nil || scheme != "Bearer" {
			http.Error(w, ErrInvalid.Error(), http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
