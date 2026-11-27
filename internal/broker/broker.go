// Package broker connects FlowForge to Google Cloud Pub/Sub.
//
// It is the only package that imports the Pub/Sub library. Everything else
// deals in events and the outbox.Publisher interface, so another broker could
// replace this one.
//
// The library talks to an emulator when PUBSUB_EMULATOR_HOST is set.
package broker

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"strconv"

	"cloud.google.com/go/pubsub/v2"
	"cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"flowforge/internal/event"
)

// The message attributes. They can be read, and filtered on, without decoding
// the body.
const (
	AttrEventID = "event_id"
	AttrType    = "type"
	AttrVersion = "version"
)

// EventID names an event for ever. It does not change when the same event is
// published again, unlike the broker's own message id.
func EventID(e event.Event) string { return e.ExecutionID + "/" + strconv.FormatInt(e.Seq, 10) }

// Publisher implements outbox.Publisher.
type Publisher struct {
	client *pubsub.Client
	topic  *pubsub.Publisher
}

// NewPublisher connects to a project and topic. The topic must exist: in
// production, infrastructure code creates it (step 47).
func NewPublisher(ctx context.Context, project, topic string) (*Publisher, error) {
	client, err := pubsub.NewClient(ctx, project)
	if err != nil {
		return nil, fmt.Errorf("connect to Pub/Sub: %w", err)
	}
	p := client.Publisher(topic)
	// Messages sharing an ordering key arrive in the order published, provided
	// the subscription asks for ordering too. The key is the execution.
	p.EnableMessageOrdering = true
	return &Publisher{client, p}, nil
}

// Publish implements outbox.Publisher. It waits until the broker has accepted
// the message, because the relay marks it published on return.
//
// Waiting for one message at a time is simple and keeps order obvious. It also
// limits throughput to one round trip per message.
func (p *Publisher) Publish(ctx context.Context, e event.Event) error {
	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	result := p.topic.Publish(ctx, &pubsub.Message{
		Data:        data,
		OrderingKey: e.ExecutionID,
		Attributes: map[string]string{
			AttrEventID: EventID(e), AttrType: string(e.Type), AttrVersion: strconv.Itoa(e.Version),
		},
	})
	if _, err := result.Get(ctx); err != nil {
		// After a failure the library pauses the key, so that later messages
		// cannot overtake the failed one. The relay will send it again, so
		// unpause.
		p.topic.ResumePublish(e.ExecutionID)
		return fmt.Errorf("publish %s: %w", EventID(e), err)
	}
	return nil
}

// Close flushes and disconnects.
func (p *Publisher) Close() error {
	p.topic.Stop()
	return p.client.Close()
}

// EnsureTopology creates a topic and its subscriptions if they are missing. It
// is for local development and tests only.
func EnsureTopology(ctx context.Context, project, topic string, subscriptions ...string) error {
	client, err := pubsub.NewClient(ctx, project)
	if err != nil {
		return err
	}
	defer client.Close()
	topicName := "projects/" + project + "/topics/" + topic
	if _, err := client.TopicAdminClient.CreateTopic(ctx, &pubsubpb.Topic{Name: topicName}); err != nil &&
		status.Code(err) != codes.AlreadyExists {
		return fmt.Errorf("create topic: %w", err)
	}
	for _, name := range subscriptions {
		_, err := client.SubscriptionAdminClient.CreateSubscription(ctx, &pubsubpb.Subscription{
			Name: "projects/" + project + "/subscriptions/" + name, Topic: topicName,
			EnableMessageOrdering: true, AckDeadlineSeconds: 30,
		})
		if err != nil && status.Code(err) != codes.AlreadyExists {
			return fmt.Errorf("create subscription %s: %w", name, err)
		}
	}
	return nil
}
