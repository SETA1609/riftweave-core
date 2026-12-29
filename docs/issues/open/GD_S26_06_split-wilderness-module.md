#### GD_S26_06_split-wilderness-module Move the extra rules out of core into `wilderness`
- Priority: high
- Needs: QA_S20_28_verify-modules-off-by-default
- Modified: 2026-12-29
- Delivery: Pass the core and module fixtures to `BE_S26_07_play-wilderness-module`.
- Do: Keep rest, buy and sell in core. Move hazards and the detailed loot and economy tables into an optional module that adds rows and overrides core rows by key. Say how a save that used the moved rows is read. Open: The release criteria count at least 10 hazards in core, so that floor has to move or change.
- Keys: `wilderness` [A]
- Files: ~18 (ruleset/modules/wilderness/, ruleset/data/hazards/, ruleset/data/loot/, ruleset/data/economy/, docs/core/)
- See: docs/core/overrides.md, docs/modules/module-system.md
- Done when: `validate.py` passes with the module present and absent, and the moved vectors run with the module.
