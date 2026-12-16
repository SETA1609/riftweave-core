# BE_S08_43 plan and problem (deleted in the docs commit)

## Problem [V 2026-12-16, review R-001..R-003, read not run]

- R-001: a session step with `"input": null` decodes to a nil map and the fill step writes into it (`core/session.go` `applyStep`, `applySessionStep`). Nothing recovers, so one `session_step` call ends the MCP server.
- R-002: `arena_start` with `control` and a `null` combatant writes into a nil map (`mcp/arena.go` `withDefaultControl`).
- R-003: `dev attribute` on an actor stored without `attributes` writes into a nil map (`core/dev.go` `devAttributeOperation`).
- No `recover()` outside tests, so any other panic in a handler also ends the server.

## Decision to make [A]

A null (or missing) step input runs as `{}`. A non-object input (`3`, `"x"`, `[]`) is refused as `ErrInput`. One helper decodes the input for both functions.

## Plan

1. Red tests (commit 2). No new names: the tests call the existing entry points.
   - `backend/core/null_input_test.go`: null input for `derived` (actor command) succeeds as `{}`; null input for a stateful command does not panic; a non-object input is `ErrInput`; `dev attribute` on an actor with no `attributes` sets it.
   - `backend/mcp/recover_test.go`: `arena_start` with a null combatant is an error not a panic; a runner that panics comes back as an error result and the next call is answered; the same through `execute` (plan steps run in goroutines, so the recover is in the plan caller too).
2. Implementation (one Haiku worker): `decodeStepInput`, nil-map guards, `recover` in `Server.Handle` and in the plan caller (`mcp/execute.go`).
3. Docs: decision, fragment, `docs/backend/mcp.md` and `sessions.md` lines, issue to `review`, delete this file.
