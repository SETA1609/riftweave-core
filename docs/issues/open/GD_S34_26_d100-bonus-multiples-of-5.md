#### GD_S34_26_d100-bonus-multiples-of-5 Bonuses on a d100 target are multiples of 5
- Priority: low
- Needs: PO_S21_13_licensing-audit-tag-v1, DE_S11_09_base-perk-schema
- Was: GD_S33_10_d100-bonus-multiples-of-5, GD_S13_06_d100-bonus-multiples-of-5, M6-11
- Do: On a d100 nobody notices +3 against +5, and multiples of 5 keep the arithmetic at a table trivial. Make it a rule: a modifier on a d100 target (a skill, an attack, a check) is a multiple of 5. Round the rows that break it, and add a validator check against the registered target kinds (M5-32). Damage, DR, AP, and counts are not d100 targets and are exempt.
  - **Blocker added 2026-12-16 (PO_S00_14):** `DE_S04_01`: DE_S04_01 gives every feature row a `kind`, so a perk row added before it fails validation after it and the issue is rebased by hand.
- Keys: changes values of perks and situations that are not multiples of 5 **(breaking)**
- Files: ~6 (docs/core/modifier.md, ruleset/scripts/validate.py, ruleset/scripts/test_integrity.py, ruleset/data/features/core.json, ruleset/data/combat/situations.json)
- See: docs/core/modifier.md, docs/core/integrity.md
- Done when: no modifier on a d100 target has a value that is not a multiple of 5; a test fails on one; `validate.py` and the tests pass.
