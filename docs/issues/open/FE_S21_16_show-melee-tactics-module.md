#### FE_S21_16_show-melee-tactics-module Show the `melee_tactics` choices only when it is chosen
- Priority: high
- Needs: BE_S21_15_play-melee-tactics-module
- Modified: 2026-12-29
- Delivery: Pass the page scenario to `QA_S21_17_verify-melee-tactics-module`.
- Do: Hide the module's controls when it is off and show them when it is on, over HTTP and WebAssembly.
- Keys: `melee_tactics`
- Files: ~10 (frontend/src/app/, locales, frontend/e2e/)
- See: docs/backend/frontend.md
- Done when: Vitest and Playwright cover core, enabled and disabled.
