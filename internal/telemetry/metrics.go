// Package telemetry is how the running system describes itself: metrics here,
// and traces in step 44.
//
// The rest of the code does not import a metrics library. Measurement is added
// by wrapping interfaces that already exist, so the engine does not know it is
// being watched.
//
// # Labels
//
// Every distinct combination of label values is a separate time series, kept in
// memory. So a label may only take a small, fixed set of values. A task id, an
// execution id or a raw URL path as a label will eventually exhaust the metrics
// system. Use logs and traces for those.
package telemetry

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"flowforge/internal/engine"
)

// Metrics holds this process's instruments. Each instance has its own
// registry, so tests do not share global state.
type Metrics struct {
	registry *prometheus.Registry

	requests        *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec
	tasks           *prometheus.CounterVec
	taskDuration    *prometheus.HistogramVec
	tasksRunning    prometheus.Gauge
	executions      *prometheus.CounterVec
}

// New creates the instruments.
func New() *Metrics {
	m := &Metrics{
		registry: prometheus.NewRegistry(),
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "flowforge_http_requests_total", Help: "API requests by route and status.",
		}, []string{"route", "status"}),
		// A histogram, not an average: an average hides the slow tail, and
		// histograms from many servers can be added together.
		requestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "flowforge_http_request_duration_seconds", Help: "API request latency.",
			Buckets: prometheus.DefBuckets,
		}, []string{"route"}),
		tasks: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "flowforge_task_attempts_total", Help: "Finished task attempts by outcome.",
		}, []string{"outcome"}),
		taskDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name: "flowforge_task_duration_seconds", Help: "How long task attempts took.",
			Buckets: prometheus.ExponentialBuckets(0.01, 4, 8),
		}, []string{"outcome"}),
		tasksRunning: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "flowforge_tasks_running", Help: "Task attempts in progress in this process.",
		}),
		executions: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "flowforge_executions_finished_total", Help: "Executions this process brought to an end, by status.",
		}, []string{"status"}),
	}
	m.registry.MustRegister(m.requests, m.requestDuration, m.tasks, m.taskDuration, m.tasksRunning, m.executions,
		collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	// Create the series up front. A counter that appears only after the first
	// failure cannot be seen to go from zero to one, so alerts would miss it.
	for _, outcome := range []string{"succeeded", "failed", "cancelled"} {
		m.tasks.WithLabelValues(outcome)
		m.executions.WithLabelValues(outcome)
	}
	return m
}

// Handler serves the metrics. It belongs on a private port: they reveal how the
// system is built and how busy it is.
func (m *Metrics) Handler() http.Handler {
	// A failing collector must not hide all the other metrics.
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{ErrorHandling: promhttp.ContinueOnError})
}

// Request records one API request. route is the route's pattern.
func (m *Metrics) Request(route string, status int, took time.Duration) {
	m.requests.WithLabelValues(route, strconv.Itoa(status)).Inc()
	m.requestDuration.WithLabelValues(route).Observe(took.Seconds())
}

// Runner counts and times every attempt that goes through next.
func (m *Metrics) Runner(next engine.Runner) engine.Runner {
	return engine.RunnerFunc(func(ctx context.Context, job engine.Job) error {
		m.tasksRunning.Inc()
		defer m.tasksRunning.Dec()
		start := time.Now()
		err := next.Run(ctx, job)
		outcome := "succeeded"
		switch {
		case err != nil && errors.Is(context.Cause(ctx), context.Canceled):
			outcome = "cancelled" // stopped by us, not a failure of the task
		case err != nil:
			outcome = "failed"
		}
		m.tasks.WithLabelValues(outcome).Inc()
		m.taskDuration.WithLabelValues(outcome).Observe(time.Since(start).Seconds())
		return err
	})
}

// Execute counts executions that reach a final status.
func (m *Metrics) Execute(next func(context.Context, string) (engine.Status, error)) func(context.Context, string) (engine.Status, error) {
	return func(ctx context.Context, id string) (engine.Status, error) {
		status, err := next(ctx, id)
		if err == nil && status.Terminal() {
			m.executions.WithLabelValues(string(status)).Inc()
		}
		return status, err
	}
}

// Backlog is how much work is waiting and for how long.
type Backlog struct {
	Count  int
	Oldest time.Duration
}

// Backlogs reads the waiting work from shared storage.
type Backlogs map[string]func(context.Context) (Backlog, error)

// WatchBacklogs exports, for each queue, its length and the age of its oldest
// item. The age is the better alarm: a long queue that moves is fine, while one
// stuck item is not.
//
// They are read when the metrics are scraped, so they are never stale. Every
// server reports the same shared figure: take the maximum across servers, never
// the sum.
func (m *Metrics) WatchBacklogs(backlogs Backlogs) {
	m.registry.MustRegister(&backlogCollector{
		backlogs: backlogs,
		count:    prometheus.NewDesc("flowforge_backlog_items", "Items waiting, by queue.", []string{"queue"}, nil),
		age:      prometheus.NewDesc("flowforge_backlog_oldest_seconds", "Age of the oldest waiting item.", []string{"queue"}, nil),
	})
}

type backlogCollector struct {
	backlogs   Backlogs
	count, age *prometheus.Desc
}

func (c *backlogCollector) Describe(ch chan<- *prometheus.Desc) { ch <- c.count; ch <- c.age }

func (c *backlogCollector) Collect(ch chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for queue, read := range c.backlogs {
		b, err := read(ctx)
		if err != nil {
			// Report nothing rather than zero, which would look healthy.
			ch <- prometheus.NewInvalidMetric(c.count, err)
			continue
		}
		ch <- prometheus.MustNewConstMetric(c.count, prometheus.GaugeValue, float64(b.Count), queue)
		ch <- prometheus.MustNewConstMetric(c.age, prometheus.GaugeValue, b.Oldest.Seconds(), queue)
	}
}
