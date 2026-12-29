#### FE_S26_08_show-wilderness-module Show the `wilderness` choices only when it is chosen
- Priority: high
- Needs: BE_S26_07_play-wilderness-module
- Modified: 2026-12-29
- Delivery: Pass the page scenario to `QA_S26_09_verify-wilderness-module`.
- Do: Hide the module's controls when it is off and show them when it is on, over HTTP and WebAssembly.
- Keys: `wilderness`
- Files: ~10 (frontend/src/app/, locales, frontend/e2e/)
- See: docs/backend/frontend.md
- Done when: Vitest and Playwright cover core, enabled and disabled.
