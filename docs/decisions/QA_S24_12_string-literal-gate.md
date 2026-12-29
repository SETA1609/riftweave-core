# QA_S24_12_string-literal-gate A gate on string literals used as meanings in Go

Date: 2026-11-30
Modified: 2026-12-07

- **Decision:** `backend/tools/literals` reads every non-test Go file with `go/ast`, the same way the complexity gate does (QA_S24_02). A non-empty string literal counts as a use when it is:
  - compared with `==` or `!=`,
  - a `case` label,
  - the value given to `slices.Contains` or `slices.Index`.

  `TestTheBackendPassesTheLiteralGate` runs under `go test ./...`, so the backend job in CI runs it with no workflow change [V 2026-11-30].
- **The allow list:** one line per function, its file, name, and count of uses on 2026-11-30: 83 functions, 269 uses [V 2026-11-30, `go run ./tools/literals -list`].
  - A function not listed may have none; a listed one may not gain any.
  - A count that falls must be lowered, and a function at zero must leave the list, so the list only shrinks.
  - Counting per function, not per line, keeps the list stable when code moves within a function. [A]
- **Not counted, on purpose:**
  - The empty string, which tests for absence.
  - Messages, map keys, and JSON tags, which AGENTS.md keeps as text.
  - `strings.HasPrefix`, which reads a ref's prefix: a rule of its own if wanted [U].
  - Test files, `tools/`, and the frozen `cmd/riftweave/play`, which S23 deletes.
- **Checked by hand:** a function added with `kind == "probe"` fails with `internal/wuxing/wuxing.go:74 probeLiteral: the string literal "probe" (compare) is a meaning: use a named constant` [V 2026-11-30].
- **Not here:** the conversions, BE_S24_13 to BE_S24_16, which empty the list.
