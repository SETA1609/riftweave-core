#### QA_S00_13_unit-specs-start-with-clean-storage Every unit spec starts with empty storage, so a saved setting cannot leak between spec files
- Merged: #604, 2026-12-10
- Priority: high
- Needs: —
- Modified: 2026-12-10
- Do: The Frontend workflow on `development` fails on and off, in a different spec each run: `if-module.spec.ts` (the wuxing block still shown), `condition-name.spec.ts` (`Gift` for `Poison`), `storage.spec.ts` (Spanish text).
  - **Cause** [V 2026-12-10]: the Angular unit-test builder runs Vitest with `isolate: false` (`@angular/build`, `runners/vitest/executor.js`), so spec files that share a worker share one jsdom and its `localStorage`. A language or module one spec saves through `AppContext` is read by the next. Which files share a worker follows the CPU count: on Node 24.22.1 (CI's) pinned to 2 or 4 CPUs the leak shows locally, in different specs; unpinned it does not.
  - **Fix:** a global setup file, `frontend/src/test-setup.ts`, registered as the builder's `setupFiles`, clears `localStorage` and `sessionStorage` before every test. A spec's own `beforeEach` runs after it.
- Files: 8 (frontend/angular.json, frontend/src/test-setup.ts, test-setup.md, frontend/src/app/clean-storage.spec.ts, the story row, this issue, the decision, the changelog fragment)
- Done when: a spec that saves a setting in one test finds both storages empty in the next, and the whole suite on Node 24.22.1 pinned to 2 CPUs fails nowhere but in `api.spec.ts`'s server and wasm cases (which need a server or a wasm build).
