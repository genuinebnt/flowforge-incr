package dsl

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

// treewalk runs a program with the reference interpreter.
func treewalk(source string) (any, error) {
	program, err := Parse(source)
	if err != nil {
		return nil, err
	}
	return interpret(program)
}

func bytecode(source string) (any, error) { return Evaluate(source) }

// generator writes random programs. They use only names that exist, so that
// the failures left are run-time ones: wrong types, division by zero, overflow,
// duplicate tasks.
type generator struct {
	r     *rand.Rand
	names []string
}

func (g *generator) expr(depth int) string {
	choices := 8
	if depth > 3 {
		choices = 3 // leaves only
	}
	switch g.r.IntN(choices) {
	case 0:
		return fmt.Sprint(g.r.IntN(5))
	case 1:
		return fmt.Sprintf("%q", string(rune('a'+g.r.IntN(26))))
	case 2:
		if len(g.names) == 0 {
			return "7"
		}
		return g.names[g.r.IntN(len(g.names))]
	case 3, 4:
		op := []string{"+", "-", "*", "/", "+", "+"}[g.r.IntN(6)]
		left, right := g.expr(depth+1), g.expr(depth+1)
		if g.r.IntN(2) == 0 {
			return fmt.Sprintf("(%s %s %s)", left, op, right)
		}
		return fmt.Sprintf("%s %s %s", left, op, right) // precedence matters here
	case 5:
		return "-" + g.expr(depth+1)
	case 6:
		var items []string
		for range g.r.IntN(3) {
			items = append(items, g.expr(depth+1))
		}
		return "[" + strings.Join(items, ", ") + "]"
	default:
		args := []string{fmt.Sprintf("\"t%d\"", g.r.IntN(30)), g.expr(depth + 1)}
		if g.r.IntN(2) == 0 {
			args = append(args, "["+g.expr(depth+1)+"]")
		}
		return "task(" + strings.Join(args, ", ") + ")"
	}
}

func (g *generator) program() string {
	g.names = nil
	lines := []string{`workflow("w")`}
	for i := range g.r.IntN(8) {
		if g.r.IntN(3) == 0 {
			lines = append(lines, g.expr(0))
			continue
		}
		name := fmt.Sprintf("v%d", i)
		lines = append(lines, "let "+name+" = "+g.expr(0))
		g.names = append(g.names, name)
	}
	return strings.Join(lines, "\n")
}

// agree fails unless both implementations give the same result or the same
// error.
func agree(t *testing.T, source string) (succeeded bool) {
	t.Helper()
	want, wantErr := treewalk(source)
	got, gotErr := bytecode(source)
	switch {
	case (wantErr == nil) != (gotErr == nil):
		t.Fatalf("disagree on:\n%s\ntree-walk: %v\nvm: %v", source, wantErr, gotErr)
	case wantErr != nil && wantErr.Error() != gotErr.Error():
		t.Fatalf("different errors for:\n%s\ntree-walk: %v\nvm: %v", source, wantErr, gotErr)
	case wantErr == nil && !reflect.DeepEqual(want, got):
		t.Fatalf("different results for:\n%s\ntree-walk: %+v\nvm: %+v", source, want, got)
	}
	return wantErr == nil
}

func TestDifferential(t *testing.T) {
	g := &generator{r: rand.New(rand.NewPCG(50, 50))}
	succeeded, failed := 0, 0
	for range 20_000 {
		if agree(t, g.program()) {
			succeeded++
		} else {
			failed++
		}
	}
	// A generator whose programs nearly all fail would test very little.
	if succeeded < 2000 || failed < 2000 {
		t.Fatalf("lopsided: %d succeeded, %d failed", succeeded, failed)
	}
}

// One difference is intended: the compiler finds a bad name before running, so
// it can report it ahead of an earlier run-time error.
func TestNamesAreCheckedBeforeRunning(t *testing.T) {
	source := "workflow(\"w\")\nlet a = 1 / 0\nghost"
	_, walkErr := treewalk(source)
	_, vmErr := bytecode(source)
	if !strings.Contains(walkErr.Error(), "division by zero") || !strings.Contains(vmErr.Error(), "ghost is not defined") {
		t.Fatalf("%v / %v", walkErr, vmErr)
	}
}

func TestDisassemble(t *testing.T) {
	chunk, err := CompileBytecode("let x = 2 + 3 * 4\ntask(\"a\", x)")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for line := range strings.Lines(chunk.Disassemble()) {
		got = append(got, strings.Join(strings.Fields(line)[3:], " "))
	}
	want := "const 2|const 3|const 4|binary *|binary +|store 0 (x)|const \"a\"|load 0 (x)|call task/2|pop"
	if strings.Join(got, "|") != want {
		t.Fatalf("%s", strings.Join(got, "|"))
	}
}

func benchmarkProgram() string {
	var b strings.Builder
	b.WriteString("workflow(\"w\")\nlet total = 0\n")
	for i := range 500 {
		fmt.Fprintf(&b, "let v%d = (total + %d) * 3 - %d / 2\n", i, i, i)
	}
	return b.String()
}

// Parsing happens once; only execution is measured.
func BenchmarkExecute(b *testing.B) {
	program, err := Parse(benchmarkProgram())
	if err != nil {
		b.Fatal(err)
	}
	chunk, err := compile(program)
	if err != nil {
		b.Fatal(err)
	}
	b.Run("treewalk", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = interpret(program)
		}
	})
	b.Run("vm", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = run(chunk)
		}
	})
}

func FuzzDifferential(f *testing.F) {
	f.Add(video)
	f.Add("workflow(\"w\")\nlet a = [1, task(\"x\", 2)]")
	f.Fuzz(func(t *testing.T, source string) {
		// Programs with unknown or repeated names legitimately differ in which
		// error comes first, so compare only what compiles.
		if _, err := CompileBytecode(source); err == nil {
			agree(t, source)
		}
	})
}
