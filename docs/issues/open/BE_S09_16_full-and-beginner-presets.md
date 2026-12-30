#### BE_S09_16_full-and-beginner-presets Name the full and the beginner module presets
- Priority: high
- Needs: BE_S09_14_apply-module-overrides, DE_S09_15_python-merge-reads-overrides
- Modified: 2026-12-29
- Delivery: Hand the two presets to `FE_S09_17_choose-full-or-beginner`.
- Do: The full game is the default. Keep two presets in data: full (the modules that make the full game) and beginner (none). An unspecified module list means full. A variant module, such as split armor, is in neither preset and stays off until chosen [A]. Keep a saved game that needs a module that is off, and say which one it needs.
- Keys: module presets
- Files: ~8 (backend/internal/module/, ruleset/schemas/, backend/cmd/, docs/backend/)
- See: docs/modules/module-system.md
- Done when: No settings and the full preset give the same results, the beginner preset runs core only, and a save that needs a missing module is kept unchanged with a message.
