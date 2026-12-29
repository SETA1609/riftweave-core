#### GD_S42_05_bestiary-levels-1-15 Bestiary levels 1 to 15: about 25 more, with animals and stock NPCs
- Priority: medium
- Needs: PO_S28_21_licensing-audit-tag-v1, M3-10, M3-15
- Modified: 2026-12-29
- Was: GD_S35_16_bestiary-levels-1-15, GD_S34_13_bestiary-levels-1-15, GD_S14_01_bestiary-levels-1-15, M6-07
- Do: The D&D SRD 5.2 has about 300 stat blocks, animals and stock NPCs included [A, approximate]. Monster templates (M3-10) turn one base into several variants, so about 150 base monsters is parity. Bring levels 1 to 15 from 46 to about 70, adding the common animals and the stock NPCs a referee reaches for (guard, bandit, priest, mage, noble, merchant [A]), with perks where M3-15 allows.
- Keys: new `core:monster/<key>` rows
- Files: ~5 (ruleset/data/monsters/core.json, ruleset/data/monsters/bases/, ruleset/tests/vectors/, docs/modules/monsters.md)
- See: docs/modules/monsters.md, closed issue `M3-10`, closed issue `M3-15`
- Done when: about 70 monsters at levels 1 to 15, with animals and stock NPCs; every phase appears; the balance checks pass; `validate.py` and the tests pass.
