#### GD_S01_08_monster-level-one-pool Count a level 1 monster's creation pool
- Merged: #606, 2026-12-10
- Priority: high
- Needs: —
- Modified: 2026-12-10
- Do: Owner request, 2026-12-10, from the QA_S01_05 review ([docs/playtests/level-one-review.md](../../playtests/level-one-review.md)). A monster's unwritten fighting skills are `start + per_level × (level − 1)` with `per_level` 17, "an average actor's pool spent on one tag skill" (`docs/core/actor-sheet.md`, `monster_skill_growth` in `progression/core.json`). A level 1 player has already spent one pool at creation, so a level 1 monster fights at the bare `5 + 2 × attribute` (bandit: attack 11, evasion 13) against tag skills of 27 to 38, and hits only on crits (3 to 6 percent) [V 2026-12-10]. Change the growth to `start + per_level × level`, so a monster's level means what a player's does. A bug, not a balance choice: the five steps of the workflow, spec first.
- Keys: `monster_skill_growth` (its formula, not a new key)
- Files: ~6 (docs/core/actor-sheet.md, ruleset/data/progression/core.json, ruleset/tests/vectors/ (monster_sheet), backend/core/ (monster sheet), ruleset/scripts/monster_reference.py, docs/decisions/GD_S01_08_monster-level-one-pool.md)
- See: docs/playtests/level-one-review.md, docs/issues/done/M3-17.md, docs/issues/open/GD_S01_04_skill-damage-pacing.md
- Done when: a level 1 monster's unwritten fighting skill is its start plus 17, a `monster_sheet` vector pins it in Python and Go, and `validate.py` and the tests pass.
