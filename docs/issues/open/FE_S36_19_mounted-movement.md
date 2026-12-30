#### FE_S36_19_mounted-movement Show mounted movement on the arena board
- Priority: medium
- Needs: BE_S36_18_mounted-movement
- Modified: 2026-12-29
- Was: FE_S29_14_mounted-movement, FE_S36_03_mounted-movement
- Do: Show legal destinations and AP before moving. Dismount and preview the same path again. Hide module choices when disabled.
- Keys: actions and arena results
- Files: frontend/src/app/, frontend/e2e/, frontend/src/locales/
- Done when: Vitest and Playwright cover the action and refusal over HTTP and WASM. Distance, AP and final squares agree with the movement vector.
