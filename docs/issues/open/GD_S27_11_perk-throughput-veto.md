#### GD_S27_11_perk-throughput-veto Perk throughput veto and distillation
- Priority: high
- Needs: QA_S01_02_alpha-playtest-human-cli, BE_S08_10_compendium-catalog-cli, FE_S08_11_compendium-tables-page, BE_S08_05_bestiary-knowledge-cli, FE_S08_06_bestiary-page, FE_S02_16_perk-review-in-the-compendium
- Modified: 2026-12-29
- Was: GD_S20_18_perk-throughput-veto, GD_S01_03_perk-throughput-veto, M5-19
- Do: Use the alpha's perk tallies to judge every perk. Veto perks that inflate throughput (damage, actions, or recovery a level band cannot answer) or that no run took; distil perks that overlap into one; rename perks whose label or key does not say what they do; remove the vetoed ones. Check names and keys by hand in the compendium and the bestiary of the web app (owner, 2026-11-21): a list of every perk and monster is the debugging tool for the veto. Each perk gets one verdict: keep, merge, rename, or cut. A rename or removal is a breaking key change and is marked so in the changelog; references in examples, vectors, and docs move with it.
  - **Waits for the app (owner, 2026-12-16):** the by-hand check needs the compendium to filter perks by what they change, add the playtest tallies, and try a rank (`FE_S02_16_perk-review-in-the-compendium`); the verdicts are written after it.
- Files: ~8 (ruleset/data/features/core.json, docs/modules/progression.md, docs/decisions/GD_S27_11_perk-throughput-veto.md, ruleset/data/examples/, ruleset/tests/vectors/, ruleset/scripts/test_features.py)
- See: docs/decisions/M5-18.md, docs/stories/done.md (M2-01)
- Done when: every perk has a verdict and a reason in the decision record; no cut or renamed key is still referenced; the perk floor (60) still holds or the decision record moves it; vectors pass.
