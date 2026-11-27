# 02: Clean errors

**Goal:** bad input never crashes the program. It gets a useful message.

## Why now

Every later layer reports failures through the same path. It is cheap to set the
shape now and expensive to retrofit it.

## Contract

- Results go to stdout. Diagnostics go to stderr.
- Every failure exits 1 and leaves stdout empty.
- A bad command line prints usage. A missing file is named. Bad JSON or wrong
  types say `invalid`.

## Design

Errors are values with types. Only `cli.Run` turns an error into an exit code.
That one rule means the same errors can later become HTTP statuses without
touching the code that produces them.
