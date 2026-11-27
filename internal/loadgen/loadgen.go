// Package loadgen sends work at a fixed rate and measures how the system copes.
//
// # Open loop, and coordinated omission
//
// A simple load tester sends a request, waits for the answer, then sends the
// next. When the system stalls, the tester stalls too: it sends less just when
// things are worst, and records one slow request where real users would have
// made hundreds. The results look far better than the truth. This is called
// coordinated omission.
//
// Here requests start on a schedule, whether or not earlier ones have finished,
// and each latency is measured from when the request was DUE. Time lost because
// the generator itself fell behind counts against the system.
package loadgen

import (
	"context"
	"math"
	"slices"
	"sync"
	"time"
)

// Config describes a run.
type Config struct {
	// Rate is how many operations to start each second.
	Rate     float64
	Duration time.Duration
	// MaxInFlight protects the generator. An operation due while this many are
	// running is counted as dropped, never silently skipped.
	MaxInFlight int
}

// Report is the outcome of a run.
type Report struct {
	Sent, Succeeded, Failed, Dropped int
	// Latencies of the successful operations, sorted.
	Latencies []time.Duration
	Elapsed   time.Duration
}

// Percentile returns the latency at or below which p percent of successes
// fall, using the nearest-rank method. It is 0 if there were none.
func (r Report) Percentile(p float64) time.Duration {
	if len(r.Latencies) == 0 {
		return 0
	}
	rank := int(math.Ceil(p / 100 * float64(len(r.Latencies))))
	return r.Latencies[min(max(rank, 1), len(r.Latencies))-1]
}

// Run performs op at the configured rate.
func Run(ctx context.Context, config Config, op func(context.Context) error) Report {
	var report Report
	var mu sync.Mutex
	var wg sync.WaitGroup
	slots := make(chan struct{}, max(1, config.MaxInFlight))
	interval := time.Duration(float64(time.Second) / config.Rate)
	total := int(config.Duration / interval)
	start := time.Now()

	for i := range total {
		due := start.Add(time.Duration(i) * interval)
		select {
		case <-time.After(time.Until(due)): // returns at once if we are late
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break
		}
		select {
		case slots <- struct{}{}:
		default:
			report.Dropped++
			continue
		}
		report.Sent++
		wg.Go(func() {
			defer func() { <-slots }()
			err := op(ctx)
			took := time.Since(due)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				report.Failed++
				return
			}
			report.Succeeded++
			report.Latencies = append(report.Latencies, took)
		})
	}
	wg.Wait()
	slices.Sort(report.Latencies)
	report.Elapsed = time.Since(start)
	return report
}
