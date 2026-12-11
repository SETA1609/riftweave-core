# BE_S01_11 Take the trained skill in the creation command

Date: 2026-12-11

- **Decision:** the creation draft takes `trained_skill`, a skill ref, set on the `background` step (the flow lists it among that step's fields). A skill the chosen background lists in `trained_skills` starts `trained_skill_bonus` (20) higher; any other is a problem of the `background` step, and the skill keeps its start. The finished actor stores the raised start. [V 2026-12-11, `creation` vectors in Python and Go]
- **Decision:** `rules` lists each background's `trained_skills`, so the app's creation step (FE_S01_12) offers the choice from the core, not from its own list. [V 2026-12-11]
- **Decision:** `monster_sheet` takes the monster's `trained_skill`, as the Python reference already did (GD_S01_10): an unwritten skill gets the bonus after its level growth and before the cap; a written skill gets none. [V 2026-12-11, `monster_sheet` vectors in Python and Go]
- **The choice stays optional** [A]: a draft without a trained skill is still complete. The issue asks only that the command take the choice and refuse a wrong one; `test_trained_skill.py`'s comment expected it to become required here. Requiring it would mark every saved draft and the app's creation flow incomplete until FE_S01_12 adds the step, so the requirement belongs with FE_S01_12 or a later issue. Open below.
- **Differences from the issue:** the `test_trained_skill.py` pins stay beside the new vectors, since they also cover `validate.py`'s check and `main_attack_skill`. The generated Python models (`models/creation.py`) and the contract diagram are beyond the file list; their tests fail until regenerated. `docs/core/actor-sheet.md` and `docs/modules/backgrounds.md` drop their "until BE_S01_11" notes.
- **Open:** should finish refuse a draft with no trained skill, once FE_S01_12 offers it [U]?
- **Risk:** no core monster row names its `trained_skill` yet (GD_S01_10's risk): the bonus reaches a monster only when the caller passes it.
