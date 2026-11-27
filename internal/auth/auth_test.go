package auth

import (
	"strings"
	"testing"
)

const good = "alice:operator:alice-secret-token-1,bob:viewer:bob-secret-token-22"

func TestParseAndAuthenticate(t *testing.T) {
	tokens, err := Parse(good)
	if err != nil {
		t.Fatal(err)
	}
	if p, ok := tokens.Authenticate("bob-secret-token-22"); !ok || p != (Principal{"bob", Viewer}) || p.Role.CanWrite() {
		t.Fatalf("%+v %v", p, ok)
	}
	for _, wrong := range []string{"", "bob-secret-token-2", "alice"} {
		if _, ok := tokens.Authenticate(wrong); ok {
			t.Errorf("%q authenticated", wrong)
		}
	}
	if (Principal{}).Role.CanWrite() {
		t.Fatal("the zero principal must not write")
	}
}

func TestParseRejectsWithoutLeakingSecrets(t *testing.T) {
	for _, config := range []string{
		"", "alice", "alice:root:supersecretvalue-123", "alice:viewer:short",
		":viewer:supersecretvalue-123",
		"a:viewer:supersecretvalue-123,a:viewer:supersecretvalue-456",
		"a:viewer:supersecretvalue-123,b:viewer:supersecretvalue-123",
	} {
		_, err := Parse(config)
		if err == nil {
			t.Errorf("%q accepted", config)
		} else if strings.Contains(err.Error(), "supersecret") {
			t.Errorf("error leaks a token: %v", err)
		}
	}
}
