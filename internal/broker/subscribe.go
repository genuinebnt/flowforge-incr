package broker

import (
	"context"
	"fmt"

	"cloud.google.com/go/pubsub/v2"
)

// Subscribe passes each message of a subscription to handle until ctx is
// cancelled. A true result acknowledges the message; false asks for it again.
//
// maxOutstanding bounds the messages being handled at once. This is the
// consumer's backpressure.
func Subscribe(ctx context.Context, project, subscription string, maxOutstanding int,
	handle func(ctx context.Context, brokerID string, data []byte) (ack bool)) error {
	client, err := pubsub.NewClient(ctx, project)
	if err != nil {
		return fmt.Errorf("connect to Pub/Sub: %w", err)
	}
	defer client.Close()
	s := client.Subscriber(subscription)
	s.ReceiveSettings.MaxOutstandingMessages = maxOutstanding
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
