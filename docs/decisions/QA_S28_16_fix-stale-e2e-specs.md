# QA_S28_16_fix-stale-e2e-specs Fix the e2e specs the stat tiles, the creation rail, and the pool bar left stale

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** fix the specs, not the pages. A page that works and a spec that looks for the old markup is a stale spec. One helper reads a record's entry whether it is a stat tile or a table row, so a later change between the two does not break ten specs again. [V 2026-12-09, `chromium` 65 passed, 1 skipped]
- **Differences:** none from the issue.
- **Open:** the `chromium-wasm` and `chromium-pages` projects were not run; the same specs run there and use the same helpers. [U]
- **Open:** the stat tile has no role of its own, so `entry` finds it by its `.label` and `.value` classes. A role on the tile (a `group` named by its label) would let the helper use roles only. [A]
- **Risk:** CI's frontend job runs these specs and was red on `development`; this PR should turn it green once the quick-sheet issue (FE_S25_13) lands or not, since that spec passes now.
