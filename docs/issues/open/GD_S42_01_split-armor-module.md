#### GD_S42_01_split-armor-module Override the whole-set policy with slots and layers
- Priority: medium
- Needs: QA_S41_04_verify-armor-set, PO_S01_01_licensing-audit-tag-v1
- Modified: 2026-12-24
- Delivery: Pass the same legal and refused inputs to `BE_S42_02_resolve-armor-layers`.
- Do: Create an optional manifest that lists the S41 policy key in `overrides`. Define legal slot and layer pairs and how occupied pieces contribute material, DR, weight and penalties. Start with head and torso and a legal second layer. Keep a complete set usable alone and prevent double counting it with pieces. Define handling of a split save when the module is unavailable.
- Keys: `split_armor` [A], S41 policy key, slot and layer rows, namespaced piece references
- Files: ~10 (ruleset/modules/split_armor/, ruleset/scripts/, ruleset/tests/vectors/, docs/modules/armor-layering.md)
- See: docs/core/overrides.md, ruleset/schemas/module.manifest.schema.json, docs/modules/armor.md
- Done when: Python vectors distinguish legal mixes, duplicate layers and set-plus-piece conflicts. An undeclared override fails. Removing the module leaves S41 vectors unchanged.
