package dsl

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"flowforge/internal/workflow"
)

const video = `
# the example from the specification
workflow("video-processing")

let base = 100
let upload = task("upload", base * 4)
let check = task("validate", base * 2, [upload])
let parts = [
  task("metadata", base * 3, [check]),
  task("transcode", base * 12, [check]),
  task("thumb" + "nail", base * 5, ["validate"]),
]
task("publish", base * 2, parts)
`

func TestCompileExample(t *testing.T) {
	w, err := Compile(video)
	if err != nil {
		t.Fatal(err)
	}
	var order []string
	for _, task := range w.Order() {
		order = append(order, task.ID)
	}
	want := []string{"upload", "validate", "metadata", "thumbnail", "transcode", "publish"}
	if w.Name() != "video-processing" || !slices.Equal(order, want) {
		t.Fatal(w.Name(), order)
	}
	last := w.Order()[5]
	if last.DurationMS != 200 || !slices.Equal(last.DependsOn, []string{"metadata", "transcode", "thumbnail"}) {
		t.Fatalf("%+v", last)
	}
}

// evaluate returns the value of an expression, through a task's duration.
func evaluate(t *testing.T, expr string) uint64 {
	t.Helper()
	def, err := Evaluate("workflow(\"w\")\ntask(\"a\", " + expr + ")")
	if err != nil {
		t.Fatalf("%s: %v", expr, err)
	}
	return def.Tasks[0].DurationMS
}

func TestPrecedenceAndAssociativity(t *testing.T) {
	for expr, want := range map[string]uint64{
		"2 + 3 * 4": 14, "(2 + 3) * 4": 20, "20 - 5 - 3": 12, "100 / 5 / 2": 10,
		"2 * 3 + 4 * 5": 26, "10 - -2": 12, "-2 * -3": 6, "-(2 - 5)": 3,
	} {
		if got := evaluate(t, expr); got != want {
			t.Errorf("%s = %d, want %d", expr, got, want)
		}
	}
}

func TestErrorsNameTheLineAndColumn(t *testing.T) {
	for source, want := range map[string]string{
		`workflow("w")` + "\n" + `task("a", ghost)`: "line 2, column 11: ghost is not defined",
		`workflow("w"`:                                "expected )",
		`task("a", 1)`:                                "never names its workflow",
		`workflow("a") workflow("b")`:                 "expected the end of the line",
		"workflow(\"a\")\nworkflow(\"b\")":            "already named",
		`let x = "a" + 1`:                             "cannot apply + to a string and a number",
		`let x = 1 / 0`:                               "division by zero",
		`let x = 9223372036854775807 + 1`:             "out of range",
		`let x = -(-9223372036854775807 - 1)`:         "out of range",
		`let x = 99999999999999999999`:                "too large",
		"let x = 1\nlet x = 2":                        "already defined",
		`task("a", -1)`:                               "cannot be negative",
		`task("a", 1, "b")`:                           "must be a list",
		`task("a", 1, [1])`:                           "a dependency must be",
		"task(\"a\", 1)\ntask(\"a\", 1)":              "duplicate task id",
		`if 1 { }`:                                    "a condition must be a boolean",
		`for x in 5 { }`:                              "for needs a list",
		`let x = [1][1]`:                              "outside a list",
		`let x = 1s + 1`:                              "cannot apply + to a duration and a number",
		`let x = 1 == "1"`:                            "cannot compare",
		`let x = true && 1`:                           "must be a boolean",
		`task("a", 1s, wieght: 2)`:                    "no argument called wieght",
		`task("a", 1s, timeout: 5)`:                   "must be a positive duration",
		`task("a", 1s, retries: -1)`:                  "from 0 to 99",
		`task("a", 1s, after: [], after: [])`:         "given twice",
		`task("a", 1s, after: [], 5)`:                 "positional arguments must come before",
		`len(x: 1)`:                                   "takes no named arguments",
		`return 1`:                                    "only allowed inside a function",
		"fn f() { }\nf(1)":                            "takes 0 arguments, not 1",
		"let a = 1\nfn f() { a = 2 }\nf()":            "cannot change the outer variable a",
		"if true { fn f() { } }":                      "only be declared at the top level",
		"fn f() { return later }\nlet later = 1\nf()": "later is not defined",
		"if true { let inner = 1 }\ninner":            "inner is not defined",
		"let a = 1\nif true { let a = 2 }":            "already defined",
		`let x = 9999999999999h`:                      "too large",
		strings.Repeat("if true {\n", 10000):          "nested too deeply",
		`nope()`:                                      "no function called nope",
		`let x = "abc`:                                "never closed",
		`let x = 5parsecs`:                            `unknown unit "parsecs"`,
		`let x = @`:                                   "unexpected character",
		`let = 3`:                                     "expected a name",
		strings.Repeat("(", 100000):                   "nested too deeply",
		"let x = 1" + strings.Repeat("+1", 100000):    "too many operators",
	} {
		_, err := Evaluate(source)
		if _, ok := errors.AsType[*Error](err); !ok || !strings.Contains(err.Error(), want) {
			t.Errorf("%.40q: %v, want %q", source, err, want)
		}
	}
}

// The language does not bypass validation.
func TestGraphErrorsAreTheUsualOnes(t *testing.T) {
	_, err := Compile(`workflow("w")` + "\n" + `task("a", 1, ["b"])` + "\n" + `task("b", 1, ["a"])`)
	if _, ok := errors.AsType[*workflow.CycleError](err); !ok {
		t.Fatal(err)
	}
}

// Run: go test ./internal/dsl/ -run '^$' -fuzz FuzzCompile -fuzztime 60s
func FuzzCompile(f *testing.F) {
	f.Add(video)
	f.Add(`workflow("w") let a = [1,[2]]`)
	f.Add("let x = -((1))*2\n\"\\n")
	f.Fuzz(func(t *testing.T, source string) {
		// It must not panic or hang, whatever the input.
		_, _ = Compile(source)
	})
}
