package telemetry

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// A renamed metric silently empties a graph and disarms an alert. This fails
// instead.
func TestAlertsAndDashboardsUseRealMetrics(t *testing.T) {
	m := New()
	m.Request("GET /x", 200, time.Millisecond) // vectors appear once used
	m.taskDuration.WithLabelValues("succeeded")
	m.WatchBacklogs(Backlogs{"jobs": func(context.Context) (Backlog, error) { return Backlog{}, nil }})
	exposed := scrape(t, m)

	name := regexp.MustCompile(`flowforge_[a-z_]+`)
	for _, file := range []string{
		"../../deploy/observability/alerts.yml",
		"../../deploy/observability/grafana/dashboards/flowforge.json",
	} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		used := name.FindAllString(string(data), -1)
		if len(used) == 0 {
			t.Fatalf("%s mentions no metrics", file)
		}
		for _, metric := range used {
			if !strings.Contains(exposed, "\n"+metric+"{") && !strings.Contains(exposed, "\n"+metric+" ") {
				t.Errorf("%s uses %s, which is not exported", file, metric)
			}
		}
	}
}

// An alert at three in the morning must lead somewhere.
func TestEveryAlertHasARunbook(t *testing.T) {
	alerts, err := os.ReadFile("../../deploy/observability/alerts.yml")
	if err != nil {
		t.Fatal(err)
	}
	book, err := os.ReadFile("../../docs/runbooks.md")
	if err != nil {
		t.Fatal(err)
	}
	names := regexp.MustCompile(`- alert: (\w+)`).FindAllStringSubmatch(string(alerts), -1)
	if len(names) == 0 {
		t.Fatal("no alerts found")
	}
	for _, m := range names {
		name := m[1]
		if !strings.Contains(string(book), "\n## "+name+"\n") {
			t.Errorf("no runbook section for %s", name)
		}
		if !strings.Contains(string(alerts), "docs/runbooks.md#"+strings.ToLower(name)+`"`) {
			t.Errorf("%s does not link to its section", name)
		}
	}
}
