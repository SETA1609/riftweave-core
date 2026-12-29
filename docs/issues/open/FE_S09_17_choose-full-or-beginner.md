#### FE_S09_17_choose-full-or-beginner Ask full game or beginner game at first start
- Priority: high
- Needs: BE_S09_16_full-and-beginner-presets
- Modified: 2026-12-29
- Delivery: Hand the page scenario to the QA issue.
- Do: A fresh browser asks which game to play: full, preselected, or beginner for new players and one-night games. A saved choice is kept and can be changed on the module settings page, where single modules can also be chosen. Use only the chosen ones on every page, over HTTP and WebAssembly.
- Keys: module settings
- Files: ~10 (frontend/src/app/, locales, frontend/e2e/)
- See: docs/backend/frontend.md
- Done when: Playwright starts fresh, picks each preset, sees the matching rows and keeps the choice after a reload.
