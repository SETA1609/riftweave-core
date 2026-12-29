#### GD_S30_17_enchanting-module Magic crafting module: enchanting
- Priority: low
- Needs: QA_S30_12_station-crafting, M3-01
- Modified: 2026-12-29
- Was: GD_S23_14_enchanting-module, GD_S34_09_enchanting-module, GD_S15_03_enchanting-module, POST-03, RW-33
- Delivery: Start with a fixed recipe and an unenchanted item. Compare remaining slots and uses in crafting and inventory, on and off. [Check the same action across interfaces](../../../ROADMAP.md#feature-delivery).
- Do: Affix vs full item model, charges, attunement, rarity, runes. Owner rule, 2026-11-12: magic items give spell-like abilities with casts or uses per day; scrolls stay gold-only consumables (M5-48). Owner rule, 2026-11-12: the module has two paths. **Enchanting** puts enchantments on weapons and armor (the base item's `enchantment_slots`, material, and phase). **Wondrous items** are made from fixed recipes, like any other crafting recipe, with the `enchanting` skill as the recipe's check [V owner 2026-11-12], for example a wand of fireball. A wondrous item can only hold a stock spell, one authored in `spells/core.json`, never a spell a player crafted, so a recipe names its spell by `core:spell/<key>`. Its casts or uses per day follow the rule above.
- Files: ~6 (ruleset/modules/<module>/, docs/modules/<module>.md)
- See: docs/modules/magic-crafting.md
- Done when: decision record, then data and vectors.
