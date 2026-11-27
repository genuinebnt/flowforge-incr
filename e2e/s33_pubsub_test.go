package e2e

import (
	"slices"
	"strings"
	"testing"
	"time"

	"cloud.google.com/go/pubsub/v2/pstest"

	"flowforge/internal/pgtest"
)

// published returns the event ids the fake broker has received.
func published(fake *pstest.Server) (ids []string) {
	for _, m := range fake.Messages() {
		ids = append(ids, m.Attributes["event_id"])
	}
	return ids
}

func awaitPublished(t *testing.T, fake *pstest.Server, ok func([]string) bool) []string {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if ids := published(fake); ok(ids) {
			return ids
		}
		if time.Now().After(deadline) {
			t.Fatalf("published only %v", published(fake))
		}
	}
}

func TestEventsReachPubSub(t *testing.T) {
	fake := pstest.NewServer()
	defer fake.Close()
	s := startServer(t, pgtest.Schema(t), "PUBSUB_EMULATOR_HOST="+fake.Addr,
		"FLOWFORGE_PUBLISHER=pubsub", "FLOWFORGE_PUBSUB_PROJECT=test")
	s.createWorkflow(newSpec(newTask("a"), newTask("b", "a")))
	e := s.startExecution("w")
	ids := awaitPublished(t, fake, func(ids []string) bool {
		return slices.ContainsFunc(ids, func(id string) bool { return id == e.ID+"/7" })
	})
	var want []string
	for _, n := range strings.Split("1 2 3 4 5 6 7", " ") {
		want = append(want, e.ID+"/"+n)
	}
	if !slices.Equal(ids, want) {
		t.Fatalf("got %v", ids)
	}
}
