#### FE_S37_14_survival-needs Show survival needs on the play sheet
- Priority: medium
- Needs: BE_S37_13_survival-needs
- Modified: 2026-12-29
- Was: FE_S30_07_survival-needs, FE_S37_03_survival-needs
- Do: Show the next threshold and changes after eating, drinking or resting. Keep the existing meal replacement display. Hide module choices when disabled.
- Keys: consume and rest results
- Files: frontend/src/app/, frontend/e2e/, frontend/src/locales/
- Done when: Vitest and Playwright cover the action and refusal over HTTP and WASM. Meter values, remaining food and active penalties agree with the nutrition vectors.
