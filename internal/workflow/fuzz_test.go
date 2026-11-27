package workflow

import "testing"

// FuzzParse feeds Parse arbitrary bytes. It must never panic, and anything it
// accepts must come with a valid order.
//
//	go test ./internal/workflow/ -run '^$' -fuzz FuzzParse -fuzztime 30s
func FuzzParse(f *testing.F) {
	f.Add([]byte(`{"name":"w","tasks":[{"id":"a","duration_ms":1,"depends_on":["a"]}]}`))
	f.Add([]byte(`{"name":"w","tasks":[{"id":"a","duration_ms":1},{"id":"b","duration_ms":2,"depends_on":["a","a"]}]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		w, err := Parse(data)
		if err != nil {
			return
		}
		done := map[string]bool{}
		for _, task := range w.Order() {
			for _, d := range task.DependsOn {
				if !done[d] {
					t.Fatalf("%q ordered before its dependency %q", task.ID, d)
				}
			}
			done[task.ID] = true
		}
		if len(done) != len(w.Definition().Tasks) {
			t.Fatalf("order has %d tasks, definition %d", len(done), len(w.Definition().Tasks))
		}
	})
}
