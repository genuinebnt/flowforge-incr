package postgres_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"flowforge/internal/consumer"
	"flowforge/internal/event"
	"flowforge/internal/pgtest"
	"flowforge/internal/store/postgres"
)

func count(t *testing.T, url, query string) (n int) {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	if err := conn.QueryRow(t.Context(), query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func processor(s *postgres.Store, handle consumer.Handler) *consumer.Processor {
	return &consumer.Processor{Name: "audit", Inbox: s, Handle: handle, MaxAttempts: 3, Log: slog.New(slog.DiscardHandler)}
}

func payload(t *testing.T, seq int64) []byte {
	t.Helper()
	data, err := json.Marshal(event.Event{Version: 1, ExecutionID: "ex", Seq: seq, Type: event.TaskStarted, At: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// The same events delivered many times, concurrently: each takes effect once.
func TestDuplicateDeliveriesHaveOneEffect(t *testing.T) {
	url := pgtest.Schema(t)
	p := processor(open(t, url), consumer.Audit)
	var wg sync.WaitGroup
	for delivery := range 60 {
		data := payload(t, int64(delivery%6+1))
		wg.Go(func() {
			if p.Process(context.Background(), "b", data) != consumer.Ack {
				t.Error("not acknowledged")
			}
		})
	}
	wg.Wait()
	if n := count(t, url, `SELECT count(*) FROM audit_log`); n != 6 {
		t.Fatalf("%d rows, want 6", n)
	}
}

// A handler that fails after writing leaves nothing behind, neither the write
// nor the "processed" mark, so a later delivery can succeed.
func TestFailureRollsBackBoth(t *testing.T) {
	url := pgtest.Schema(t)
	s := open(t, url)
	fail := true
	p := processor(s, func(ctx context.Context, tx consumer.Tx, e event.Event) error {
		if err := consumer.Audit(ctx, tx, e); err != nil {
			return err
		}
		if fail {
			return errors.New("temporary")
		}
		return nil
	})
	if got := p.Process(t.Context(), "b", payload(t, 1)); got != consumer.Retry {
		t.Fatal("want retry")
	}
	if n := count(t, url, `SELECT (SELECT count(*) FROM audit_log) + (SELECT count(*) FROM inbox)`); n != 0 {
		t.Fatalf("%d rows left behind", n)
	}
	fail = false
	if got := p.Process(t.Context(), "b", payload(t, 1)); got != consumer.Ack {
		t.Fatal("want ack")
	}
	if n := count(t, url, `SELECT count(*) FROM audit_log`); n != 1 {
		t.Fatalf("%d rows", n)
	}
}

func TestPoisonMessagesAreSetAside(t *testing.T) {
	url := pgtest.Schema(t)
	p := processor(open(t, url), func(context.Context, consumer.Tx, event.Event) error {
		return errors.New("always broken")
	})
	var outcomes []consumer.Outcome
	for range 3 {
		outcomes = append(outcomes, p.Process(t.Context(), "b1", payload(t, 1)))
	}
	if outcomes[0] != consumer.Retry || outcomes[1] != consumer.Retry || outcomes[2] != consumer.Ack {
		t.Fatalf("%v", outcomes)
	}
	// Messages that can never succeed are set aside at once.
	for id, data := range map[string]string{
		"broker:2": `{ nope`, "broker:3": `{"version":99,"execution_id":"x","seq":1}`, "broker:4": `{"version":1}`,
	} {
		if p.Process(t.Context(), id, []byte(data)) != consumer.Ack {
			t.Fatalf("%s was not set aside", data)
		}
	}
	if n := count(t, url, `SELECT count(*) FROM dead_letters`); n != 4 {
		t.Fatalf("%d dead letters", n)
	}
}
