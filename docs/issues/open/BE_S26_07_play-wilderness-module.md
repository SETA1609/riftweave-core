#### BE_S26_07_play-wilderness-module Play the core rules with and without `wilderness`
- Priority: high
- Needs: GD_S26_06_split-wilderness-module
- Modified: 2026-12-29
- Delivery: Pass the command results to `FE_S26_08_show-wilderness-module`.
- Do: Make each command answer from the enabled rows only, offer nothing that needs a missing row and keep a saved character that used one.
- Keys: `wilderness`
- Files: ~12 (backend/core/, backend/internal/, backend/contract/)
- See: docs/backend/README.md
- Done when: Go passes the core and module vectors, and a save that needs the module is kept unchanged when it is off.
