#### BE_S10_10_play-melee-tactics-module Play the core rules with and without `melee_tactics`
- Priority: high
- Needs: GD_S10_09_split-melee-tactics-module
- Modified: 2026-12-29
- Delivery: Pass the command results to `FE_S10_11_show-melee-tactics-module`.
- Do: Make each command answer from the enabled rows only, offer nothing that needs a missing row and keep a saved character that used one.
- Keys: `melee_tactics`
- Files: ~12 (backend/core/, backend/internal/, backend/contract/)
- See: docs/backend/README.md
- Done when: Go passes the core and module vectors, and a save that needs the module is kept unchanged when it is off.
