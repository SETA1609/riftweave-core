#### GD_S21_14_split-melee-tactics-module Move the extra rules out of core into `melee_tactics`
- Priority: high
- Needs: QA_S20_28_verify-modules-off-by-default
- Modified: 2026-12-29
- Delivery: Pass the core and module fixtures to `BE_S21_15_play-melee-tactics-module`.
- Do: Keep attack, jab, block and dodge in core. Move fighting stances, trip, disarm and their perk ladders into an optional module that adds rows and overrides core rows by key. Say how a save that used the moved rows is read. Open: Which shield and evasion perks stay in core.
- Keys: `melee_tactics` [A]
- Files: ~18 (ruleset/modules/melee_tactics/, ruleset/data/stances/, ruleset/data/maneuvers/, ruleset/data/features/, docs/core/)
- See: docs/core/overrides.md, docs/modules/module-system.md
- Done when: `validate.py` passes with the module present and absent, and the moved vectors run with the module.
