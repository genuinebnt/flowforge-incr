package e2e

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func TestValidateCountsTasks(t *testing.T) {
	for _, n := range []int{0, 1, 2, 5, 40} {
		r := run(t, "validate", chain(n).file(t))
		if want := fmt.Sprintf("ok: %d tasks\n", n); r.code != 0 || r.stdout != want {
			t.Fatalf("n=%d: %+v", n, r)
		}
	}
}

func TestDependsOnIsOptional(t *testing.T) {
	r := run(t, "validate", writeFile(t, `{"name":"w","tasks":[{"id":"a","duration_ms":1}]}`))
	if r.code != 0 || r.stdout != "ok: 1 tasks\n" {
		t.Fatalf("%+v", r)
	}
}

func TestBadInput(t *testing.T) {
	assertFails(t, run(t), "usage")
	assertFails(t, run(t, "validate"), "usage")
	assertFails(t, run(t, "validate", "a", "b"), "usage")
	assertFails(t, run(t, "frobnicate"), "usage")
	assertFails(t, run(t, "workflow"), "usage")
	assertFails(t, run(t, "validate", "/definitely/not/here.json"), "/definitely/not/here.json")
	for _, body := range []string{
		"", "{ this is not json", `[]`,
		`{"name":"w","tasks":[{"duration_ms":1}]}`,
		`{"name":"w","tasks":[{"id":"a","duration_ms":-5}]}`,
		`{"name":"w","tasks":[{"id":7,"duration_ms":1}]}`,
		`{"name":"w","tasks":"nope"}`,
		`{"name":"w","tasks":[{"id":"a","duration_ms":1,"depends_on":"b"}]}`,
	} {
		assertFails(t, run(t, "validate", writeFile(t, body)), "invalid")
	}
}

func TestReferences(t *testing.T) {
	ghost := newSpec(newTask("a"), newTask("b", "ghost"))
	assertFails(t, run(t, "validate", ghost.file(t)), "unknown dependency", "ghost")
	assertFails(t, run(t, "order", ghost.file(t)), "unknown dependency", "ghost")

	dup := newSpec(newTask("a"), newTask("dup"), newTask("dup", "a"))
	assertFails(t, run(t, "validate", dup.file(t)), "duplicate", "dup")

	big := chain(300)
	big.Tasks[299].DependsOn = append(big.Tasks[299].DependsOn, "missing-one")
	assertFails(t, run(t, "validate", big.file(t)), "unknown dependency", "missing-one")
}

func TestCycles(t *testing.T) {
	cases := map[string]spec{
		"self": newSpec(newTask("a", "a")),
		"pair": newSpec(newTask("a", "b"), newTask("b", "a")),
		"beside valid tasks": newSpec(newTask("ok1"), newTask("ok2", "ok1"),
			newTask("x", "y"), newTask("y", "z"), newTask("z", "x", "ok2")),
	}
	for _, n := range []int{3, 10, 200} {
		ring := chain(n)
		ring.Tasks[0].DependsOn = []string{fmt.Sprintf("c%d", n-1)}
		cases[fmt.Sprintf("ring of %d", n)] = ring
	}
	for label, s := range cases {
		t.Run(label, func(t *testing.T) {
			assertFails(t, run(t, "validate", s.file(t)), "cycle")
			assertFails(t, run(t, "order", s.file(t)), "cycle")
		})
	}
}

func TestDiamondIsNotACycle(t *testing.T) {
	s := newSpec(newTask("top"), newTask("l", "top"), newTask("r", "top"), newTask("bottom", "l", "r"))
	if r := run(t, "validate", s.file(t)); r.code != 0 || r.stdout != "ok: 4 tasks\n" {
		t.Fatalf("%+v", r)
	}
}

func TestAnyReversedEdgeMakesACycle(t *testing.T) {
	r := rand.New(rand.NewPCG(20, 24))
	broken := 0
	for range 60 {
		s := randomDAG(r, 2+r.IntN(15), 40)
		assertValidOrder(t, s, orderOf(t, s))
		i := slices.IndexFunc(s.Tasks, func(t task) bool { return len(t.DependsOn) > 0 })
		if i < 0 {
			continue
		}
		dependent, dependency := s.Tasks[i].ID, s.Tasks[i].DependsOn[0]
		j := slices.IndexFunc(s.Tasks, func(t task) bool { return t.ID == dependency })
		s.Tasks[j].DependsOn = append(s.Tasks[j].DependsOn, dependent)
		assertFails(t, run(t, "validate", s.file(t)), "cycle")
		broken++
	}
	if broken < 20 {
		t.Fatalf("only %d graphs were broken", broken)
	}
}

func TestOrderOfAChainDeclaredBackwards(t *testing.T) {
	s := chain(6)
	slices.Reverse(s.Tasks)
	if got, want := orderOf(t, s), []string{"c0", "c1", "c2", "c3", "c4", "c5"}; !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestOrderBreaksTiesByID(t *testing.T) {
	s := newSpec(newTask("publish", "metadata", "transcode", "thumbnail"),
		newTask("thumbnail", "validate"), newTask("transcode", "validate"),
		newTask("metadata", "validate"), newTask("validate", "upload"), newTask("upload"))
	want := []string{"upload", "validate", "metadata", "thumbnail", "transcode", "publish"}
	if got := orderOf(t, s); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestOrderIgnoresDeclarationOrder(t *testing.T) {
	r := rand.New(rand.NewPCG(11, 7))
	s := randomDAG(r, 25, 25)
	baseline := orderOf(t, s)
	assertValidOrder(t, s, baseline)
	for range 10 {
		shuffle(r, s.Tasks)
		if got := orderOf(t, s); !slices.Equal(got, baseline) {
			t.Fatalf("order changed: %v, was %v", got, baseline)
		}
	}
}

func TestScale(t *testing.T) {
	timed := func(t *testing.T, limit time.Duration, f func()) {
		start := time.Now()
		f()
		if d := time.Since(start); d > limit {
			t.Fatalf("took %v, limit %v", d, limit)
		}
	}
	t.Run("deep chain", func(t *testing.T) {
		s := chain(20_000)
		slices.Reverse(s.Tasks)
		timed(t, 5*time.Second, func() { assertValidOrder(t, s, orderOf(t, s)) })
	})
	t.Run("wide", func(t *testing.T) {
		s := newSpec()
		for i := range 20_000 {
			s.Tasks = append(s.Tasks, newTask(fmt.Sprintf("w%d", i)))
		}
		timed(t, 5*time.Second, func() { assertValidOrder(t, s, orderOf(t, s)) })
	})
	t.Run("dense", func(t *testing.T) {
		s := randomDAG(rand.New(rand.NewPCG(3, 3)), 1500, 3)
		timed(t, 10*time.Second, func() { assertValidOrder(t, s, orderOf(t, s)) })
	})
	t.Run("big cycle", func(t *testing.T) {
		s := chain(20_000)
		s.Tasks[0].DependsOn = []string{"c19999"}
		path := s.file(t)
		timed(t, 5*time.Second, func() { assertFails(t, run(t, "validate", path), "cycle") })
	})
}
