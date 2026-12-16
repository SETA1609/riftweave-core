#### GD_S01_04_skill-damage-pacing Skill and damage pacing over thirty levels
- Status: todo
- Priority: high
- Needs: QA_S01_02_alpha-playtest-human-cli
- Was: M5-50
- Do: Found by the M5-18 agent runs: the main skill of every build reached the cap of 100 between level 5 and 8, the other tagged skills by level 8 to 17, and every skill a build raised by level 29, so the last 15 to 20 level-ups bought little that mattered; weapon damage stays its dice plus the attribute modifier while monster HP grows with level, so melee and ranged builds fled 17 to 20 of 30 fights after 12 rounds, where casters, whose spells grow by spell level, fled 2 to 13. Decide the pacing: a smaller pool, a cost that rises with the rating, a later cap, or damage that grows with skill or level [A]; then rerun the driver and compare.
  - **Evidence added 2026-12-16 (PO_S00_18):** the Fable design review (`docs/reviews/design.md`, PR #677, finding R-002) computed the same cap from the data: a tag skill bought with the whole pool reaches 100 at level 4.9 (15 + 17.5 × L), a monster's at level 5 (15 + 17 × L), so for levels 6 to 30 the attack and defence rolls of a capped player against a level 5 or higher monster are a fixed roll (evaded when the margin is under `E`, at most 25). It asks the owner whether the flat axis is intended (then say so in `docs/core/progression.md`) or the cap, the pool, or the evasion band should scale. `GD_S01_18` follows this issue's decision for the monster side.
- Files: ~6 (ruleset/data/progression/core.json, docs/core/progression.md, docs/core/combat.md, ruleset/tests/vectors/progression.json, docs/decisions/GD_S01_04_skill-damage-pacing.md, docs/playtests/README.md)
- See: docs/decisions/M5-18.md, docs/playtests/report.json, ruleset/data/balance/core.json
- Done when: a rerun of `playtest_driver.py` shows no build's main skill at the cap before level 15 and a level-matched melee fight ending within 12 rounds; the vectors and the decision record say what changed.
