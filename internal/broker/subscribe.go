package broker

import (
	"context"
	"fmt"
	"time"

	"cloud.google.com/go/pubsub/v2"
)

// The limits the Pub/Sub library accepts for redelivery after a crash.
const (
	MinRedelivery = 10 * time.Second
	MaxRedelivery = 10 * time.Minute
)

// Subscribe passes each message of a subscription to handle until ctx is
// cancelled. A true result acknowledges the message; false asks for it again.
//
// maxOutstanding bounds the messages being handled at once. This is the
// consumer's backpressure.
//
// redeliverAfter bounds how far the library extends a message's lease at a
// time. It matters when a consumer dies: its unacknowledged messages come back
// only when that lease runs out, and with ordering on, everything behind them
// waits too. Shorter means quicker recovery and more lease renewals. It must be
// between MinRedelivery and MaxRedelivery.
func Subscribe(ctx context.Context, project, subscription string, maxOutstanding int, redeliverAfter time.Duration,
	handle func(ctx context.Context, brokerID string, data []byte) (ack bool)) error {
	client, err := pubsub.NewClient(ctx, project)
	if err != nil {
		return fmt.Errorf("connect to Pub/Sub: %w", err)
	}
	defer client.Close()
	s := client.Subscriber(subscription)
	s.ReceiveSettings.MaxOutstandingMessages = maxOutstanding
	s.ReceiveSettings.MaxDurationPerAckExtension = redeliverAfter
	err = s.Receive(ctx, func(ctx context.Context, m *pubsub.Message) {
		if handle(ctx, m.ID, m.Data) {
			m.Ack()
		} else {
			m.Nack()
		}
	})
	if err != nil {
		return fmt.Errorf("receive from %s: %w", subscription, err)
	}
	return nil
}
