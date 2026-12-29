# GD_S01_08_monster-level-one-pool A monster's fighting skills count its first level

Date: 2026-12-10
Modified: 2026-12-13

- **Decision (owner, 2026-12-10, a bug):** a monster's unwritten fighting skill (category `combat` or `magic`) is `min(skill_cap, start + per_level × level)`, not `× (level − 1)`. A level counts one pool, the first included, as a level 1 player has already spent the creation pool. `per_level` stays 17. [V 2026-12-10, `monster_sheet` vectors in Python and Go]
- **Effect at level 1:** the QA_S01_05 bandit goes from attack 11 and evasion 13 (crits only, 3 to 6 percent) to 28 and 30, against player tag skills of 27 to 38. A monster now reaches the cap of 100 one level earlier (level 5 for a start of 15).
- **Test change:** `test_bestiary.py`'s pace test modelled a level L player as having spent L − 1 pools, the same omission; it now counts the creation pool too (`× level`), so a monster still stays within 15 points of an average player's tag skill at every level from 1 to 30. Before the fix it fails at levels 1 to 4 by 15.5 to 17 points.
- **Vectors:** the level 1 growth vector reads 32 and 34 (start + 17); the level 5 one moved to level 4, which keeps its numbers (83, 85, 83) below the cap so it still shows growth, not the cap; Armored Evasion at level 3 reads 15 + 51 + 5 = 71. A hidden check (level 2, a row with no level, level 5 at the cap, stealth not growing) passed on both attempts.
- **Not here:** `validate.py`, `test_integrity.py`, `test_author_export.py`, and `test_contract_diagram.py` fail on `development` itself, fixed by BE_S08_30 (#602). [V 2026-12-10]
