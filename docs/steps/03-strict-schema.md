# 03: A strict schema

**Goal:** the file format is a contract. Anything outside it is rejected.

## Why now

Lenient parsing turns typos into wrong behaviour. A misspelled `depends_on`
would silently drop a dependency. Tightening the format later would also break
files that people already rely on.

## Contract

- `name`, `tasks`, and each task's `id` and `duration_ms` are required.
- Unknown, repeated or wrongly cased fields are errors.
- Names and ids are 1 to 200 bytes, on one line, with no surrounding
  whitespace, and not `.` or `..`.

## Read

- `internal/workflow/workflow.go`: why decoding goes through separate wire types.
- `internal/workflow/parse_test.go`: the table of rejected inputs. It is a good
  checklist for your port.
