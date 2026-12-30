#### FE_S26_08_show-full-skills-module Show the `full_skills` choices only when it is chosen
- Priority: high
- Needs: BE_S26_07_play-full-skills-module
- Modified: 2026-12-29
- Delivery: Pass the page scenario to `QA_S26_09_verify-full-skills-module`.
- Do: Hide the module's controls when it is off and show them when it is on, over HTTP and WebAssembly.
- Keys: `full_skills`
- Files: ~10 (frontend/src/app/, locales, frontend/e2e/)
- See: docs/backend/frontend.md
- Done when: Vitest and Playwright cover core, enabled and disabled.
