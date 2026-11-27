package e2e

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"cloud.google.com/go/pubsub/v2/pstest"
	"github.com/jackc/pgx/v5"

	"flowforge/internal/pgtest"
)

// buildTool builds a command of this repository, unless env names a binary.
func buildTool(t *testing.T, name, env string) string {
	t.Helper()
	if custom := os.Getenv(env); custom != "" {
		return custom
	}
	path := filepath.Join(t.TempDir(), name)
	if out, err := exec.Command("go", "build", "-o", path, "../cmd/"+name).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return path
}

// start runs a long-lived process and kills it when the test ends.
func start(t *testing.T, binary string, env ...string) (*exec.Cmd, *lockedBuffer) {
	t.Helper()
	cmd := exec.Command(binary)
	cmd.Env = append(os.Environ(), env...)
	logs := &lockedBuffer{}
	cmd.Stderr = logs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
		if t.Failed() {
			t.Logf("%s:\n%s", filepath.Base(binary), logs)
		}
	})
	return cmd, logs
}

func query(t *testing.T, db, sql string, args ...any) (n int) {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	if err := conn.QueryRow(t.Context(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Phase 5's exit criterion: restarts and duplicate delivery corrupt nothing.
// The relay is made to publish everything twice, and the consumer is killed.
func TestAuditSurvivesDuplicatesAndRestarts(t *testing.T) {
	fake := pstest.NewServer()
	defer fake.Close()
	db := pgtest.Schema(t)
	env := []string{"PUBSUB_EMULATOR_HOST=" + fake.Addr, "FLOWFORGE_PUBLISHER=pubsub", "FLOWFORGE_PUBSUB_PROJECT=test"}
	s := startServer(t, db, env...)
	audit := buildTool(t, "flowforge-audit", "FLOWFORGE_AUDIT_BIN")
	auditEnv := append(env, "FLOWFORGE_DATABASE_URL="+db, "FLOWFORGE_PUBSUB_REDELIVER_AFTER=10s")
	first, _ := start(t, audit, auditEnv...)

	s.createWorkflow(newSpec(newTask("a"), newTask("b", "a")))
	e := s.startExecution("w")
	s.awaitStatus(e.ID, "succeeded")
	awaitPublished(t, fake, func(ids []string) bool { return len(ids) >= 7 })
	_ = first.Process.Kill()
	_ = first.Wait()

	// As if the relay had crashed before marking anything as sent.
	query(t, db, `WITH again AS (UPDATE outbox SET published_at = NULL RETURNING 1) SELECT count(*)::int FROM again`)
	awaitPublished(t, fake, func(ids []string) bool { return len(ids) >= 14 })
	start(t, audit, auditEnv...)

	// If the first consumer died holding a message, it comes back only when its
	// lease expires, and ordering holds the rest behind it. That can take a
	// minute, so the limit is generous. It is a limit, not the usual duration.
	deadline := time.Now().Add(100 * time.Second)
	for query(t, db, `SELECT count(*)::int FROM audit_log WHERE execution_id = $1`, e.ID) < 7 {
		if time.Now().After(deadline) {
			t.Fatal("audit log incomplete")
		}
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(time.Second) // let any further duplicates arrive
	total := query(t, db, `SELECT count(*)::int FROM audit_log`)
	distinct := query(t, db, `SELECT count(DISTINCT (execution_id, seq))::int FROM audit_log`)
	if total != 7 || distinct != 7 {
		t.Fatalf("%d rows, %d distinct, want 7 and 7", total, distinct)
	}
}
