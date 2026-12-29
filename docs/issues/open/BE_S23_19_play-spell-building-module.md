#### BE_S23_19_play-spell-building-module Play the core rules with and without `spell_building`
- Priority: high
- Needs: GD_S23_18_split-spell-building-module
- Modified: 2026-12-29
- Delivery: Pass the command results to `FE_S23_20_show-spell-building-module`.
- Do: Make each command answer from the enabled rows only, offer nothing that needs a missing row and keep a saved character that used one.
- Keys: `spell_building`
- Files: ~12 (backend/core/, backend/internal/, backend/contract/)
- See: docs/backend/README.md
- Done when: Go passes the core and module vectors, and a save that needs the module is kept unchanged when it is off.
