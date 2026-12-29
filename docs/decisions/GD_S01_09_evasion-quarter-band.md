# GD_S01_09_evasion-quarter-band The evasion band is a quarter of the Evasion skill

Date: 2026-12-10
Modified: 2026-12-13

- **Decision (owner, 2026-12-10):** `evasion_rate` divides the Evasion skill by 4, rounded down (`combat/pipeline.json`), instead of 2. The dodge stance (`dodge_evasion_rate`, × 2), Unarmored Grace, Crossed Guard, and the guard stances keep their values. [V 2026-12-10, `combat` and `casting` vectors in Python and Go]
- **Endgame,** a maxed attacker (skill 100) against a defender with Evasion 100 in the dodge stance; a hit is a margin at or past the band:

  | Defender | Band, half | Hit, half | Band, quarter | Hit, quarter |
  |---|---|---|---|---|
  | dodge | 100 | crits only | 50 | 50 % |
  | dodge + Unarmored Grace tier 4 (+20) | 120 | crits only | 70 | 30 % |
  | dodge + Grace tier 4 + Low Guard (+10) | 130 | crits only | 80 | 20 % |

  100 Evasion stays the best defense in the game, without immunity. [V 2026-12-10, worked from the formulas]
- **How the vectors changed:** 43 vectors read the band. 36 keep their outcome, their band, and what their name says, with the defender's Evasion doubled (a quarter of twice the skill is the old half); 2 example vectors whose crit ignores the band are doubled too, so each worked example is one character throughout. 7 could not double (Evasion over 50, or an `add` on `evasion` that now moves the band by a quarter) and were rewritten case by case to test the same thing: Evasion 90 gives a band of 22 (margin 2 evaded; roll 55, margin 17, evaded); a crit inside the band at Evasion 100 (target 20, margin 17, band 25); Armored Evasion +10 on Evasion 58 moves the band from 14 to 17, and its pair without the perk reads 14; tier 3 is 80 + 15 = 95, a band of 23, margin 20 evaded; the two casting cases use a target with Evasion 100, a band of 25. No expected outcome was flipped to fit.
- **Docs:** the rule in `docs/core/combat.md` and `docs/modules/combat.md`, the generated `formula-trees.md`, and the worked examples of `docs/modules/combat.md` (Evasion doubled, rates unchanged). The frontend's `api.spec.ts` and the attack e2e read `combat.json`, so they follow it.
- **Checked:** `test_vectors.py` and `test_data_flowcharts.py` pass; `go test ./...` passes; a hidden check at the band's edge (Evasion 100: margin 24 evaded, 25 a hit; 99 rounds to 24; the dodge doubles 25 to 50) passes. `validate.py`, `test_integrity.py`, `test_author_export.py`, and `test_contract_diagram.py` fail on `development` itself, fixed by BE_S08_30 (#602). [V 2026-12-10]
