#### FE_S39_15_show-table-module The app shows the table module (frontend)
- Priority: medium
- Needs: BE_S39_14_go-plays-table-module
- Modified: 2026-12-29
- Was: FE_S32_17_show-table-module, FE_S16_06_show-table-module
- Do: Show the module’s result on the page that already runs the core action, and hide it while the module is off.
- Files: frontend/src/app/, frontend/e2e/, frontend/src/locales/
- Done when: Vitest and Playwright cover it on and off over HTTP and WASM. One attack is one roll with it on.
