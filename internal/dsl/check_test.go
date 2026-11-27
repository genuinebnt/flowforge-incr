package dsl

import (
	"errors"
	"math/rand/v2"
	"strings"
	"testing"
)

func check(source string) error {
	program, err := Parse(source)
	if err != nil {
		return err
	}
	return Check(program)
}

// The point of static types: these are rejected although the faulty code would
// never run.
func TestRejectedBeforeRunning(t *testing.T) {
	for source, want := range map[string]string{
		`if false { let x = 1 + "a" }`:                  "cannot apply + to a number and a string",
		"for x in range(0) { task(x, 1ms) }":            "expected a string, found a number",
		"fn never() -> int { return \"no\" }":           "expected a number, found a string",
		"fn never(a: task) { let n = a + 1 }":           "cannot apply +",
		`task("a", 400)`:                                "expected a duration, found a number",
		`let x = []`:                                    "cannot tell what this empty list holds",
		`let x = [1, "a"]`:                              "expected a number, found a string",
		`let x: list[int] = ["a"]`:                      "expected a number, found a string",
		`let x: list[list[task]] = [[1]]`:               "expected a task, found a number",
		`let x: int = 1s`:                               "expected a number, found a duration",
		`let x: number = 1`:                             "there is no type called number",
		`let x: list = []`:                              "say what the list holds",
		`let x: int[task] = 1`:                          "there is no type called int",
		"let x = 1\nx = \"now a string\"":               "expected a number, found a string",
		"fn f(a) { }":                                   "give a a type",
		"fn f(a: int) { }\nf(\"1\")":                    "expected a number, found a string",
		"fn f() { return 1 }":                           "declares no result",
		"fn f() -> int { return }":                      "f must return a number",
		"fn f() -> int { }":                             "without returning a number",
		"fn f(a: bool) -> int { if a { return 1 } }":    "without returning a number",
		"fn f() -> int { for x in [1] { return x } }":   "without returning a number",
		"fn f() { }\nlet x = f()":                       "produces no value",
		"fn f() { }\nlet x = [f()]":                     "produces no value",
		"fn f() { }\nlet same = f() == f()":             "produces no value",
		`let x = str([1])`:                              "str takes",
		`let x = len(5)`:                                "len takes",
		`let x = append([1], "a")`:                      "expected a number, found a string",
		`let x = range("5")`:                            "expected a number, found a string",
		`task("a", 1ms, after: [1s])`:                   "a dependency must be a task or its id",
		`task("a", 1ms, retries: "3")`:                  "expected a number, found a string",
		"let deps = [1]\ntask(\"a\", 1ms, after: deps)": "a dependency must be a task or its id",
		`let x = -2s`:                                   "cannot apply - to a duration",
		`let x = 1s * 1s`:                               "cannot apply * to a duration and a duration",
		`let x = 1 == true`:                             "cannot compare a number with a boolean",
		`let x = [1] < [2]`:                             "cannot apply <",
		`if 1 == 1 && "yes" { }`:                        "a condition must be a boolean",
		`let x = [1]["0"]`:                              "cannot index",
	} {
		err := check(source)
		if _, ok := errors.AsType[*Error](err); !ok || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", source, err, want)
		}
	}
}

func TestAccepted(t *testing.T) {
	for _, source := range []string{
		video,
		"let deps: list[task] = []\ntask(\"a\", 1ms, after: deps)",
		"task(\"a\", 1ms)\ntask(\"b\", 1ms, after: [task(\"c\", 1ms), \"a\"])",
		"let ids = [\"a\"]\ntask(\"b\", 1ms, ids)",
		"fn empty() -> list[int] { return [] }\nlet n = len(empty())",
		"fn takes(x: list[list[string]]) { }\ntakes([[], [\"a\"]])",
		"let x = append([], 1s)\nlet y: duration = x[0]",
		"fn sign(n: int) -> int {\n if n < 0 { return -1 } else if n == 0 { return 0 } else { return 1 }\n}",
		"fn down(n: int) -> int { if n == 0 { return 0 }\n return down(n - 1) }",
		"if true { let a = 1 }\nif true { let a = \"separate scopes\" }",
	} {
		if err := check(source); err != nil {
			t.Errorf("%q: %v", source, err)
		}
	}
}

// fault reports whether running the program, without the checker, hits a type
// failure.
func fault(err error) bool {
	e, ok := errors.AsType[*Error](err)
	return ok && e.fault
}

// assertSound is the soundness property for one program: IF the checker accepts
// it, THEN neither implementation may hit a type fault. Other run-time errors
// are allowed.
func assertSound(t *testing.T, source string) (accepted bool) {
	t.Helper()
	if check(source) != nil {
		return false
	}
	if err := compiles(source); err != nil {
		t.Fatalf("accepted by the checker but not by the compiler:\n%s\n%v", source, err)
	}
	for name, evaluate := range map[string]func(string) (any, error){"vm": bytecode, "tree-walk": treewalk} {
		if _, err := evaluate(source); fault(err) {
			t.Fatalf("UNSOUND: accepted, then %s failed with a type error:\n%s\n%v", name, source, err)
		}
	}
	return true
}

// Random programs with deliberate type mistakes. Whatever the checker lets
// through must run without a type fault.
func TestSoundness(t *testing.T) {
	g := &generator{r: rand.New(rand.NewPCG(52, 52)), wrongOneIn: 25}
	accepted, rejected, rejectedThatWouldFault := 0, 0, 0
	for range 30_000 {
		source := g.program()
		if assertSound(t, source) {
			accepted++
			continue
		}
		rejected++
		if _, err := bytecode(source); fault(err) {
			rejectedThatWouldFault++
		}
	}
	t.Logf("accepted %d, rejected %d (of which %d really do fail when run)", accepted, rejected, rejectedThatWouldFault)
	// The test means nothing unless many programs fall on each side, and many of
	// the rejected ones really were dangerous.
	if accepted < 3000 || rejected < 3000 || rejectedThatWouldFault < 1000 {
		t.Fatalf("too lopsided: %d accepted, %d rejected, %d dangerous", accepted, rejected, rejectedThatWouldFault)
	}
}

// The other side: a checker that rejected everything would be perfectly sound.
// Programs generated without mistakes must all be accepted.
func TestWellTypedProgramsAreAccepted(t *testing.T) {
	g := &generator{r: rand.New(rand.NewPCG(7, 7))}
	succeeded := 0
	for range 20_000 {
		source := g.program()
		if err := check(source); err != nil {
			t.Fatalf("rejected a well typed program:\n%s\n%v", source, err)
		}
		assertSound(t, source)
		if _, err := bytecode(source); err == nil {
			succeeded++
		}
	}
	if succeeded < 4000 {
		t.Fatalf("only %d ran to the end", succeeded)
	}
}

// Fuzzing looks for a hole the generator would not think of.
//
//	go test ./internal/dsl/ -run '^$' -fuzz FuzzSoundness -fuzztime 2m
func FuzzSoundness(f *testing.F) {
	f.Add(video)
	f.Add("fn f(a: list[int]) -> int { return a[0] }\nlet x = f([])")
	f.Add("let x: list[list[task]] = [[]]\nfor y in x { task(\"a\", 1s, y) }")
	f.Add("workflow(\"w\")\nlet l = append([], [])")
	g := &generator{r: rand.New(rand.NewPCG(1, 1)), wrongOneIn: 30}
	for range 40 {
		f.Add(g.program())
	}
	f.Fuzz(func(t *testing.T, source string) { assertSound(t, source) })
}
