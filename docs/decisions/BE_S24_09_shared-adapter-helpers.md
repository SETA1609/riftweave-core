# BE_S24_09_shared-adapter-helpers One copy of the helpers the binaries share

Date: 2026-12-14
Modified: 2026-12-16

- **Decision:** `internal/adapter` holds `RulesetDirectory` (the agent CLI and the server had identical bodies) and `Retarget(reference, local, output)` with the one prefix table (`common.json`, the ruleset schema, local `#/definitions/`); the OpenAPI writer passes `#/components/schemas/`, the MCP server `#/$defs/`. A test (`core/shared_helpers_test.go`) counts the definitions of the three helpers by name, case-folded. [V 2026-12-14: `go vet`, `go test ./...`, the literals check]
- **`moduleRows`** is defined once today (the terminal app that had the other copy is gone), so it stays. [V]
- **No match:** each caller keeps its own behavior: OpenAPI returns the "points outside the contract" error, MCP leaves the reference as it is. [V]
- **Output identity** rests on the existing OpenAPI and MCP tests; no generated document was diffed byte for byte. [U]
- **Overlaps `BE_S32_07` (#654),** which moves the MCP server's `retarget` into `internal/registry`. Whichever merges second keeps one copy: the registry's rewrite calls `adapter.Retarget`. [A]
