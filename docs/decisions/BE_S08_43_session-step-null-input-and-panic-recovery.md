# BE_S08_43_session-step-null-input-and-panic-recovery A session step with a null input no longer panics, and a panic cannot kill the MCP server (backend)

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** a missing or `null` step input runs as `{}`; any other non-object input is refused as `ErrInput` with "session step <command> input must be a JSON object". One helper, `decodeStepInput`, serves `applyStep` and `applySessionStep`. A `recover` sits in `Server.callSafely` (every MCP `tools/call` and every plan step through the server's caller) and in the core's plan caller `callCommand`, because plan steps run in goroutines where `Handle`'s recover cannot reach. A panic becomes the error `<name> failed: <words>`. [A]
- **Why:** R-001 to R-003 of `docs/reviews/backend.md`: one `session_step` with a null input ended the server and made a saved log unopenable. The recover also covers panics nobody has found yet.
- **Also fixed:** `arena_start` refuses a null combatant (R-002) and `dev attribute` creates `attributes` when nil (R-003). [V 2026-12-16, `go test ./... -race`, literal and complexity gates]
- **Test change:** my red test called `search` with `query`; the tool takes `pattern`. The implementer found it and left the test alone; I fixed the test, not the contract.
- **Open:** dev steps (`applyDev`) still decode their own input, and a null dev input is a not-defined error rather than `{}`; no panic. The `core.Run` boundary (agent CLI, HTTP, WASM) has no recover of its own; net/http recovers per request [A], the WASM entry does not [U]. [U]
