// Package pgtest gives each test its own PostgreSQL schema.
package pgtest

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
)

// Env names the variable holding the URL of a disposable test database.
const Env = "FLOWFORGE_TEST_DATABASE_URL"

func connect(t testing.TB, target string) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(context.Background(), target)
	if err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	return conn
}

// Schema creates an empty schema and returns a URL that uses it. It skips the
// test when no test database is configured.
func Schema(t testing.TB) string {
	t.Helper()
	base := os.Getenv(Env)
	if base == "" {
		t.Skipf("%s is not set; run `make test`", Env)
	}
	u, err := url.Parse(base)
	if err != nil {
		t.Fatalf("%s must be a postgres:// URL: %v", Env, err)
	}
	name := "test_" + strings.ReplaceAll(uuid.NewV4().String(), "-", "")
	conn := connect(t, base)
	if _, err := conn.Exec(context.Background(), "CREATE SCHEMA "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { // runs before the connection is closed
		if _, err := conn.Exec(context.Background(), "DROP SCHEMA "+name+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	return u.String()
}

// KillAdvisoryLockHolder terminates the backend holding the advisory lock for
// key, and waits until the lock is gone.
func KillAdvisoryLockHolder(t testing.TB, target, key string) {
	t.Helper()
	conn := connect(t, target)
	// A bigint advisory key appears in pg_locks split into two 32-bit halves.
	const holders = `
		FROM pg_locks, (SELECT hashtextextended($1, 0) AS k) AS key
		WHERE locktype = 'advisory' AND objsubid = 1
		  AND database = (SELECT oid FROM pg_database WHERE datname = current_database())
		  AND classid::bigint = ((k >> 32) & 4294967295)
		  AND objid::bigint = (k & 4294967295)`
	tag, err := conn.Exec(context.Background(), "SELECT pg_terminate_backend(pid)"+holders, key)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("terminate lock holder: %d rows, %v", tag.RowsAffected(), err)
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		var held bool
		if err := conn.QueryRow(context.Background(), "SELECT EXISTS (SELECT 1"+holders+")", key).Scan(&held); err != nil {
			t.Fatal(err)
		}
		if !held {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("lock still held")
		}
	}
}
