package api

import (
	"net/http"
	"strconv"

	"flowforge/internal/apitypes"
	"flowforge/internal/event"
)

// eventCursor reads the sequence number after which to continue.
func eventCursor(raw string) (int64, error) {
	if raw == "" {
		return 0, nil
	}
	after, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || after < 0 {
		return 0, badRequest("the event cursor must be a sequence number")
	}
	return after, nil
}

// listEvents returns events after ?after=<seq>. The cursor is the sequence
// number itself, which is meaningful and stable, so it need not be opaque.
func (s *Server) listEvents(w http.ResponseWriter, r *http.Request) {
	// One resource, two representations, chosen by the Accept header.
	if wantsStream(r) {
		s.streamEvents(w, r)
		return
	}
	after, err := eventCursor(r.URL.Query().Get("after"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	events, err := s.Store.Events(r.Context(), r.PathValue("id"), after, maxPageSize)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	list := apitypes.EventList{Items: append([]event.Event{}, events...), NextAfter: after}
	if len(events) > 0 {
		list.NextAfter = events[len(events)-1].Seq
	}
	s.reply(w, r, http.StatusOK, list)
}
