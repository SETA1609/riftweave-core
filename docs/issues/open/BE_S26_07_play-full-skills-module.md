#### BE_S26_07_play-full-skills-module Play the core rules with and without `full_skills`
- Priority: high
- Needs: GD_S26_06_split-full-skills-module
- Modified: 2026-12-29
- Delivery: Pass the command results to `FE_S26_08_show-full-skills-module`.
- Do: Make each command answer from the enabled rows only, offer nothing that needs a missing row and keep a saved character that used one.
- Keys: `full_skills`
- Files: ~12 (backend/core/, backend/internal/, backend/contract/)
- See: docs/backend/README.md
- Done when: Go passes the core and module vectors, and a save that needs the module is kept unchanged when it is off.
