#### GD_S23_18_split-spell-building-module Move the extra rules out of core into `spell_building`
- Priority: high
- Needs: QA_S20_28_verify-modules-off-by-default
- Modified: 2026-12-29
- Delivery: Pass the core and module fixtures to `BE_S23_19_play-spell-building-module`.
- Do: Keep ready-made spells in core. Move building and changing spells into an optional module that adds rows and overrides core rows by key. Say how a save that used the moved rows is read. Open: Which spells count as ready-made.
- Keys: `spell_building` [A]
- Files: ~18 (ruleset/modules/spell_building/, ruleset/data/spells/, ruleset/data/casting/, docs/core/)
- See: docs/core/overrides.md, docs/modules/module-system.md
- Done when: `validate.py` passes with the module present and absent, and the moved vectors run with the module.
