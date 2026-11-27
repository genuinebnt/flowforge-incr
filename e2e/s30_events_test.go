package e2e

import (
	"strconv"
	"testing"

	"flowforge/internal/pgtest"
)

type loggedEvent struct {
	Seq    int64  `json:"seq"`
	Type   string `json:"type"`
	TaskID string `json:"task_id"`
}

func TestEventLog(t *testing.T) {
	s := startServer(t, pgtest.Schema(t))
	s.createWorkflow(newSpec(newTask("a"), newTask("b", "a")))
	e := s.startExecution("w")
	s.awaitStatus(e.ID, "succeeded")

	var list struct {
		Items     []loggedEvent `json:"items"`
		NextAfter int64         `json:"next_after"`
	}
	s.expect(s.send("GET", "/v1/executions/"+e.ID+"/events", ""), 200, &list)
	if len(list.Items) != 7 || list.Items[0].Type != "execution.created" ||
		list.Items[6].Type != "execution.succeeded" || list.NextAfter != 7 {
		t.Fatalf("%+v", list)
	}
	s.expect(s.send("GET", "/v1/executions/"+e.ID+"/events?after="+strconv.Itoa(5), ""), 200, &list)
	if len(list.Items) != 2 || list.Items[0].Seq != 6 {
		t.Fatalf("%+v", list)
	}
	s.expectError(s.send("GET", "/v1/executions/ex-nope/events", ""), 404, "not_found")
	s.expectError(s.send("GET", "/v1/executions/"+e.ID+"/events?after=x", ""), 400, "invalid_request")
}
