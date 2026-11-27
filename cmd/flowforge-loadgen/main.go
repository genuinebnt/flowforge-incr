// Command flowforge-loadgen starts executions at a fixed rate and reports how
// long they take from start to finish.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"flowforge/internal/client"
	"flowforge/internal/event"
	"flowforge/internal/loadgen"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	rate := flag.Float64("rate", 5, "executions started per second")
	duration := flag.Duration("duration", 10*time.Second, "how long to keep starting them")
	inFlight := flag.Int("max-in-flight", 200, "limit on executions being waited for")
	workflowID := flag.String("workflow", "", "id of a stored workflow")
	address := flag.String("url", "http://127.0.0.1:8080", "API address")
	flag.Parse()
	if *workflowID == "" || *rate <= 0 || *duration <= 0 {
		return errors.New("need -workflow, a positive -rate and -duration")
	}
	c, err := client.New(*address)
	if err != nil {
		return err
	}
	c.Token = os.Getenv("FLOWFORGE_TOKEN")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	report := loadgen.Run(ctx, loadgen.Config{Rate: *rate, Duration: *duration, MaxInFlight: *inFlight},
		func(ctx context.Context) error {
			e, err := c.StartExecution(ctx, *workflowID, "")
			if err != nil {
				return err
			}
			var last event.Type
			if err := c.Watch(ctx, e.ID, 0, func(ev event.Event) error { last = ev.Type; return nil }); err != nil {
				return err
			}
			if last != event.ExecutionSucceeded {
				return fmt.Errorf("ended with %s", last)
			}
			return nil
		})

	fmt.Printf("sent %d, succeeded %d, failed %d, dropped %d in %v (%.1f completed/s)\n",
		report.Sent, report.Succeeded, report.Failed, report.Dropped, report.Elapsed.Round(time.Millisecond),
		float64(report.Succeeded)/report.Elapsed.Seconds())
	fmt.Printf("latency p50 %v  p90 %v  p99 %v  max %v\n", report.Percentile(50).Round(time.Millisecond),
		report.Percentile(90).Round(time.Millisecond), report.Percentile(99).Round(time.Millisecond),
		report.Percentile(100).Round(time.Millisecond))
	if report.Failed > 0 || report.Dropped > 0 {
		return errors.New("not every execution succeeded")
	}
	return nil
}
