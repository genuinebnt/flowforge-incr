package loadgen

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestKeepsTheRateWhenTheSystemIsSlow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Each operation takes 2s, but 10 a second must still start.
		r := Run(t.Context(), Config{Rate: 10, Duration: 3 * time.Second, MaxInFlight: 100},
			func(context.Context) error { time.Sleep(2 * time.Second); return nil })
		if r.Sent != 30 || r.Succeeded != 30 || r.Percentile(99) != 2*time.Second {
			t.Fatalf("%+v p99 %v", r, r.Percentile(99))
		}
		if r.Elapsed != 4900*time.Millisecond {
			t.Fatalf("elapsed %v", r.Elapsed)
		}
	})
}

func TestDropsAndFailuresAreCounted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var n atomic.Int64
		r := Run(t.Context(), Config{Rate: 10, Duration: time.Second, MaxInFlight: 2},
			func(context.Context) error {
				time.Sleep(10 * time.Second)
				if n.Add(1) == 1 {
					return errors.New("x")
				}
				return nil
			})
		if r.Sent != 2 || r.Dropped != 8 || r.Failed != 1 || r.Succeeded != 1 {
			t.Fatalf("%+v", r)
		}
	})
}

func TestPercentile(t *testing.T) {
	r := Report{Latencies: []time.Duration{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}}
	for p, want := range map[float64]time.Duration{0: 1, 50: 5, 90: 9, 99: 10, 100: 10} {
		if got := r.Percentile(p); got != want {
			t.Errorf("p%v = %v, want %v", p, got, want)
		}
	}
	if (Report{}).Percentile(50) != 0 {
		t.Error("empty")
	}
}
