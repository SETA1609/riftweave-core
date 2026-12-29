#### GD_S23_06_crafting-module Crafting module: recipes, quality, stations
- Priority: medium
- Needs: M1-07, PO_S21_13_licensing-audit-tag-v1, QA_S22_18_verify-basic-craft
- Modified: 2026-12-28
- Was: GD_S34_01_crafting-module, GD_S15_01_crafting-module, POST-01, RW-31
- Delivery: Follow the S22 recipe through the command and item page, then verify the station refusal and quality across servers. [Check the same action across interfaces](../../../ROADMAP.md#feature-delivery).
- Do: Override the S22 recipe resolution key through the module manifest. Begin with the verified recipe. Add station, time and a quality formula as data. Use the same preview and craft operations, with module fields discovered from the active policy. Prove the station refusal and quality result with one recipe before expanding the catalog. Replay QA_S33_04 unchanged when disabled.
- Files: ~6 (ruleset/modules/<module>/, docs/modules/<module>.md)
- See: docs/modules/crafting.md, docs/archive/issues.md section 2
- Done when: module manifest and at least 30 recipes; quality formula in the AST with vectors.
