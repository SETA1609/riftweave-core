#### BE_S11_13_play-tactical-ap-module Play the core rules with and without `tactical_ap`
- Priority: high
- Needs: GD_S11_12_split-tactical-ap-module
- Modified: 2026-12-29
- Delivery: Pass the command results to `FE_S11_14_show-tactical-ap-module`.
- Do: Make each command answer from the enabled rows only, offer nothing that needs a missing row and keep a saved character that used one.
- Keys: `tactical_ap`
- Files: ~12 (backend/core/, backend/internal/, backend/contract/)
- See: docs/backend/README.md
- Done when: Go passes the core and module vectors, and a save that needs the module is kept unchanged when it is off.
