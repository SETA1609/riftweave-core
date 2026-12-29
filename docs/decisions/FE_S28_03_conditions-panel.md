# FE_S28_03_conditions-panel Conditions on the character in play, and their printed cards

Date: 2026-12-04
Modified: 2026-12-07

- **A panel of the play sheet** (`rw-conditions-panel`); the play sheet runs and saves its steps.
- **Apply is an effect event**, offered from the `applied_by` lists of the catalog's condition rows, because a condition comes about by an effect; a condition no effect applies (`overdosed`) is not offered [V 2026-12-04, unit spec].
- **Open:** `values` are computed from the modifiers alone, since the session sends no `base` values [V 2026-12-04, backend/core/session.go].
- **Checks:** `npm test` (299), Playwright on `chromium` and `chromium-wasm` (93 passed, 1 skipped), and `npm run build` [V 2026-12-04].
