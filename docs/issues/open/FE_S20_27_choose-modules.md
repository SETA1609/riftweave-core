#### FE_S20_27_choose-modules Choose modules on a settings page
- Priority: high
- Needs: BE_S20_26_no-module-on-by-default
- Modified: 2026-12-29
- Delivery: Hand the page scenario to the QA issue.
- Do: List the modules, all off on a fresh install, and use only the chosen ones on every page, over HTTP and WebAssembly.
- Keys: module settings
- Files: ~10 (frontend/src/app/, locales, frontend/e2e/)
- See: docs/backend/frontend.md
- Done when: Playwright turns a module on, sees its rows, turns it off and sees core again after a reload.
