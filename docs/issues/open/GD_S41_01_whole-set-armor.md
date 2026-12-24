#### GD_S41_01_whole-set-armor Define one equipped item as the whole armor set
- Priority: medium
- Needs: GD_S01_19_worn-armor-against-the-damage-bands
- Modified: 2026-12-24
- Delivery: Pass the same legal and refused inputs to `BE_S41_02_equip-armor-set`.
- Do: Reconcile the current piece sum in combat and sessions with the new core rule. Define a keyed equipment policy for zero or one body set. Keep material, weight, armor class, evasion and DR consistent with the worn-set bands. Count a separate shield once. Preserve item references and specify how existing multi-piece saves are recognized without losing inventory or changing old replays. Reserve slot and layer combinations for S42.
- Keys: Equipment policy key [A], `core:armor/steel_chainmail`, `armor_dr`, `shield_dr`
- Files: ~12 (docs/core/combat.md, docs/modules/armor.md, docs/modules/armor-layering.md, docs/backend/sessions.md, ruleset/schemas/, ruleset/data/equipment/, ruleset/scripts/, ruleset/tests/vectors/)
- See: docs/core/overrides.md, docs/modules/combat.md §10, docs/core/versioning.md
- Done when: The Python reference and vectors cover none, one, replacement, removal, an invalid pair, a shield and legacy input. Validate the rows and keep the module absent. Record expected totals for BE and QA.
