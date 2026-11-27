package e2e

import "testing"

// A type error is reported although the faulty line could never run.
func TestTypeErrorsAreFoundBeforeRunning(t *testing.T) {
	dead := "workflow(\"w\")\nif false {\n  task(\"a\", 400)\n}"
	assertFails(t, run(t, "validate", flowFile(t, dead)), "line 3, column 13", "expected a duration, found a number")

	missing := "workflow(\"w\")\nfn f(n: int) -> int {\n  if n > 0 { return 1 }\n}"
	assertFails(t, run(t, "validate", flowFile(t, missing)), "line 2", "without returning a number")
}
