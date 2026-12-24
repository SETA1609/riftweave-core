#### BE_S08_42_arena-party-fighters-from-actors The arena builds the party's fighters from stored actors (backend)
- Priority: medium
- Needs: BE_S08_36_arena-fighters-from-actor-and-monster, GD_S08_41_arena-fighter-build-rules
- Modified: 2026-12-16
- Do: the party half of `BE_S08_36` (split 2026-12-16, PO_S00_14): `arena start` takes `party: [{ actor, weapon?, off?, armor?, control? }]` and builds each `arena_combatant` as `GD_S08_41` says, from `derived`, `action_menu`'s input, the weapon's and armor's rows, and `combat`'s defender, in Python and Go; the MCP `arena_start` takes the same input. It adds no number of its own.
  - **Blocked by (stories):** S08 (`GD_S08_41`, `BE_S08_36`); start with the existing armor input and shield separate. BE_S41_02 will connect this fighter to the whole-set resolver. S42 owns new slot and layer choices.
- Keys: `party` on `arena start`
- Files: ~12 (backend/contract/arena.json and common.json, backend/internal/arena/, backend/core/, backend/mcp/arena.go and its test, ruleset/scripts/kernel_reference.py, ruleset/tests/vectors/arena.json, docs/backend/mcp.md, docs/decisions/BE_S08_42_arena-party-fighters-from-actors.md, changes/BE_S08_42_arena-party-fighters-from-actors.md, this issue)
- See: docs/backend/sessions.md#the-arena, docs/issues/open/GD_S08_41_arena-fighter-build-rules.md
- Done when: `arena start` with a stored actor holding a longsword returns a fighter whose `menu`, `attacker`, `damage`, `dice`, and `defender` equal what the existing commands give, in Python and Go; an actor the menu cannot read is refused with words; the same input through the MCP tool gives the same arena; `validate.py`, the tests, and `go test ./...` pass.
