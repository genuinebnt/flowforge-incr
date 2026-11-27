package outbox

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"flowforge/internal/event"
)

// memory is a Source that can also "crash" after publishing, before marking.
type memory struct {
	mu        sync.Mutex
	pending   []Message
	loseMarks int
}

func (m *memory) WithPending(_ context.Context, limit int, publish func([]Message) (int, error)) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	batch := slices.Clone(m.pending[:min(limit, len(m.pending))])
	sent, err := publish(batch)
	if m.loseMarks > 0 && sent > 0 {
		m.loseMarks--
		return 0, errors.New("crashed before marking")
	}
	m.pending = m.pending[sent:]
	return sent, err
}

type flaky struct {
	r    *rand.Rand
	seen []int64
}

func (f *flaky) Publish(_ context.Context, e event.Event) error {
	if f.r.IntN(5) == 0 {
		return errors.New("broker unavailable")
	}
	f.seen = append(f.seen, e.Seq)
	return nil
}

// With a failing broker and lost marks: nothing is lost, and the first delivery
// of each message happens in order. Duplicates are expected.
func TestRelayDeliversAtLeastOnceInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		source := &memory{loseMarks: 5}
		for seq := range int64(200) {
			source.pending = append(source.pending, Message{ID: seq, Event: event.Event{Seq: seq}})
		}
		publisher := &flaky{r: rand.New(rand.NewPCG(32, 32))}
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() {
			(&Relay{Source: source, Publisher: publisher, BatchSize: 7, Log: slog.New(slog.DiscardHandler)}).Run(ctx)
			close(done)
		}()
		time.Sleep(time.Hour)
		cancel()
		<-done

		var firsts []int64
		known := map[int64]bool{}
		for _, seq := range publisher.seen {
			if !known[seq] {
				known[seq] = true
				firsts = append(firsts, seq)
			}
		}
		if len(firsts) != 200 || !slices.IsSorted(firsts) {
			t.Fatalf("%d distinct, sorted %v", len(firsts), slices.IsSorted(firsts))
		}
		if len(publisher.seen) == 200 {
			t.Fatal("the test should have produced duplicates")
		}
	})
}
