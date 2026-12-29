# APP Reference backend

Modified: 2026-12-23

Roadmap: [APP](../../ROADMAP.md#app-reference-backend). Format and rules: [README.md](README.md).

## APP Reference backend

**Goal:** one fast backend, written in Go, serves the ruleset, built alongside the rules rather than after them: every rule the vectors pin can be called as a command, by an agent CLI, a human CLI, an HTTP API, or the Angular frontend, with the same inputs, results, and rolls. It is a second implementation of the kernel, checked against every vector in CI, so it cannot drift from the rules. It adds no rules; the vectors stay the authority.

**Spec:** `docs/backend/` (written in APP-01). Rules stay in `docs/core/` and `docs/modules/`.

**Done when:** every vector passes under the Python reference and under the Go backend in CI; the agent CLI, the human CLI, and the API return the same result for the same input and rolls; the frontend can create a character and resolve an attack through the API. Not a 1.0 gate, except the issues the alpha playtest (M5-18) runs on: APP-04, APP-05, and APP-08.

**Closed issues:**

- [x] `APP-01` Command contract: commands and their schemas as data (#74, 2026-11-04)
- [x] `APP-02` Go core: the kernel in Go, every vector in CI (#83, 2026-11-06)
- [x] `APP-03` Agent CLI (#98, 2026-11-09)
- [x] `APP-05` Human CLI (#125, 2026-11-11)
- [x] `APP-04` Session state and the play chain (#129, 2026-11-11)
- [x] `APP-08` Dev mode: inflict state on a session for testing (#142, #151, 2026-11-12)
- [x] `APP-06` HTTP API server (#150, 2026-11-12)
- [x] `APP-09` MCP server over the command contract (#157, 2026-11-13)
- [x] `APP-12` Sessions record skill purchases, perks, and learned spells (#169, 2026-11-14)
- [x] `APP-07` Angular frontend (#172, 2026-11-14)
- [x] `APP-19` The frontend follows its conventions: split files, reusable components, a Bootstrap look in raw CSS (#174, 2026-11-14)
- [x] `APP-21` Scripts run the frontend locally or in a container (#176, 2026-11-14)
- [x] `APP-11` Printouts generated from the data (#178, 2026-11-15)
- [x] `APP-20` Playwright end-to-end tests for the frontend (#179, 2026-11-15)
- [x] `APP-13` A session step applies the actor's perks, held modifiers, and gear (#183, 2026-11-15; with M3-15, which was stacked on it)
- [x] `APP-10` Spell authoring in the backend and frontend, with JSON export (#190, 2026-11-15)
- [x] `APP-14` The core runs in the browser as WebAssembly (#191, 2026-11-16)
- [x] `APP-23` An app context with a light and dark mode toggle (#204, 2026-11-16)
- [x] `APP-16` Saves in the browser: IndexedDB with JSON export and import (#205, 2026-11-16)
- [x] `APP-15` The frontend is published on GitHub Pages (#206, 2026-11-16)
- [x] `APP-37` File the build import and printing issues (#214, 2026-11-17)
- [x] `APP-25` One settings file that both apps read, export, and import (#220, 2026-11-17)
- [x] `APP-26` The human CLI opens on a main menu, and Start opens the tools (#228, 2026-11-18)
- [x] `APP-27` The Angular app opens on a home page, and Start opens the tools (#230, 2026-11-18)
- [x] `APP-36` The command contract drawn in Mermaid (#234, 2026-11-18)
- [x] `APP-42` File the observability and dev console issues, and raise the data-integrity priorities (#235, 2026-11-18)
- [x] `APP-43` Telemetry in the OpenTelemetry format, and a telemetry setting both apps share (#239, 2026-11-18)
- [x] `APP-48` The frontend's objects and functions in the browser console, in a dev build (#240, 2026-11-18)
- [x] `APP-30` A file made in one app opens in the other (#241, 2026-11-18)
