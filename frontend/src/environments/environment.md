# environment.ts

Modified: 2026-12-09

One typed `Environment` per build (FE_S18_02), swapped in by `fileReplacements` in `angular.json`: `environment.ts` is `local` (`ng serve`, WebAssembly), `environment.local-api.ts` (`app.sh`, with the server), `environment.container.ts` (`app-container.sh`, no dev console), `environment.pages.ts` (GitHub Pages). The app reads it through the `ENVIRONMENT` token ([../app/environment.ts](../app/environment.ts)), never a global. `rulesVersion` is `'dev'` in every file; the release tag still arrives as the `RIFTWEAVE_RULES_VERSION` define, the one define left, since a static file cannot know the tag [A]. The table of values is in [docs/backend/frontend.md](../../../docs/backend/frontend.md#environments). The Pages file carries no local value (a spec fails on one). Offline first: `rooms` and `telemetry` only add online features.

The dev console `rw` is kept out of the `container` and `pages` bundles by a second `fileReplacements` entry in those two configurations: [../app/dev-console-loader.ts](../app/dev-console-loader.ts), the only file that imports the console, is swapped for `dev-console-loader.off.ts`, a no-op. A flag read at run time (`environment.dev`) cannot do this: the bundler still emits the console chunk. So the loader file and `dev` must agree; `dev` is the flag for dev-only routes. [V 2026-12-09, grep of the four built bundles]
