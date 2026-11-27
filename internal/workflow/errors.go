package workflow

// Errors are types, not just strings, so that callers can tell them apart
// without reading message text. A later HTTP API will turn each type into a
// status code, while the command line turns them all into exit code 1.
//
// Port note: this family of types maps naturally onto a single Rust enum.

// InvalidError reports input that does not match the workflow schema.
type InvalidError struct{ Reason string }

func (e *InvalidError) Error() string { return "invalid workflow: " + e.Reason }
