#### BE_S09_14_apply-module-overrides Apply a module's overrides in the rules commands
- Priority: high
- Needs: —
- Modified: 2026-12-29
- Delivery: Pass one overridden row and its expected result to `BE_S09_16_full-and-beginner-presets`.
- Do: Make the loader that the commands read replace a core row by key when an enabled module lists it in `overrides`. The catalog does this today; no use of the manifest's list was found in `backend/internal/data`. Refuse an undeclared duplicate.
- Keys: manifest `overrides`
- Files: ~8 (backend/internal/data/, backend/internal/module/)
- See: docs/core/overrides.md, docs/modules/module-system.md
- Done when: A Go test enables a module that changes one action's cost and `actions` returns the new cost; disabled, it returns the core cost.
