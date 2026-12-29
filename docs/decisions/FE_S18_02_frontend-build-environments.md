# FE_S18_02_frontend-build-environments One typed environment per frontend build

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** `Environment` in `frontend/src/environments/`, one file per build swapped in by `fileReplacements`, read through the `ENVIRONMENT` token; the configurations `local` (default), `local-api`, `container`, `pages`; a `LOGGER` that drops messages below the environment's level. Only `RIFTWEAVE_RULES_VERSION` stays a `define`. [V 2026-12-09, Vitest 386 passed, `ng build` of all four configurations succeeded]
- **Differences from the issue:**
  - The dev console is dropped from the `container` and `pages` bundles at build time, without a `define`: those configurations swap `app/dev-console-loader.ts` (the only importer of the console) for a no-op with a second `fileReplacements` entry. A run-time `environment.dev` check, and a constant `DEV` export, both left the console chunk in the output. The loader file and `dev` must agree by hand. [V 2026-12-09, grep of the four built bundles]
  - `rooms.anonKey` in the two local files is a placeholder (`local-anon-key`); `supabase status` prints the real one. Nothing reads `rooms` or `telemetry` yet (S10, observability). [A]
  - Not run: the Playwright projects (`chromium-wasm`, `chromium-pages`), the container image build, and the docs section "Environments" table in `docs/backend/frontend.md` is added here but unchecked against a deployed Pages site. [U]
