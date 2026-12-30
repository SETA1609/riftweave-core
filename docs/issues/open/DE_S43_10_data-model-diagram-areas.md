#### DE_S43_10_data-model-diagram-areas The data model diagram, one area at a time
- Priority: low
- Needs: —
- Modified: 2026-12-29
- Was: DE_S36_15_data-model-diagram-areas, DE_S35_14_data-model-diagram-areas, DE_S21_11_data-model-diagram-areas, DE_S03_01_data-model-diagram-areas, M5-65
- Do: Owner request, 2026-11-16: the M5-57 page draws 43 collections in one diagram, too many to read. Keep it, and add one diagram per area: combat, magic, characters (races, backgrounds, features, skills, progression), monsters (types, templates, summons), items and crafting (equipment, materials, gems, tiers, recipes), and world (economy, loot, hazards, rest). The areas are a table in the generator, and a collection no area names fails the test, so a new collection must be placed [A]. A collection referenced from another area is drawn as a small stub box linking to its own area.
- Keys: the area table in `data_model_diagram.py`
- Files: ~3 (ruleset/scripts/data_model_diagram.py, ruleset/scripts/test_data_model_diagram.py, docs/core/data-model-diagram.md)
- See: docs/core/data-model-diagram.md, ruleset/scripts/data_model_diagram.py
- Done when: each area has its own generated diagram and the full one stays; a collection with no area fails the test; the drift test passes.
