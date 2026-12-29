# BE_S08_03_item-lookup-craft-preview Item lookup and craft preview, split

Date: 2026-12-04
Modified: 2026-12-13

- **This issue's done line is the split**, so the pull request is documents only and has no red test.
- **The lookup is `catalog`:** the new issue adds only crafted items and a price in copper [V 2026-12-04, `backend/contract/catalog.json`].
- **The craft preview waits for `GD_S15_01`**, the crafting module, which owns the check and the quality rule; that issue waits for the 1.0 licensing audit, so the preview is not soon [V 2026-12-04, `roadmap-order show`]. A smaller kernel preview rule would be an owner decision.
- **The page issue is split too:** `FE_S08_04` is now the lookup alone and `FE_S08_29` the crafting view, so the lookup page does not wait for crafting [A].
