package dsl

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// describe renders the tasks compactly, in declaration order.
func describe(t *testing.T, source string) []string {
	t.Helper()
	def, err := Evaluate(source)
	if err != nil {
		t.Fatalf("%v\n%s", err, source)
	}
	agree(t, source) // the reference interpreter must say the same
	var out []string
	for _, task := range def.Tasks {
		line := task.ID + " " + task.Duration().String()
		if len(task.DependsOn) > 0 {
			line += " <- " + strings.Join(task.DependsOn, ",")
		}
		out = append(out, line)
	}
	return out
}

func TestFunctionsLoopsAndConditions(t *testing.T) {
	got := describe(t, `
workflow("deploy")
let regions = ["eu", "us"]
let build = task("build", 4s)
fn deploy(region: string) -> task {
  let push = task("push-" + region, 2s, after: [build])
  if region == "eu" {
    return task("verify-" + region, 500ms, after: [push])
  }
  return push
}
let all: list[task] = []
for region in regions {
  all = append(all, deploy(region))
}
if len(all) > 1 && regions[0] == "eu" {
  task("announce", 100ms, after: all)
} else {
  task("never", 1ms)
}
`)
	want := []string{"build 4s", "push-eu 2s <- build", "verify-eu 500ms <- push-eu",
		"push-us 2s <- build", "announce 100ms <- verify-eu,push-us"}
	if !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestNamedArgumentsReachTheWorkflow(t *testing.T) {
	def, err := Evaluate(`workflow("w")
task("a", 2 * 750ms, retries: 2, backoff: 1s, timeout: 1m, weight: 4, fail: 1)`)
	if err != nil {
		t.Fatal(err)
	}
	a := def.Tasks[0]
	if a.DurationMS != 1500 || a.Attempts() != 3 || a.RetryBackoffMS != 1000 || a.TimeoutMS != 60_000 || a.Weight != 4 || a.FailAttempts != 1 {
		t.Fatalf("%+v", a)
	}
}

func TestRecursionAndShortCircuit(t *testing.T) {
	got := describe(t, `
workflow("w")
fn chain(n: int) -> list[task] {
  if n == 0 {
    return []
  }
  let previous = chain(n - 1)
  return [task("step" + str(n), n * 1ms, previous)]
}
chain(3)
# The right side must not run: it would divide by zero.
if false && 1 / 0 == 0 { task("x", 1ms) }
if true || 1 / 0 == 0 { task("y", 1ms) }
`)
	want := []string{"step1 1ms", "step2 2ms <- step1", "step3 3ms <- step2", "y 1ms"}
	if !slices.Equal(got, want) {
		t.Fatal(got)
	}
}

func TestAppendDoesNotChangeOtherLists(t *testing.T) {
	got := describe(t, `
workflow("w")
let base = append(append([], 1), 2)
let a = append(base, 3)
let b = append(base, 4)
task(str(a[2]) + str(b[2]) + str(len(base)), 1ms)
`)
	if got[0] != "342 1ms" {
		t.Fatal(got)
	}
}

// A function sees only what stands above it, in both implementations. This is
// the case where they once differed.
func TestFunctionScopeIsLexical(t *testing.T) {
	describe(t, `
workflow("w")
fn f() -> int {
  let later = 1
  return later
}
let later = 2
task("a" + str(f() + later), 1ms)
`)
}

// Every one of these would hang or exhaust memory without a limit. Each must
// fail, quickly, and at the same point in both implementations.
func TestHostileProgramsAreStopped(t *testing.T) {
	for label, source := range map[string]string{
		"endless recursion":     "fn f() { return f() }\nf()",
		"nested loops":          "for a in range(100000) { for b in range(100000) { } }",
		"doubling a string":     "let s = \"x\"\nfor i in range(100) { s = s + s }",
		"a list that grows":     "let l = []\nfor i in range(100000) { l = append(l, i) }",
		"a huge range":          "range(9223372036854775807)",
		"a range that wraps":    "range(-9223372036854775807, 9223372036854775807)",
		"exponential compare":   "let a = [1]\nlet b = [1]\nfor i in range(60) {\n a = [a, a]\n b = [b, b]\n}\nlet same = a == b",
		"exponential recursion": "fn f(n) {\n if n == 0 { return 0 }\n return f(n-1) + f(n-1)\n}\nf(100)",
		"too many tasks":        "for i in range(20000) { task(str(i), 1ms) }",
	} {
		t.Run(label, func(t *testing.T) {
			for name, evaluate := range map[string]func(string) (any, error){"vm": bytecode, "tree-walk": treewalk} {
				start := time.Now()
				_, err := evaluate("workflow(\"w\")\n" + source)
				if err == nil || time.Since(start) > 10*time.Second {
					t.Fatalf("%s: err %v after %v", name, err, time.Since(start))
				}
			}
			agree(t, "workflow(\"w\")\n"+source)
		})
	}
}
