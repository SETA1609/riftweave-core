# FE_S00_09_frontend-unit-test-gaps Unit specs for the frontend code that has none

Date: 2026-12-13
Modified: 2026-12-16

- **Decision:** four specs, 37 tests: `translate-pipe.spec.ts` (5), `saved-games.spec.ts` (13), `file-import.spec.ts` (12), `app-shell.spec.ts` (7). `character-list.spec.ts` already exists (FE_S25_06), so it is not repeated. No source file changed. [V 2026-12-13: full suite 578 passed, `tsc` clean]
- **Mutation check:** ten one-line breaks of the source (the pipe's `pure`, its `Said` branch, `BACKUP_DAYS`, `stale()`, the step count, the missing-module check, the spell check, the failure branch, the footer) were each caught by a spec. One, deleting the `Said` branch outright, fails the type check instead of a test. [V]
- **`app.spec.ts` never imports `App`;** the shell cases are all in `app-shell.spec.ts`. [V]
- **Fragile on purpose:** the footer tests read the literal `dev` from the `angular.json` define; if the define changes they change with it. [A]
- **Made with the worker flow:** one Haiku worker wrote the specs, with the mutation check in its brief; I re-ran the suite and the type check.
