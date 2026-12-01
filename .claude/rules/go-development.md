---
paths:
  - "**/*.go"
---

# Go development rules

When editing Go source:

- Follow the Go version declared in `go.mod`; do not invent or upgrade it without justification.
- Run `gofmt` on changed files.
- Preserve the modular-monolith architecture and keep package boundaries explicit.
- Prefer the standard library; justify new runtime dependencies.
- Propagate `context.Context`, cancellation, and deadlines through blocking operations.
- Return contextual errors and handle them explicitly; do not panic for normal error paths.
- Avoid unnecessary global mutable state and oversized public APIs.
- Invoke subprocesses with explicit argument arrays, never by concatenating untrusted shell input.
- Constrain filesystem operations to the intended repository/worktree and reject unsafe paths.
- Add deterministic unit and integration tests for behavior and security-sensitive boundaries.
- Run `go test ./...` and `go vet ./...` when available, and state clearly when a check could not be run.
- Implement only the requested milestone slice; do not add future infrastructure prematurely.
