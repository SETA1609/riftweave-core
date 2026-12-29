#### GD_S11_12_split-tactical-ap-module Move the extra rules out of core into `tactical_ap`
- Priority: high
- Needs: QA_S09_18_verify-module-choice
- Modified: 2026-12-29
- Delivery: Pass the core and module fixtures to `BE_S11_13_play-tactical-ap-module`.
- Do: Keep a pool that refills each turn in core. Move guard from held points, carried points and the partial starting pool into an optional module that adds rows and overrides core rows by key. Say how a save that used the moved rows is read. Open: These numbers sit in the `pool` block, not in keyed rows, so the block needs a key a module can override.
- Keys: `tactical_ap` [A]
- Files: ~18 (ruleset/modules/tactical_ap/, ruleset/data/actions/, ruleset/data/features/, docs/core/)
- See: docs/core/overrides.md, docs/modules/module-system.md
- Done when: `validate.py` passes with the module present and absent, and the moved vectors run with the module.
