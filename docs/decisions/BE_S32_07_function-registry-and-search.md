# BE_S32_07_function-registry-and-search One registry of functions, and `search` over it

Date: 2026-12-14
Modified: 2026-12-16

- **Decision:** `backend/internal/registry` holds `Entry`, `Search`, `Build`, and `Mutating`; `search` is a contract command (`backend/contract/search.json`) and a core command; over MCP the tool `search` searches every tool the server serves. [V 2026-12-14: `go test ./...`, `go vet`, the literals and complexity checks, `test_contract.py`; registry 13 + 5 hidden cases, core 6, mcp 4]
- **Match rule:** `(?i)` + the pattern over the name, the summary, and the top-level property names of the input; name matches first, then the rest, each by name; an empty pattern is refused (`registry.ErrNoPattern`), because the whole list would bloat an agent's context (owner request, 2026-12-15); a limit outside 1 to 50 is refused. [A]
- **No `needs` field:** the issue listed one; a function the server cannot serve is absent from the tools it builds the registry from, so presence says it. [A]
- **The standalone-schema code moved** from `mcp` into the registry (`Rewrite`, `Standalone`, `DefinitionPool`), so the contract is turned into schemas in one place. [V]
- **One `retarget`:** the registry's `Rewrite` calls `adapter.Retarget` (BE_S24_09, merged first), so the prefix table exists once. [V 2026-12-15]
- **Without `ruleset/schemas`** (a core opened with `New`) `search` returns entries without `input_schema`, since the shared definitions cannot be resolved. `Open` has them. [V]
- **Cache:** the core's built entries are kept in a package-level `sync.Map` keyed by the ruleset, built once per ruleset. It lives as long as the process; fine for one ruleset per process, a leak if many are opened. A read error of `schema.json` is cached too. [A]
- **Not done here:** `tools/list` still lists every tool (`BE_S32_10`), and `execute` does not exist yet (`BE_S32_08`, `BE_S32_09`).
- **Empty pattern (changed 2026-12-15):** the first version listed every function for an empty pattern; the owner asked for an error instead. The tests that expected the list now expect the error, and the ones that used an empty pattern as "match all" use `.`. The contract marks `pattern` required with `minLength` 1. [V]
