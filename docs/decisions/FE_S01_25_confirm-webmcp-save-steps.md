# FE_S01_25_confirm-webmcp-save-steps Confirm WebMCP steps on the current save

Date: 2027-01-01
Modified: 2027-01-01

- **Decision** — Extend [FE_S01_24](FE_S01_24_register-page-tools.md) with a browser binding for `session` calls using `operation: "step"` and no supplied session. Keep the two registered tools and the core plan executor. A supplied session stays independent of browser storage.
- **Why** — The previous acceptance test confirmed a disabled developer command. It could never show that a game persisted or replayed. [V 2027-01-01]
- **Order** — A later saved step takes the preceding step's returned session through a plan reference. This puts the ordering and any dependency errors in the existing executor. [V 2027-01-01, Chromium 156 native WebMCP, two nested steps, reload and replay]
- **Verification** — [V 2027-01-01] The HTTP and WebAssembly Playwright cases check cancellation, keyboard focus, a confirmed short rest and replay of the persisted IndexedDB log. The native smoke check used Chromium 156 with experimental web platform features enabled. The dialog handles Escape before it reaches the screen header.
- **Risk** — Cancellation can prevent dispatch and a subsequent write. A write that has already started can finish. Other tabs can edit browser storage independently. [A]
