# BE_S32_03_contract-tools-for-the-page The registry and its two tools, for the page as well as the MCP server

Date: 2026-12-19
Modified: 2026-12-23

- **Decision:** `internal/registry.Listed(shared)` is the one builder of the two tool definitions (`name`, `description`, `inputSchema`, `annotations`). The stdio server's `tools/list` is that value, and the HTTP API serves it at `GET /v1/tools`. A test compares the two byte for byte (`cmd/riftweave-server/tools_test.go`) and the MCP test compares `tools/list` with `Listed`. [V 2026-12-19, `go test ./...` incl. the literals and complexity gates]
- **How the page gets the list** (the issue left it open after FE_S32_02) [A]: an HTTP endpoint, `GET /v1/tools`. The WebAssembly build has no such call yet; FE_S32_05 decides whether it reads a generated file or a `riftweave.tools()` call.
- **Annotations** (FE_S32_02): `search` is `readOnlyHint`, `execute` is `consequentialHint`, because a plan may call a function that changes a saved game. `untrustedContentHint` is not set. [A]
- **No `outputSchema`:** FE_S32_02 asked for one, but each listed entry must stay under 1 KB (BE_S32_10) and the execute entry with its description and annotations is already about 960 bytes. [V]
- **The listed input schemas drop their own top-level `description`** (for `execute`, the sentence about `plan.schema.json`): it repeated the tool's description and pushed the entry over 1 KB. The contract files are not changed. [V]
- **Same `search` answers:** over stdio a contract function's `summary` carried " The rules are in <docs>." and no `docs` field, so the two answers differed. `Tool` now keeps `Summary` and `Docs` from the contract and `search` builds its entries from them; the adapter's own functions have no `Docs`. [V]
- **Not done:** the page's registration (FE_S32_05), the WebAssembly route, and `outputSchema`.
