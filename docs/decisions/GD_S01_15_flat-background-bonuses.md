# GD_S01_15_flat-background-bonuses Backgrounds give flat bonuses, with no trained-skill choice

Date: 2026-12-12
Modified: 2026-12-28

- **Decision:** a background gives flat bonuses to at least three skills, and the trained skill (GD_S01_10) is gone from the schemas, the data, both reference implementations, the Go build, and the docs. [V 2026-12-12, `run_tests.py` 49 of 49 test files; `validate.py` 58 of 58; `go vet`, `go test ./...`, the literals check]
  - **The schema refuses fewer than three** `skill_bonuses` (`minItems: 3`). Seven backgrounds had three or four already; the former soldier had two, and gains athletics at 8. Two build vectors read athletics 8 higher (a former soldier's builds).
  - **The size stays as it was** (6 to 12). The +20 of the trained skill is not replaced with a larger bonus here: a character starts weaker in its main skill than the level 1 review measured, and `GD_S20_20_level-one-damage-and-cost` retunes the level 1 start with damage and cost, with `GD_S01_16_weapon-backgrounds` adding the weapon backgrounds. [A]
  - **Monsters have no trained skill.** `monster_sheet` reads the skills a row writes and the start its level gives; `monster_reference.main_attack_skill` went with it. A draft or a row that still names `trained_skill` is read as if it did not: nothing reads the field.
  - **`test_trained_skill.py` became `test_background_bonuses.py`**: the three-bonus rule, the schema's refusal, no retired field in data or schemas, and the reference reading none. `check_trained_skills` and its gate in `validate.py` are removed.
  - **The generated tables** (`docs/core/data-model-diagram.md`, and the example characters' tables) were regenerated.
- **Differences from the issue:** the done-when says no file outside `docs/issues/done/` and `docs/decisions/` names a trained skill. Four still do, as history: the two dropped issues (`BE_S01_11`, `FE_S01_12`), the S01 story table (it lists the ids of `GD_S01_10` and those two), and the level 1 review, which now says where the trained skill was replaced.
- **Open:** whether a background's main skill should take a larger bonus; `GD_S01_13`'s call. [U]
