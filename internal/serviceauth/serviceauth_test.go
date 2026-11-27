package serviceauth

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func keys(t *testing.T, config string) Keys {
	t.Helper()
	k, err := ParseKeys(config)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

var (
	oldKey = strings.Repeat("o", 32)
	newKey = strings.Repeat("n", 32)
)

func TestVerify(t *testing.T) {
	now := time.Unix(1_000_000, 0)
	signer := keys(t, oldKey)
	token, err := signer.Sign("worker-1", "scheduler", now)
	if err != nil {
		t.Fatal(err)
	}
	if subject, err := signer.Verify(token, "scheduler", now.Add(30*time.Second)); err != nil || subject != "worker-1" {
		t.Fatalf("%q %v", subject, err)
	}
	// During rotation both keys are accepted.
	if _, err := keys(t, newKey+","+oldKey).Verify(token, "scheduler", now); err != nil {
		t.Fatal(err)
	}
	payload, _, _ := strings.Cut(token, ".")
	for label, c := range map[string]struct {
		keys            Keys
		token, audience string
		at              time.Time
	}{
		"expired":         {signer, token, "scheduler", now.Add(2 * time.Minute)},
		"from the future": {signer, token, "scheduler", now.Add(-time.Minute)},
		"wrong audience":  {signer, token, "audit", now},
		"wrong key":       {keys(t, newKey), token, "scheduler", now},
		"empty":           {signer, "", "scheduler", now},
		"no signature":    {signer, payload + ".", "scheduler", now},
	} {
		if _, err := c.keys.Verify(c.token, c.audience, c.at); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s was accepted", label)
		}
	}
}

// Changing any single character of the payload must invalidate the token.
func TestAnyTamperingIsDetected(t *testing.T) {
	now := time.Now()
	k := keys(t, oldKey)
	token, err := k.Sign("w", "a", now)
	if err != nil {
		t.Fatal(err)
	}
	payload, _, _ := strings.Cut(token, ".")
	for i := range payload {
		changed := []byte(token)
		changed[i] ^= 1
		if _, err := k.Verify(string(changed), "a", now); err == nil {
			t.Fatalf("position %d", i)
		}
	}
}

func TestShortKeysAreRefused(t *testing.T) {
	if _, err := ParseKeys("short"); err == nil {
		t.Fatal("accepted")
	}
}
