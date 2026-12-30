#### GD_S42_07_named-magic-items About 100 named magic items
- Priority: medium
- Needs: PO_S28_21_licensing-audit-tag-v1, M5-48
- Modified: 2026-12-29
- Was: GD_S35_18_named-magic-items, GD_S34_15_named-magic-items, GD_S14_03_named-magic-items, M6-09
- Do: Base, material, and enchantment already generate the ordinary magic items, so only the unique ones need writing: the D&D SRD 5.2 has about 250 magic items [A, approximate]. Add about 100 named items (weapons, armor, accessories, wondrous items, consumables) with a level, price, and loot placement, priced and checked against the M5-48 balance rules.
- Keys: new item rows (collection decided in the spec step)
- Files: ~8 (ruleset/data/equipment/, ruleset/data/loot/, ruleset/schemas/equipment.schema.json if a field is needed, ruleset/tests/vectors/, docs/modules/equipment.md)
- See: docs/modules/equipment.md, docs/core/loot.md, closed issue `M5-48`
- Done when: about 100 named items validate and pass the balance checks; each appears in at least one loot table; `validate.py` and the tests pass.
