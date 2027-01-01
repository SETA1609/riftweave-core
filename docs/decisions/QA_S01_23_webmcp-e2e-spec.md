# QA_S01_23_webmcp-e2e-spec The Playwright spec for page tools, written first

Date: 2026-12-29
Modified: 2026-12-29

- **Decision:** `frontend/e2e/webmcp.spec.ts` installs its own `document.modelContext` and calls the tools as an in-page agent would, on the API and the WebAssembly builds. It is red until `FE_S01_24_register-page-tools`: 12 cases fail because no tool is registered; the two cases without a `modelContext` pass now and must keep passing. [V 2026-12-29, `npx playwright test webmcp.spec.ts`]
- **The page's contract, set here:** the confirmation is an `alertdialog` named "Confirm agent action" that names each changing step and its function, with buttons "Run" and "Cancel". A cancelled plan answers `{ "error": ... }` with no `steps`. A tool may answer with an object or the same as JSON text.
- **Differs from the issue:** the page's core holds no saved game, so no plan can change one and replay it. The only function it marks `mutates` is `dev`, so the confirmation is tested with a `dev` step, which the core then refuses because dev mode is off. [V 2026-12-29, `search` on the running server]
- **Not done:** the second project in a Chrome with the WebMCP flag. No such Chrome is known to run in CI. [U]
