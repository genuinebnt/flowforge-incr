// Command flowforge-audit keeps an audit log of everything executions do. It is
// a separate service: it learns of events only through the broker.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"flowforge/internal/broker"
	"flowforge/internal/consumer"
	"flowforge/internal/store/postgres"
)

const name = "audit"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	err := run(ctx, log)
	stop()
	if err != nil {
		log.Error("audit consumer stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger) error {
	databaseURL, project := os.Getenv("FLOWFORGE_DATABASE_URL"), os.Getenv("FLOWFORGE_PUBSUB_PROJECT")
	if databaseURL == "" || project == "" {
		return errors.New("set FLOWFORGE_DATABASE_URL and FLOWFORGE_PUBSUB_PROJECT")
	}
	subscription := os.Getenv("FLOWFORGE_PUBSUB_SUBSCRIPTION")
	if subscription == "" {
		subscription = "flowforge-audit"
	}
	if os.Getenv("PUBSUB_EMULATOR_HOST") != "" {
		topic := os.Getenv("FLOWFORGE_PUBSUB_TOPIC")
		if topic == "" {
			topic = "flowforge-events"
		}
		if err := broker.EnsureTopology(ctx, project, topic, subscription); err != nil {
			return err
		}
	}
	redeliverAfter := 30 * time.Second
	if raw := os.Getenv("FLOWFORGE_PUBSUB_REDELIVER_AFTER"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d < broker.MinRedelivery || d > broker.MaxRedelivery {
			return fmt.Errorf("FLOWFORGE_PUBSUB_REDELIVER_AFTER must be from %v to %v", broker.MinRedelivery, broker.MaxRedelivery)
		}
		redeliverAfter = d
	}
	store, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer store.Close()

	processor := &consumer.Processor{Name: name, Inbox: store, Handle: consumer.Audit, Log: log}
	fmt.Println("consuming " + subscription)
	return broker.Subscribe(ctx, project, subscription, 16, redeliverAfter,
		func(ctx context.Context, brokerID string, data []byte) bool {
			return processor.Process(ctx, "broker:"+brokerID, data) == consumer.Ack
		})
}
