# FE_S01_24_register-page-tools Register `search` and `execute` as WebMCP tools in the web app

Date: 2026-12-29
Modified: 2026-12-29

- **Decision:** the page registers the two tools through Angular's `provideExperimentalWebMcpTools` (`webmcp.ts`), as `FE_S32_02` settled, not through a hand-written adapter. Without `document.modelContext` nothing happens. [V 2026-12-29, `webmcp.spec.ts` on both builds]
- **Definitions:** `frontend/src/api/page-tools.json` is a copy of the server's `GET /v1/tools`, because the WebAssembly core has no route that lists them. A Go test in `internal/registry` fails when the copy differs. [V 2026-12-29]
- **Confirmation:** before running a plan, the page asks `search` which of its called functions are `mutates`, and the person confirms those steps. A dry run is not confirmed. Cancel has the focus, and Escape cancels. In the page's core only `dev` is `mutates`.
- **Input keys:** a top-level key that is not exactly a property of the tool's schema is refused. The core reads those keys without regard to case, so `Steps`, or `Dry_run` beside `dry_run`, ran a changing step unasked in the first version. [V 2026-12-29, `POST /v1/commands/execute`]
- **Differs from the issue:** the tools use no game state, so they are not removed when the game changes. No `toolchange` handling: the page only produces tools.
- **Not checked:** an agent in a Chrome with WebMCP enabled, which the issue's "Done when" asks for. It needs a person with such a browser. [U]
- **Open:** the core itself still reads command keys without regard to case; whether it should refuse them is a backend question.
