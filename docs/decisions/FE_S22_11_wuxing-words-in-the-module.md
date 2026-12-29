# FE_S22_11_wuxing-words-in-the-module Wuxing words and screen parts in the module folder, loaded only when it is on

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** `phase-block` moved to `modules/wuxing/` and is shown under `@defer` for the combat-support tab; the bestiary's phase filter, column, and cell sit under `*rwIfModule="'wuxing'"`; every wuxing word (the block's, the tab's, the filter and column header) is in the `wuxing` area; the words are fetched by `loadWuxingWords` as a chunk once the module is on. [V 2026-12-09, `wuxing-module.spec.ts` 5 of 5 at 1280 and 375px, the other chromium specs 74 passed, `ng test` 407 passed, `ng build` puts the block's template words in one chunk and none in main]
  - **`I18n.registerLate`:** words arriving after a template renders did not redraw it (the app is zoneless and the pipe has no signal), so `translate` now reads a signal that `registerLate` bumps. `register` itself is unchanged, since it runs during render and may not write a signal. [A]
  - **The Playwright dev servers run with `--no-hmr`:** with hot reload `ng serve` loads deferred blocks at once, so the network check saw the block in the first page. The production build and the Pages build load it lazily. [V 2026-12-09]
  - **A build check, `npm run check:chunks`,** reads a marker word per module and fails when it is in the main bundle or in no chunk; it is not in CI yet. [U]
- **Not covered:** `phase-badge` and `phase-matrix` are not under `@defer` (nothing shows them yet); the `wasm` and `pages` Playwright projects were not run. [U]
