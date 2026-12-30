#### GD_S23_18_split-materials-module Move the extra rules out of core into `materials`
- Priority: high
- Needs: QA_S09_18_verify-module-choice
- Modified: 2026-12-29
- Delivery: Pass the core and module fixtures to `BE_S23_19_play-materials-module`.
- Do: Keep plain items with their printed numbers in core. Move materials, quality tiers and gems into an optional module that adds rows and overrides core rows by key. Say how a save that used the moved rows is read. Open: The crafting stories use materials, so they would require this module or a plain form of it.
- Keys: `materials` [A]
- Files: ~18 (ruleset/modules/materials/, ruleset/data/materials/, ruleset/data/tiers/, ruleset/data/gems/, ruleset/data/equipment/, docs/core/)
- See: docs/core/overrides.md, docs/modules/module-system.md
- Done when: `validate.py` passes with the module present and absent, and the moved vectors run with the module.
