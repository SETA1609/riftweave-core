#### FE_S38_17_breakthrough Show breakthrough on the level-up page
- Priority: medium
- Needs: BE_S38_16_breakthrough
- Modified: 2026-12-29
- Was: FE_S31_05_breakthrough, FE_S15_11_breakthrough
- Do: Offer a breakthrough only when eligible. Show the level, threshold and resulting modifier. Hide module choices when disabled.
- Keys: progression results
- Files: frontend/src/app/, frontend/e2e/, frontend/src/locales/
- Done when: Vitest and Playwright cover the action and refusal over HTTP and WASM. The benefit occurs once, and disabling the module restores the ordinary level-up.
