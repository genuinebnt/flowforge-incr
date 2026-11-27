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

// generator writes random programs that use every feature. It tracks scopes, so
// names always exist where they are used; the failures left are run-time ones.
// Most expressions are drawn from the type that fits, with a few that do not.
type generator struct {
	r      *rand.Rand
	next   int
	scopes [][]variable
	funcs  []signature
	inFn   bool
	fnBase int // index of the current function's first scope
}

type variable struct{ name, kind string }

type signature struct {
	name   string
	params []string
	result string
}

var kinds = []string{"int", "bool", "string", "duration", "list"}

func (g *generator) fresh(prefix string) string { g.next++; return fmt.Sprintf("%s%d", prefix, g.next) }

func (g *generator) visible(kind string, assignable bool) []string {
	var names []string
	for i, scope := range g.scopes {
		if assignable && g.inFn && i < g.fnBase {
			continue
		}
		for _, v := range scope {
			if v.kind == kind {
				names = append(names, v.name)
			}
		}
	}
	return names
}

func (g *generator) declare(name, kind string) {
	g.scopes[len(g.scopes)-1] = append(g.scopes[len(g.scopes)-1], variable{name, kind})
}

func (g *generator) pick(options ...string) string { return options[g.r.IntN(len(options))] }

func (g *generator) expr(kind string, depth int) string {
	if g.r.IntN(60) == 0 {
		kind = g.pick(kinds...) // now and then, the wrong type
	}
	if names := g.visible(kind, false); len(names) > 0 && g.r.IntN(3) == 0 {
		return g.pick(names...)
	}
	deep := depth > 2
	if !deep && g.r.IntN(10) == 0 {
		for _, f := range g.funcs {
			if f.result == kind && g.r.IntN(2) == 0 {
				var args []string
				for _, p := range f.params {
					args = append(args, g.expr(p, depth+1))
				}
				return f.name + "(" + strings.Join(args, ", ") + ")"
			}
		}
	}
	two := func(k string) (string, string) { return g.expr(k, depth+1), g.expr(k, depth+1) }
	switch kind {
	case "int":
		if deep {
			return fmt.Sprint(g.r.IntN(6))
		}
		a, b := two("int")
		return g.pick(fmt.Sprint(g.r.IntN(6)), "1", a+" "+g.pick("+", "-", "*", "+", "-", "/", "%")+" "+b,
			"("+a+" + "+b+")", "-"+a, "len("+g.expr("list", depth+1)+")", g.expr("list", depth+1)+"[0]")
	case "bool":
		if deep {
			return g.pick("true", "false")
		}
		a, b := two("int")
		c, d := two("bool")
		k := g.pick(kinds...)
		e, f := two(k)
		return g.pick("true", "false", a+" "+g.pick("<", "<=", ">", ">=")+" "+b, c+" "+g.pick("&&", "||")+" "+d,
			"!("+c+")", e+" "+g.pick("==", "!=")+" "+f)
	case "string":
		if deep {
			return fmt.Sprintf("%q", g.pick("a", "b", "c"))
		}
		a, b := two("string")
		return g.pick(fmt.Sprintf("%q", g.pick("x", "y")), a+" + "+b, "str("+g.expr("int", depth+1)+")")
	case "duration":
		if deep {
			return g.pick("1ms", "2s", "1m")
		}
		a, b := two("duration")
		return g.pick("5ms", a+" + "+b, a+" - "+b, a+" * "+g.expr("int", depth+1), g.expr("int", depth+1)+" * "+a)
	default: // a list of numbers
		if deep {
			return "[1, 2]"
		}
		a, b := two("int")
		return g.pick("["+a+"]", "["+a+", "+b+"]", "range("+fmt.Sprint(1+g.r.IntN(4))+")",
			"append("+g.expr("list", depth+1)+", "+a+")", "[1, 2, 3]")
	}
}

func (g *generator) task() string {
	g.next++
	args := []string{fmt.Sprintf("\"t%d-\" + str(%s)", g.next, g.expr("int", 2)), g.expr("duration", 2)}
	if g.r.IntN(3) == 0 {
		args = append(args, g.pick("retries: 2", "weight: 3", "timeout: 4s", "backoff: 1s", "fail: 1", "after: []",
			"weight: 3", "retries: 1", "weight: 0", "nonsense: 1"))
	}
	return "task(" + strings.Join(args, ", ") + ")"
}

func (g *generator) block(depth, size int) string {
	g.scopes = append(g.scopes, nil)
	defer func() { g.scopes = g.scopes[:len(g.scopes)-1] }()
	var lines []string
	for range size {
		lines = append(lines, g.stmt(depth+1))
	}
	return "{\n" + strings.Join(lines, "\n") + "\n}"
}

func (g *generator) stmt(depth int) string {
	choice := g.r.IntN(8)
	if depth > 1 && choice >= 4 {
		choice = g.r.IntN(4)
	}
	switch choice {
	case 0, 1:
		kind := g.pick(kinds...)
		value := g.expr(kind, 0)
		name := g.fresh("v")
		g.declare(name, kind)
		return "let " + name + " = " + value
	case 2:
		kind := g.pick(kinds...)
		if names := g.visible(kind, true); len(names) > 0 {
			return g.pick(names...) + " = " + g.expr(kind, 0)
		}
		return g.task()
	case 4:
		s := "if " + g.expr("bool", 1) + " " + g.block(depth, 1+g.r.IntN(2))
		if g.r.IntN(2) == 0 {
			s += g.pick(" else ", "\nelse ") + g.block(depth, 1)
		}
		return s
	case 5:
		list := g.expr("list", 1)
		name := g.fresh("v")
		g.scopes = append(g.scopes, []variable{{name, "int"}})
		body := g.block(depth, 1+g.r.IntN(2))
		g.scopes = g.scopes[:len(g.scopes)-1]
		return "for " + name + " in " + list + " " + body
	case 6:
		if g.inFn && g.r.IntN(2) == 0 {
			return "return " + g.expr(g.pick(kinds...), 1)
		}
		return g.expr(g.pick(kinds...), 0)
	}
	return g.task()
}

func (g *generator) function() string {
	f := signature{name: g.fresh("f"), result: g.pick(kinds...)}
	var params []variable
	var names []string
	for range g.r.IntN(3) {
		p := variable{g.fresh("p"), g.pick(kinds...)}
		params, names = append(params, p), append(names, p.name)
		f.params = append(f.params, p.kind)
	}
	g.inFn, g.fnBase = true, len(g.scopes)
	g.scopes = append(g.scopes, params, nil)
	var body []string
	for range g.r.IntN(3) {
		body = append(body, g.stmt(1))
	}
	body = append(body, "return "+g.expr(f.result, 1))
	g.scopes = g.scopes[:g.fnBase]
	g.inFn = false
	g.funcs = append(g.funcs, f) // callable only from here on
	return "fn " + f.name + "(" + strings.Join(names, ", ") + ") {\n" + strings.Join(body, "\n") + "\n}"
}

func (g *generator) program() string {
	g.scopes, g.funcs, g.next = [][]variable{nil}, nil, 0
	lines := []string{`workflow("w")`}
	for range g.r.IntN(8) {
		if g.r.IntN(5) == 0 {
			lines = append(lines, g.function())
		} else {
			lines = append(lines, g.stmt(0))
		}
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
		source := g.program()
		// The generator promises programs that compile. If one does not, the
		// generator is wrong, and the comparison would prove little.
		if _, err := CompileBytecode(source); err != nil {
			t.Fatalf("generated a program that does not compile: %v\n%s", err, source)
		}
		if agree(t, source) {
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
		if fields := strings.Fields(line); fields[0] != "==" { // a function's header
			got = append(got, strings.Join(fields[3:], " "))
		}
	}
	want := "const 2|const 3|const 4|binary *|binary +|store 0 (x)|const \"a\"|load 0 (x)|builtin task/2|pop"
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
