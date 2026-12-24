#### GD_S08_45_basic-craft Resolve a basic recipe with one skill check
- Priority: medium
- Needs: M1-07
- Modified: 2026-12-24
- Delivery: Pass the same legal and refused inputs to `BE_S08_28_craft-preview-command`.
- Do: Define a keyed recipe rule using an existing recipe such as `forge_steel_longsword`. Preview the required inputs, output and chance. Resolve one seeded check against the recipe skill, specify the cost of failure, and apply inventory changes once. Leave stations, time and quality to S15. Keep level-up independent.
- Keys: `core:recipe/forge_steel_longsword`, a replaceable resolution row [A]
- Files: ~9 (docs/core/, docs/modules/crafting.md, ruleset/schemas/, ruleset/data/crafting/, ruleset/scripts/, ruleset/tests/vectors/)
- See: ruleset/data/crafting/basic_recipes.json, docs/core/resolution.md, docs/core/overrides.md
- Done when: Python vectors pin a read-only preview, success, failure and a missing input with no mutation. Core validates with no module loaded.
