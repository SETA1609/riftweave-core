# BE_S08_15 The action menu command and its MCP tool

Date: 2026-12-11
Modified: 2026-12-13

- **Decision:** `action_menu` is a contract command (`backend/contract/action_menu.json`) with its Go core in `backend/internal/actionmenu`, a port of `run_action_menu` (GD_S08_14). It is registered in `backend/core/core.go`, so the agent CLI (`riftweave action_menu`), HTTP, WebAssembly, and the generated MCP tool run it. Every `action_menu` vector passes in Go through every transport. [V 2026-12-11, `go test ./...`]
- **Decision:** an MCP test walks a turn: the menu at 5 AP, an `attack_sequence` attack that spends the loadout's attack AP (3, the menu's own number), and the menu at 2 AP, where the full attack is out for `ap` and `end_turn.held` is 2. [V 2026-12-11]
- **Decision:** the loadout's `main` and `off` are plain strings in this contract, not the shared `mainHand` and `offHand` enums: GD_S08_14's vector "a loadout no row covers" sends the hand `nothing` and expects the rule error, not a bad input. A hand no row covers is that rule error. [A]
- **Decision:** a held perk is a ref (rank 1) or `{ perk, rank }`, as `held_refs` reads it, so a maneuver a perk unlocks at a higher rank opens at that rank.
- **Differences from the issue:**
  - **The CLI name** is `riftweave action_menu`, the command's name, as for every command; the issue wrote `riftweave action-menu`. No separate screen: the human CLI is retired (PO_S23_02).
  - **From a session** [A]: the issue asked that the caller pass nothing a session holds. The command takes its input whole, like `actions` and `stance`; filling it from a held session and an encounter is the arena's (`BE_S08_32_arena-command`), which composes the menu with the encounter tracker.
  - **Picking an entry** is the caller's next command (`attack_sequence`, `casting`, `stance`, `actions`), as GD_S08_14's spec says; the command records nothing.
  - The GD_S08_14 commits are below this branch's: GD_S08_14 cannot merge alone (Go runs every vector file), so its pull request merges first and this one right after, or this one carries both.
- **Open:** should a locked action show, with the perk that unlocks it (GD_S08_14's question) [U]?
