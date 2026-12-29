#### BE_S20_26_no-module-on-by-default Turn no module on unless one is chosen
- Priority: high
- Needs: BE_S20_24_apply-module-overrides, DE_S20_25_python-merge-reads-overrides
- Modified: 2026-12-29
- Delivery: Hand the default and the explicit list to `FE_S20_27_choose-modules`.
- Do: An unspecified module list enables every module today. Make it enable none. Keep a saved game that needs a module, and say which one it needs.
- Keys: enabled module list
- Files: ~8 (backend/internal/module/, backend/cmd/, docs/backend/)
- See: docs/modules/module-system.md
- Done when: A fresh install runs core only, an explicit list still works, and a save that needs a missing module is kept unchanged with a message.
