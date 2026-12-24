#### BE_S41_02_equip-armor-set Resolve one armor set for the stored actor
- Priority: medium
- Needs: GD_S41_01_whole-set-armor, BE_S08_42_arena-party-fighters-from-actors
- Modified: 2026-12-24
- Delivery: Pass the command fixtures and saved result to `FE_S41_03_armor-set-on-sheet`.
- Do: Expose equip, replace and remove through the command contract and session log. Derive defense from the active rows. Connect the arena fighters from BE_S08_42 to the same resolver. Validate before mutating, keep saved references and implement the legacy replay policy. Update OpenAPI and generated bindings.
- Keys: `session`, `combat`, stored actor equipment, equip operation [A]
- Files: ~14 (backend/contract/, backend/core/, backend/internal/, frontend/src/api/, docs/backend/sessions.md)
- See: docs/backend/api.md, docs/backend/mcp.md, docs/issues/open/BE_S08_42_arena-party-fighters-from-actors.md
- Done when: Go and Python agree on the S41 fixtures, including an invalid pair. CLI and session replay produce the expected HP, armor and shield values. HTTP and WASM expose the operation.
