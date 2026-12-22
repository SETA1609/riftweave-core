#### PO_S28_08_close-landed-parity-issues Close the parity issues that landed through one pull request
- Merged: #539, 2026-12-04
- Priority: medium
- Needs: FE_S28_07_gm-hazards-loot-economy
- Modified: 2026-12-04
- Do: Owner request, 2026-12-04: pull request #538, the top of the stacked S28 branches, was squash-merged and carried the work of `PO_S28_01` and `FE_S28_02` to `FE_S28_06`, so their own pull requests (#532 to #537) were closed unmerged and nothing moved their issues. Move the six to `done/` with `devops-tools close-merged-issue`, naming #538.
- Keys: none
- Files: ~12 (docs/issues/open and done, docs/stories/S28-frontend-parity.md, docs/decisions, changes)
- See: docs/issues/README.md#how-an-issue-closes
- Done when: the six issues are in `docs/issues/done/` with `Merged: #538, 2026-12-04`.
