package outbox

import (
	"context"
	"encoding/json/v2"
	"io"
	"sync"

	"flowforge/internal/event"
)

// WriterPublisher writes each event as one line of JSON. It is for local use
// and tests; step 33 publishes to a real broker.
type WriterPublisher struct {
	mu sync.Mutex
	W  io.Writer
}

// Publish implements Publisher.
func (p *WriterPublisher) Publish(_ context.Context, e event.Event) error {
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	_, err = p.W.Write(append(line, '\n'))
	return err
}
