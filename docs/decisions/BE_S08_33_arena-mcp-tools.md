# BE_S08_33_arena-mcp-tools Fight in the arena from MCP: held arena tools and the AP audit

Date: 2026-12-12
Modified: 2026-12-13

- **Decision:** six held tools wrap the `arena` command over the held session (`backend/mcp/arena.go`); each builds a session step and keeps the session, so save and replay need nothing new. `arena_audit` reads the ledger. [V 2026-12-12, `go test ./mcp` (11 arena tests), `go vet`, `go test ./...`, the literals check]
- **Differences from the issue:**
  - `arena_start` takes `combatants`, not an actor and monsters: the command takes fighters, and building them from an actor or a monster key is a later step (BE_S08_32's decision). [A]
  - `arena_state` has HP and HP max, not SP, mana, or conditions: the arena fighter carries none yet. [A]
  - `arena_audit` finds an `unspent` turn only in a ledger it was handed (a loaded session); the command refuses that end of turn, so a live fight's refusal is the tool's error. [A]
- **Made with the test-first flow:** Sonnet wrote the tests and four hidden ones; two Haiku workers implemented one after the other and both passed the gate, and the shorter one was kept. One hidden test (a fight of one fighter is refused) was dropped: the `arena` schema says two at least, but neither the Go command nor the Python reference checks it. That is a gap in BE_S08_32. [U]
- **Open:** the one-fighter check in `arena` (both implementations and a vector); `arena_menu` and `arena_act` after the fight ends answer with an error. [U]
