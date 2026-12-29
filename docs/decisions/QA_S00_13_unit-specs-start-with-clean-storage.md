# QA_S00_13_unit-specs-start-with-clean-storage Every unit spec starts with empty storage

Date: 2026-12-10
Modified: 2026-12-13

- **Decision:** clear `localStorage` and `sessionStorage` in a global `beforeEach` (`frontend/src/test-setup.ts`, the builder's `setupFiles`), rather than turning the builder's `isolate` on. Isolation would also fix it, but runs every spec file in a fresh environment, slower, and still leaves a test free to see what an earlier test of its own file saved; clearing before each test fixes both. [V 2026-12-10]
- **Reproduced:** on Node 24.22.1 pinned with `taskset` to 2 CPUs, 35 failures (2 outside `api.spec.ts`: `phase-badge`, `color-badge`); to 4 CPUs, 39 (6 outside: `condition-name`, `spellbook`). With the setup file, 33 at both, all in `api.spec.ts`'s HTTP and wasm cases, which need a running server and a wasm build that this check did not have. [V 2026-12-10]
- **Test:** `clean-storage.spec.ts` saves a language, a module, and a session value in one test, and the next test finds both storages empty and `AppContext` starting with no module and not that language; tests of one file run in order, so it fails every time without the fix, on any worker count.
- **Note:** after adding a setup file, a warm `.angular/cache` can run the first test without it once; a cold cache does not. [V 2026-12-10]
