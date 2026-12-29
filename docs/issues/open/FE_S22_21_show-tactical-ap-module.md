#### FE_S22_21_show-tactical-ap-module Show the `tactical_ap` choices only when it is chosen
- Priority: high
- Needs: BE_S22_20_play-tactical-ap-module
- Modified: 2026-12-29
- Delivery: Pass the page scenario to `QA_S22_22_verify-tactical-ap-module`.
- Do: Hide the module's controls when it is off and show them when it is on, over HTTP and WebAssembly.
- Keys: `tactical_ap`
- Files: ~10 (frontend/src/app/, locales, frontend/e2e/)
- See: docs/backend/frontend.md
- Done when: Vitest and Playwright cover core, enabled and disabled.
