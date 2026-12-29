#### FE_S23_20_show-spell-building-module Show the `spell_building` choices only when it is chosen
- Priority: high
- Needs: BE_S23_19_play-spell-building-module
- Modified: 2026-12-29
- Delivery: Pass the page scenario to `QA_S23_21_verify-spell-building-module`.
- Do: Hide the module's controls when it is off and show them when it is on, over HTTP and WebAssembly.
- Keys: `spell_building`
- Files: ~10 (frontend/src/app/, locales, frontend/e2e/)
- See: docs/backend/frontend.md
- Done when: Vitest and Playwright cover core, enabled and disabled.
