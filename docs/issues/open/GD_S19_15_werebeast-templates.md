#### GD_S19_15_werebeast-templates Werebeast templates: werewolf, werebear, and others
- Priority: medium
- Needs: GD_S20_05_character-template-model, GD_S20_13_template-slot-naming, DE_S14_12_base-perk-schema
- Modified: 2026-12-29
- Was: GD_S16_10_werebeast-templates, GD_S20_07_werebeast-templates
- Delivery: Apply and remove one template via character_template and the character sheet. Compare derived values after each step. [Check the same action across interfaces](../../../ROADMAP.md#feature-delivery).
- Do: Owner request, 2026-11-20: the `nature` templates of the `lycanthropy` family (a template is named by its slot, GD_S20_13_template-slot-naming), written as data in the model of `GD_S20_05_character-template-model`.
  - **The werebeasts:** at least werewolf and werebear, then others (wererat, weretiger, wereboar) as the owner picks.
  - **Each adds** attributes and skills of its beast:
    - a werewolf: AGI and PER, tracking and stealth;
    - a werebear: STR and END, more HP.

    Each also adds natural weapons (claws, a bite), and granted perks such as keen senses and regeneration [A].
  - **Two forms:** a werebeast has a human form and a beast form, and possibly a hybrid. Each form is a set of the template's modifiers that holds while the character is in that form, switched by an action with an AP cost [A]. Whether forms are part of the template model or a separate condition is settled with `GD_S20_05` [U].
  - **Drawbacks:** silver vulnerability (a damage-type or material weakness), and a moon-driven change the GM may call [A].
  - **The numbers:** checked against the balance bands at levels 5, 10, and 20, as the undead templates are.
  - **Blocker added 2026-12-16 (PO_S00_14):** `DE_S04_01`: DE_S04_01 gives every feature row a `kind`, so a perk row added before it fails validation after it and the issue is rebased by hand.
- Keys: `werewolf`, `werebear`, ... (`slot: nature`, `family: lycanthropy`); the forms; the change action
- Files: ~7 (ruleset/data/character_templates/core.json, ruleset/data/features/core.json, ruleset/data/natural_weapons/core.json, ruleset/data/actions/core.json, docs/modules/templates.md, ruleset/tests/vectors/derived_examples.json, changes/GD_S19_15_werebeast-templates.md)
- See: docs/issues/open/GD_S20_05_character-template-model.md, ruleset/data/natural_weapons/core.json, docs/stories/S00-process-and-conventions.md (the change action's AP)
- Done when: werewolf and werebear validate; `derived` vectors give a sheet in each form; changing form is an action with a cost; the balance report checks them.
