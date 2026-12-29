#### GD_S25_25_split-full-skills-module Move the extra rules out of core into `full_skills`
- Priority: high
- Needs: QA_S20_28_verify-modules-off-by-default
- Modified: 2026-12-29
- Delivery: Pass the core and module fixtures to `BE_S25_26_play-full-skills-module`.
- Do: Keep the grouped sheet in core. Move the full skill list into an optional module that adds rows and overrides core rows by key. Say how a save that used the moved rows is read. Open: Attacks, spells and perks name single skills, so core has to say what a group answers for. This is the riskiest split.
- Keys: `full_skills` [A]
- Files: ~18 (ruleset/modules/full_skills/, ruleset/data/skill_groups/, ruleset/data/skills/, docs/core/)
- See: docs/core/overrides.md, docs/modules/module-system.md
- Done when: `validate.py` passes with the module present and absent, and the moved vectors run with the module.
