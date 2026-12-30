#### FE_S34_29_show-weapon-advantage The app shows weapon advantage (frontend)
- Priority: medium
- Needs: BE_S34_28_go-plays-weapon-advantage
- Modified: 2026-12-29
- Was: FE_S27_09_show-weapon-advantage, FE_S39_03_show-weapon-advantage
- Do: Show the module’s result on the page that already runs the core action, and hide it while the module is off.
- Files: frontend/src/app/, frontend/e2e/, frontend/src/locales/
- Done when: Vitest and Playwright cover it on and off over HTTP and WASM. The attack names the advantage with it on.
