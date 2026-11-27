package broker

import (
	"context"
	"encoding/json/v2"
	"sync"
	"testing"
	"time"

	"cloud.google.com/go/pubsub/v2"
	"cloud.google.com/go/pubsub/v2/pstest"

	"flowforge/internal/event"
)

// pstest is an in-memory Pub/Sub that speaks the real protocol.
func TestPublishInOrderWithAttributes(t *testing.T) {
	fake := pstest.NewServer()
	defer fake.Close()
	t.Setenv("PUBSUB_EMULATOR_HOST", fake.Addr)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	for range 2 { // creating twice is harmless
		if err := EnsureTopology(ctx, "p", "events", "sub"); err != nil {
			t.Fatal(err)
		}
	}
	publisher, err := NewPublisher(ctx, "p", "events")
	if err != nil {
		t.Fatal(err)
	}
	defer publisher.Close()
	for seq := range int64(5) {
		if err := publisher.Publish(ctx, event.Event{ExecutionID: "ex-1", Seq: seq + 1, Type: event.TaskStarted, Version: 1}); err != nil {
			t.Fatal(err)
		}
	}

	client, err := pubsub.NewClient(ctx, "p")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	var mu sync.Mutex
	var got []int64
	receiving, stop := context.WithCancel(ctx)
	err = client.Subscriber("sub").Receive(receiving, func(_ context.Context, m *pubsub.Message) {
		var e event.Event
		if err := json.Unmarshal(m.Data, &e); err != nil || m.Attributes[AttrEventID] != EventID(e) || m.OrderingKey != "ex-1" {
			t.Errorf("%v %v %q", err, m.Attributes, m.OrderingKey)
		}
		m.Ack()
		mu.Lock()
		defer mu.Unlock()
		if got = append(got, e.Seq); len(got) == 5 {
			stop()
		}
	})
	if err != nil || len(got) != 5 {
		t.Fatalf("%v %v", got, err)
	}
	for i, seq := range got {
		if seq != int64(i+1) {
			t.Fatalf("out of order: %v", got)
		}
	}
}

func TestPublishFailsWithoutATopic(t *testing.T) {
	fake := pstest.NewServer()
	defer fake.Close()
	t.Setenv("PUBSUB_EMULATOR_HOST", fake.Addr)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	publisher, err := NewPublisher(ctx, "p", "missing")
	if err != nil {
		t.Fatal(err)
	}
	defer publisher.Close()
	if err := publisher.Publish(ctx, event.Event{ExecutionID: "x", Seq: 1}); err == nil {
		t.Fatal("published to a topic that does not exist")
	}
}
