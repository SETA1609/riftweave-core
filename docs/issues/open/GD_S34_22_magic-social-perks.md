#### GD_S34_22_magic-social-perks Magic, social, and general perks: about 70 more
- Priority: medium
- Needs: PO_S21_13_licensing-audit-tag-v1, GD_S20_18_perk-throughput-veto, DE_S11_09_base-perk-schema
- Was: GD_S33_06_magic-social-perks, GD_S13_02_magic-social-perks, M6-03
- Do: The second half of the perk expansion (M6-02 is the first): about 70 perks in `magic`, `social`, `general`, `survival`, `knowledge`, and `utility` (53 today), so each magic color, each social and knowledge skill, and the summoner and support builds have a perk line from level 2 to 30. Same rules as M6-02: start from M5-47's gaps and M5-19's verdicts, modifiers on registered targets, bonuses in multiples of 5.
  - **Blocker added 2026-12-16 (PO_S00_14):** `DE_S04_01`: DE_S04_01 gives every feature row a `kind`, so a perk row added before it fails validation after it and the issue is rebased by hand.
- Keys: new `core:feature/<key>` perks
- Files: ~5 (ruleset/data/features/core.json, ruleset/data/modifier_targets/core.json, ruleset/tests/vectors/, docs/modules/progression.md, docs/decisions/GD_S34_22_magic-social-perks.md)
- See: docs/modules/progression.md, docs/modules/magic.md, closed issue `M5-47`
- Done when: about 125 perks in these categories validate; each color has at least 4 magic perks; `validate.py` and the tests pass.
