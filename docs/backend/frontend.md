# Frontend

Modified: 2027-01-01

`frontend/` is an Angular app over the core (APP-07): through the HTTP API ([api.md](api.md)), or
through the Go core compiled to WebAssembly in the page, so it can be served as a static site with
no server (APP-14). It is an adapter like the CLIs: it builds a command's input from a form, sends
it, and shows the result. It holds no rule. A number it shows comes from a response, never from a
formula of its own. [A]

## The client

The client is typed from the server's own OpenAPI document, never by hand:

```
npm run generate   GET /openapi.json from a running riftweave-server
                   → openapi-typescript → src/api/openapi.d.ts (checked in)
src/app/api.ts     openapi-fetch over those types: one function per call the app makes
```

The generated file is checked in, so the app builds without a server; `npm run generate` refreshes
it after a contract change. The frontend workflow regenerates it against the server it starts and
fails when the checked-in file differs, keeping the regenerated file as the `openapi-types`
artifact, so a contract change cannot leave it behind (FE_S00_05). [V 2026-11-20, this workflow]
`npm run generate` runs `openapi-typescript` 7.13.0 through `npx`, not as a dependency: it pins
TypeScript 5 as a peer, and Angular 22 needs TypeScript 6. [V 2026-11-14]
`api.ts` sends every call through a transport: `httpTransport(baseUrl)` over openapi-fetch, or
`wasmTransport(core)`, which maps the same paths onto the commands the server would run
(`/v1/commands/<name>` to `<name>`, the session paths to `session` with their `operation`). The
build chooses: its `Environment`'s `api` is `null` (WebAssembly) or `''` (the dev proxy or nginx;
[Environments](#environments)). The server sends no CORS headers (api.md, Not covered), so
`ng serve --configuration local-api` proxies `/v1` and `/openapi.json` to `127.0.0.1:8080`
(`proxy.conf.json`).

## The core in the browser

How WebAssembly works, and why this is built the way it is, with the upstream sources quoted:
[docs/theory/webassembly.md](../theory/webassembly.md).

```
./scripts/build-wasm.sh   copy ruleset/data and ruleset/modules into backend/cmd/riftweave-wasm/ruleset
                          GOOS=js GOARCH=wasm go build → frontend/public/riftweave.wasm
                          copy the same Go's lib/wasm/wasm_exec.js → frontend/public/
src/app/wasm.ts           load wasm_exec.js, instantiateStreaming(fetch('riftweave.wasm')), go.run,
                          wait for riftweaveReady; run(command, input) → result or Error
```

- **One entry point.** `backend/cmd/riftweave-wasm` sets `globalThis.riftweave.run(command,
  input)` over `core.Run`, the function the CLI, the HTTP API, and MCP call. `dev` is refused, as
  over HTTP. A refusal comes back as the rule's message, the same text the API sends in `error`.
- **The data is embedded,** read through the loader's `fs.FS`, so the core and the data in one
  `.wasm` file come from one commit. The copy and the build outputs are gitignored.
- **Size:** `riftweave.wasm` is 9,326,790 bytes, 2,321,453 gzipped (Go 1.26.1, `-trimpath
  -ldflags="-s -w"`); about 1 MB is the data. The app shows "Starting the rules engine…" until
  the core is ready, about 0.1 s after the file compiles. [V 2026-11-15]

## Screens

The app opens on the home page, the main menu of [app-layout.md](app-layout.md), and the Angular
router shows one screen at a time (APP-27). The routes use the hash (`#/play/attack`), so the
static Pages build reloads any page and works offline with no server-side fallback. [A]

| Route | Shows |
| --- | --- |
| `/` | the home page: Start, Characters (APP-33), Settings, Modules, Network |
| `/play` | the tools: GM tools, Character creation, Spell creation, Skill resolution, Bestiary (APP-29), Compendium (FE_S08_11), Saved games |
| `/play/gm_tools` | Resolve an attack, Encounter tracker (APP-34), Playthrough |
| `/play/<tool>` | the tool's screen below |
| `/settings`, `/modules`, `/network` | the settings file of APP-25, one screen each |

The three menus are one component, `rw-menu-grid` (`ui/menu-grid`), which reads
`backend/contract/menu.json` and shows a menu's entries as cards; a pending entry is a disabled
card with its issue id. An entry whose issue is pending only in the CLI (`issue_apps` without
`web`) is a link here, as the CLI reads it (FE_S09_02).

| Screen | Calls | Shows |
| --- | --- | --- |
| Skill resolution | `resolution` with the skill and its value, LCK, one target modifier, and the roll | the target, success, margin, and tags |
| Character creation (FE_S25_05) | `creation` `rules`, `check`, and `finish`; `catalog` ([creation.md](../../frontend/src/app/creation/creation.md)) | the flow's steps, the draft's sheet, and the saved character |
| Attack resolver | `combat` with the attacker (skill, roll, LCK), the defender (evasion, armor DR, a carried shield's DR and the shields skill, HP, and a dodge or block stance), the delivery, and the damage roll | each step of the result: the target, the margin, crit, the evasion and block bands, evaded or blocked, the damage after DR, and HP after (M3-27) |
| Character (the play sheet, FE_S28_02) | for the game in play: a `derived` step that is not saved, for the maxima; `catalog list consumables`; `rest`, `consume`, `conditions`, `casting`, and `spellcraft` as saved session steps; `progression read_skill` for a spell's skill; `print` for a condition card ([play-sheet.md](../../frontend/src/app/play-sheet/play-sheet.md)) | HP, MP, SP, and AP against their maxima, the held conditions, the equipped items, and each step's result |
| Attack panels, under the attack resolver (FE_S28_05) | `attack_sequence`, `ammunition recover`, and `actions` ([attack-panels.md](../../frontend/src/app/attack-panels/attack-panels.md)) | every strike with its rolls, the rounds recovered, and the AP pool and cost |
| Stances and party support (FE_S28_06) | `stance`, `overwatch`, `command_summons`, `share`, and, with the `wuxing` module, `wuxing` ([combat-support.md](../../frontend/src/app/combat-support/combat-support.md)) | each command's result |
| Hazards, loot, and trade (FE_S28_07) | `hazard`, `loot`, `economy`, and `catalog` for the monsters ([gm-world.md](../../frontend/src/app/gm-world/gm-world.md)) | each command's result |
| Playthrough | `POST /v1/sessions/step` for each step of `ruleset/tests/vectors/playthrough.json`, then `replay` | each step's input and result, and whether the replay matches |
| Spell editor | `author`: `load` a spell, `effects` for its color's pool, and `check` the draft after each change (debounced), with `export: { shape: core }` for the download ([spells.md](../../frontend/src/app/spells.md), FE_S09_02) | the draft's fields and effects, the cost, the problems and warnings, and a `spells.json` core export |
| Compendium | `catalog`: `collections`, then `list` for the collection shown; with the bestiary setting on, `bestiary view` for the monsters ([compendium.md](../../frontend/src/app/compendium/compendium.md)) | every collection as a table in `rw-data-table` ([data-table.md](../../frontend/src/app/ui/data-table.md)) that sorts and filters, and a row's entry with links to the rows it names |
| Saved games | `replay` on an opened file | the saves in this browser (name, rules, last played, last backup), a backup file for each, and what opening a file found |

Every roll is an input field, as in the vectors: the app rolls nothing unless asked, and a rolled
value comes from `crypto.getRandomValues` and is written into the field before the call, so a result can be read back against a vector.
The playthrough runner sends each vector's input as a session step, as given, and all twelve
steps match their vectors and the replay matches. [V 2026-11-14, by hand against the server]

## Saves

How the app should use IndexedDB, store by store, and why: [docs/theory/indexeddb.md](../theory/indexeddb.md)
(story S00).

A player's games live in their browser (APP-16), in two layers. [V 2026-11-16, `saves.spec.ts` and
`e2e/app.spec.ts` over both transports]

- **Autosave.** `Saves` (`src/app/saves.ts`, generated with `ng generate service saves`) writes a
  save to IndexedDB (database `riftweave`, store `saves`) when a session starts and after every
  step, and the next step runs only once the write is done. A save is `{ id, name, rules_version,
  last_played, last_backup, session }`. The app resumes the latest save when it starts.
  Since database version 2 (FE_S27_03) the store `saves` keeps the header (the session without its log,
  the step count, `changed_at`) and the store `steps` one record per step, keyed `[save id, index]`, so an
  autosave writes one step, not the whole log. The list reads headers only; a backup joins the steps back
  into today's session JSON.
  `localStorage` is not used for saves: it is small, and it blocks the page.
- **Opening, upgrades, other tabs, failures** (FE_S27_02, [storage.md](../../frontend/src/app/storage.md)):
  both databases open through `openDatabase` at the version their file names (`SAVES_DATABASE`,
  `CHARACTERS_DATABASE`), and the upgrade runs one `case` per step from the version the device
  had. A connection closes when another tab opens a newer version, and the shell says to reload;
  an open another tab blocks says to close the other tabs. A write that fails (full storage, a
  private window, an aborted transaction) is kept in memory and said, with "export now", so the
  page keeps working ([storage-alerts.md](../../frontend/src/app/ui/storage-alerts.md)).
  [V 2026-11-29, `storage.spec.ts` on `fake-indexeddb`]
- **Persistent storage.** The first save of a game or a character asks once for
  `navigator.storage.persist()`, since a browser may clear site data otherwise [U: which browsers
  clear it, and when, is not checked]. Settings shows whether storage is persistent and what
  `navigator.storage.estimate()` says is used. [V 2026-11-29, `e2e/storage.spec.ts`]
- **Characters.** The character list keeps its own database, `riftweave-characters` (store
  `characters`), so adding it needed no upgrade of the saves' database
  ([files.md](files.md#in-the-frontend)). Version 2 (FE_S27_04) adds `character_summaries`, which
  a list reads through its indexes, and the `profile` and `drafts` stores the roster and the
  creation flow use; the upgrade builds a summary for every saved character
  ([characters.md](../../frontend/src/app/characters.md)).
- **Backup files.** "Download backup" writes `<name>.riftweave.json`: the session JSON itself,
  with its `rules_version` ([sessions.md](sessions.md#the-rules-version)), so the agent CLI
  replays it as it is: `jq '{operation: "replay", session: .}' mara.riftweave.json | riftweave
  session`. "Open file", or dropping a file on the saved games, replays it first: a file that
  replays to its actor is kept as the replayed game; one that does not is flagged as edited or
  broken, and the player may keep the saved character anyway; a file from other rules says which
  rules it was made with and that it was replayed under the current ones. A save with no backup,
  or a backup older than 7 days, is marked, and the screen says that saves live in this browser
  only.

## Environments

One typed `Environment` per build (FE_S18_02), swapped in by `fileReplacements`; the app reads it through the `ENVIRONMENT` token ([environment.md](../../frontend/src/environments/environment.md)).

| Field | `local` (`ng serve`, WebAssembly) | `local-api` (`app.sh`) | `container` (`app-container.sh`) | `pages` |
| --- | --- | --- | --- | --- |
| `api` | `null` | `''` | `''` | `null` |
| `dev` | `true` | `true` | `false` | `false` |
| `serviceWorker` | `false` | `false` | `false` | `true` |
| `rooms` | local Supabase | local Supabase | `null` | `null` until OPS_S18_03 |
| `telemetry` | `local`, `localhost:4318` | `local`, `localhost:4318` | `off` | `off` |
| `logLevel` | `debug` | `debug` | `info` | `warn` |

`RIFTWEAVE_RULES_VERSION` is the one remaining `define`, set to the release tag on Pages. The `container` and `pages` configurations also swap `app/dev-console-loader.ts` for a no-op, so the dev console is not in their bundles.

## Page tools for agents

In a browser with WebMCP the app registers two tools, `search` and `execute`, that run the core commands of those names over the app's transport (`webmcp.ts`, [FE_S01_24](../decisions/FE_S01_24_register-page-tools.md); background: [webmcp.md](../theory/webmcp.md)). A plan with a step that changes something waits for the person in a confirmation panel. Without WebMCP the app is unchanged.

A page agent can search for `^session$` and ask to advance the current save. For example, a short rest uses this plan.

```json
{"steps":[{"id":"recover","call":"session","input":{"operation":"step","step":{"command":"rest","input":{"occasion":"short_rest"}}}}]}
```

Omit `input.session` for a step on the current save. The dialog identifies the save and each command. A supplied session stays a calculation, including replay. A dry run checks the plan without writing. Cancellation or a change of save before recording discards the pending change. See [the adapter](../../frontend/src/app/webmcp.md).

## Tests

`npm test` runs the specs (Vitest, through `@angular/build:unit-test`). The API specs run twice,
through each transport: a real `riftweave-server` at `RIFTWEAVE_API` (default
`http://127.0.0.1:8080`), and the WebAssembly core read from `public/` (run
`./scripts/build-wasm.sh` first). Both must give the same results:

- **Create a character:** `derived` returns every stat, and `POST /v1/sessions` returns a session
  whose actor is the one sent.
- **Resolve an attack:** the first vectors of `ruleset/tests/vectors/combat.json` go through the
  app's attack call, and each result matches the vector's `expect`.

`npm run e2e` runs the end-to-end specs (`e2e/*.spec.ts`, Playwright, Chromium) twice: the
`chromium` project against the app served by `ng serve --configuration local-api` and its proxy, with a
real `riftweave-server` behind it, and the `chromium-wasm` project against the default build on
port 4300, with no proxy, where every call runs in the page. All three are started by
`playwright.config.ts` unless one is already running, so `./scripts/app.sh` and CI reuse theirs.
[V 2026-11-15, `npm run e2e` locally: 6 specs pass, 3 per project]
The specs act as a player: fill the character sheet and create a character, fill the attack form
with the first `combat.json` vector's inputs and read the shown result against its `expect`, and run
the playthrough to a matching replay. They find elements by label and role, not by CSS class, so a
restyle does not break them. A first run installs the browser: `npx playwright install chromium`.
[V 2026-11-14, `npm run e2e` locally: 3 specs pass, both servers started and stopped by Playwright]

CI (`.github/workflows/frontend.yml`) builds the server and the WebAssembly core, starts the
server, and runs `npm ci`, the build, and the tests on every change under `frontend/`, `backend/`,
or `ruleset/`. [V 2026-11-14, the
workflow's steps run by hand: 14 specs pass]

The toolchain is Node 24.15 or later (the Angular 22 CLI's minimum; CI pins 24.22.1) and npm
11.21.1 for installs: the npm that ships with Node 24.7 fails to resolve Vitest's optional peers.
npm 11.21.1 keeps install scripts blocked, its default. [V 2026-11-14]

## GitHub Pages

The published app (APP-15) is one static site: the WebAssembly core with the ruleset of the same
commit built in, the Angular app, and a service worker. `.github/workflows/pages.yml` builds it on
a release tag (`v*`) and publishes it with the official Pages actions, pinned by commit; a push to
`main` does not publish, so players see a stable rules version. The data is in the core, not
fetched from GitHub at run time. [V 2026-11-16, `e2e/pages.spec.ts` on the Pages build; the
workflow itself runs only on a tag, so its first real run is the first release]

- **The `pages` build** (`npm run build:pages`): `angular.json` configuration `pages` turns on the
  service worker (`ngsw-config.json`, which prefetches the app, `wasm_exec.js`, and
  `riftweave.wasm`) and the `--base-href /<repo>/` of a project site. The workflow passes the tag as
  `RIFTWEAVE_RULES_VERSION`, which the footer shows; any other build shows `dev`.
- **Offline and installable.** After one visit the service worker serves everything, so the app
  plays with no network; `public/manifest.webmanifest` and its icon make it installable on phones
  and desktops. The service worker is registered only in the `pages` build, so `ng serve` and the
  tests are unchanged.
- **Preview.** `npm run preview:pages` serves `dist/` under `/riftweave-core/` on port 4400 as
  Pages does; the Playwright project `chromium-pages` runs on it, plays with no server, and plays
  again after going offline.

## Running it

| Command | Needs | Serves |
| --- | --- | --- |
| `./scripts/app.sh [--port 4200] [--api-port 8080]` | Go and Node (with Node below 24.15, it runs Node 24.22.1 through `npx`) | `ng serve` at `localhost:4200`, proxying `/v1` and `/openapi.json` to a `riftweave-server` it builds and starts; reloads on a frontend change |
| `./scripts/build-wasm.sh`, then `npm run start:wasm` in `frontend/` | Go and Node | `ng serve` at `localhost:4200` with no server: the core runs in the page as WebAssembly |
| `./scripts/build-wasm.sh`, then `npm run build:pages && npm run preview:pages` in `frontend/` | Go and Node | the Pages build at `localhost:4400/riftweave-core/`, as GitHub Pages serves it, with its service worker |
| `./scripts/app-container.sh [--port 8080] [--build-only]` | docker or podman (`RIFTWEAVE_ENGINE` picks one) | one image with the server, the built app, and the ruleset data behind nginx, at `localhost:8080` |

`app.sh` builds into `cache/` and installs the frontend's packages (npm 11.21.1, `npm ci`) only
when `node_modules` is missing or older than the lockfile. Ctrl-C stops the server and the app.
The image (`container/app.Dockerfile`) is built in three stages, the server (Go), the app (Node),
and nginx, which serves the app and proxies the API on one origin, so the server needs no CORS.
Both bind to localhost only. Image names are fully qualified (`docker.io/library/...`,
`localhost/riftweave-app:local`), since podman does not resolve short names. Rootless podman also
needs subordinate ids for the user in `/etc/subuid` and `/etc/subgid`; the script checks and
prints the fix. [V 2026-11-14: `app.sh`, and `app-container.sh` with docker, each served the app
and the first combat vector's result; with podman, only the check ran, see docs/decisions/APP-21.md]

## The current character

The header's switcher (`rw-profile-switcher`, FE_S25_07) names the profile and its level and picks another; **Play as this character** at the end of creation selects the new one. It renders nothing while no character is saved. What playing as it does is in [sessions.md](sessions.md#playing-as-the-profile).

## Conventions

Every change to `frontend/` follows these (owner, 2026-11-14):

- **Angular 22, standalone components.** No NgModules.
- **Signals first.** State, derived values, inputs, outputs, and two-way bindings are signals
  (`signal`, `computed`, `input`, `output`, `model`). RxJS only where signals do not fit: streams,
  cancellation, debouncing, a Realtime or WebSocket feed.
- **Turns only** (FE_S25_11). A page never shows or sends seconds: every answer or row of the core shown goes through `inTurns` (`src/app/turns.ts`, [turns.md](../../frontend/src/app/turns.md)), which shows `ceil(seconds / seconds_per_turn)`, `instant` for an instant effect. Seconds stay in the core and the data.
- **Numbers as tiles** (FE_S25_09). A page shows a record of named values with `rw-record` (`src/app/ui/record.ts`): its numbers in `rw-stat-grid`, the rest in `rw-key-value-list`. The list alone stays for a record with no numbers and for the creator's own summaries.
- **No stamina** (FE_S25_12). A table plays turns, so no page shows or sends `sp` (stamina): the encounter tracks hp, mp, and ap, and `rw-key-value-list` drops `sp` and `stamina` from any answer or stored actor it shows. The core keeps `sp` in `derived` and in a stored actor.
- **Three files per component.** `name.ts`, `name.html`, `name.css`, joined with `templateUrl` and
  `styleUrl`. No inline `template` or `styles`.
- **The design guide's look, in our own CSS** (FE_S22_02). No CSS framework, package, CDN, or
  script; the two fonts are bundled from `@fontsource`, so the app works offline. `src/styles.css` holds
  the design guide's tokens (docs/design/README.md#tokens: colors, the nine colors and five phases,
  type, spacing, radius) and the few shared classes
  (`.btn`, `.btn-primary`, `.btn-outline`, `.form-control`, `.card`, `.alert`, `.table`, `.nav`); a
  component's own layout is in its own `.css`.
- **The design guide** (owner, 2026-11-23): colors, fonts, components, and layouts follow
  [docs/design/](../design/README.md), from the owner's mockups; their Tailwind is rewritten as plain CSS.
- **Small reusable components, built up.** Fields, cards, alerts, and lists live in `src/app/ui/`
  and take their values as signal inputs and models; a screen is a composition of them. Add a new
  `ui/` component when a second screen needs the same piece, rather than repeating markup.
- **Tests.** Unit and API specs run on Vitest (`npm test`, through `@angular/build:unit-test`),
  beside what they test (`name.spec.ts`; `app.spec.ts` covers the ui components and the screens).
  End-to-end tests run on Playwright (`npm run e2e`,
  `e2e/*.spec.ts`): a real browser on the built app, the app's proxy, and a real server.
- **Generate, then fill in** (owner, 2026-11-15). Components, services, pipes, directives, and
  guards are made with the Angular CLI, not written from scratch: from `frontend/`, run
  `npx ng generate component ui/<name> --flat` for a shared component (it writes `<name>.ts`,
  `.html`, and `.css`, standalone, beside the others in `ui/`), `npx ng generate component <name>`
  for a screen, `npx ng generate service <name> --skip-tests` for a service, and likewise
  `pipe`, `directive`, and `guard`. Then rename the selector to the `rw-` prefix and fill the files
  in. Keep a generated `*.spec.ts` only when it holds a real spec; the shared specs live in
  `app.spec.ts`. The CLI needs Node 24.15 or later.
- **Layout.** `src/app/api.ts` is the API and its `API` token, `src/app/context.ts` the app context,
  `src/app/ui/` the shared components, and each screen its three files in `src/app/` (`sheet`,
  `attack`, `playthrough`). [A]
- **Icons** (owner, 2026-11-22): Font Awesome's free solid set through `fa-icon`
  (`@fortawesome/angular-fontawesome`), and its free brands set for the GitHub link (FE_S08_17),
  drawn as inline SVG; flags from `flag-icons`, copied into the
  build only for the languages offered (`flags/<code>.svg`). Both work offline. A control that shows
  only an icon has an `aria-label`.
- **Behavior is explained beside the code, not inside functions** (owner, 2026-12-29). A function
  body carries no comment: what it does there, why, and the links to upstream docs go in a sibling
  Markdown file of the same name (`i18n.ts` and `i18n.md`), with a `Modified:` line, and the `.ts`
  file starts with a pointer line (`// See i18n.md.`). Docstrings (`/** */`) and comments outside
  functions stay in the code, and so does a comment a tool reads (`@vite-ignore`). A spec
  (`*.spec.ts`) keeps its comments and has no sibling; generated files are left alone.
  `npm run check:docs` checks all of `src/`, and CI runs it (FE_S00_08).

### Modules load on demand

Owner request, 2026-12-09 (FE_S22_11). A module's screen parts and words live in `frontend/src/app/modules/<id>/`, and a page shows them through `*rwIfModule` ([if-module.md](../../frontend/src/app/ui/if-module.md)); nothing of a module is fetched while it is off. Its components sit inside `@defer`, so the compiler puts them in a chunk of their own (the combat-support phase block), and its words are a `words.ts` that a page fetches with the module's `load<Id>Words(i18n)` once the module is on (`I18n.registerLate`, which redraws the templates). A page keeps no word of a module in its own locale folder. Wuxing is the first: the phase block, the phase filter and column of the bestiary, and the `wuxing` area. `npm run check:chunks` after `ng build` fails when a module's marker word is in the main bundle; the Playwright servers run with `--no-hmr`, because the dev server's hot reload loads deferred blocks at once. A monster's `phase` stays in the data and in a row's detail: only the presentation is gated. [A]

### Panels of one size

Owner request, 2026-12-09 (FE_S22_10). Cards that sit side by side are one size, from the grid, not from each page. `rw-panel-grid` fills equal columns (`--panel-width`, at most `--panel-columns` a row, one column under 768px) with rows `--panel-height` tall; a card with more content scrolls inside its cell, and one marked `data-tall` (the spellbook) spans two rows. A creation step's choice list (`rw-choice-list`) gives every row `--choice-height`, the card fills it and clamps a long description to four lines, and the "more" link sits in its own line under the card. The three sizes are tokens in `styles.css`; no page sets a size of its own. [A]

## The app context

`AppContext` (`src/app/context.ts`, generated with `ng generate service context`) is the one place a
screen reads the viewer's settings, as signals: `theme` (`light`, `dark`, or `system`) and `locale`
(an i18next language code, [Languages](#languages)). The mode starts from the saved choice, else the
system's mode (`prefers-color-scheme`), and the language from the saved one, else the browser's;
each is saved each change in `localStorage`, a per-viewer convenience; every
read and write is guarded, so a blocked storage still renders, in the system's mode. No component
reads `localStorage` or `matchMedia` itself. [V 2026-11-16, `app.spec.ts` and `e2e/app.spec.ts`
over both transports]

The mode is `data-theme` on `<html>`: `light` or `dark` when chosen, and absent for `system`.
`styles.css` keeps one set of tokens; the dark ones apply under `:root[data-theme="dark"]`, and
under `prefers-color-scheme: dark` only when no light mode is chosen
(`:root:not([data-theme="light"])`). `rw-theme-toggle` (`src/app/ui/theme-toggle`) in the header
cycles light, dark, and the system's mode, and its `aria-label` names the mode it switches to.

Settings: `exportSettings()` and `importSettings()` trade the settings file with the human CLI
([settings.md](settings.md), APP-25).

## Languages

The app's own text is in English, German, and Spanish (FE_S11_01). [V 2026-11-21, `i18n.spec.ts`
and `e2e/app.spec.ts` over both transports]

- **One source.** `AppContext.locale` holds the language. `I18n` (`src/app/i18n.ts`) is one
  [i18next](https://www.i18next.com) instance (26.7.2, no Angular wrapper) that follows it, and
  sets `<html lang>`. A code the app does not offer shows English.
- **Start language:** the saved one, else the browser's (`navigator.language`, `de-DE` names `de`)
  if it is offered, else English. The choice is saved like the mode and survives a reload.
- **Files: one folder per area, one file per language** (FE_S11_08). An area is the first part of
  a key (`bestiary.title` is the `bestiary` area), and its folder holds `en.json` (the source),
  `de.json`, and `es.json`, each with that area's keys without the area's name. All are bundled
  with the app, so a static build needs no fetch; a key missing from a language falls back to
  English. A menu entry's key is `menu.<key of backend/contract/menu.json>`.
  - **Shared areas** (`abbr`, `app`, `color`, `count`, `language`, `menu`, `modules`, `nav`, `network`,
    `screen`, `settings`, `theme`) live in `backend/contract/locales/<area>/`, beside `menu.json`, and
    `i18n.ts` loads them. The Go core reads the same files (`backend/internal/i18n`: `Translate(language,
    key, values)`, English as the fallback, a plural as `<key>_one` and `<key>_other`), so the
    frontend, the CLI's printouts, and the PDF exports say the same words. The shared cases are
    `ruleset/tests/i18n/vectors.json`, run by `go test` and, from FE_S11_06, by Vitest. The agent
    CLI's JSON and the MCP results are the command contract and stay English.
  - **A page's own area** lives with the page: `frontend/src/app/<page>/locales/` for a page in a
    folder (`bestiary`, `encounter`), `frontend/src/locales/<area>/` for a screen that is one file
    (`attack.ts`). The page registers it in its constructor,
    `inject(I18n).register('bestiary', { en, de, es })`, so a new page adds its folder and its
    component, and touches no shared locale file or import list.
- **In a template:** `{{ 'menu.back' | t }}`, or `'app.rules' | t: { version: v }` for a key with
  `{{version}}` in it. The `t` pipe (`src/app/translate-pipe.ts`) is not pure, and the language
  signal it reads re-renders the view, so a switch changes every string without a reload. In code,
  `I18n.translate(key, values)` inside a `computed` does the same.
- **Messages a screen sets** (a notice, an error) are a `Said`, `{ key, values }` (`i18n.ts`), and
  the template shows it with `said | t`, so a message already on screen follows a switch too.
  Words from the core or a store (a refusal's reason) go in as a value, as they came (FE_S11_04).
- **Abbreviations** of the game (`str`, `LCK`, `HP`, `d100`) are keys under `abbr.*`, the same in
  every language today, so a language may keep or change them. A command or a file name shown as
  code (`riftweave export`, `.riftweave.json`) is a named constant, not a word.
- **Page titles.** A route's `title` is a key, shown by `TranslatedTitle` in the viewer's language.
- **The select.** `rw-language-select` (`src/app/ui/language-select`) in the header lists the
  languages by their own names (English, Deutsch, Español), from `LANGUAGES` in `context.ts`.
- **Not translated:** ruleset content (spell, perk, and monster labels and descriptions) is data
  and shows as the data writes it; localizing content is its own issue. Numbers show as the core
  returns them. The settings file's rule messages are the Go CLI's words, shared with it
  ([settings.md](settings.md)). [A]
- **Checked by tests.** `i18n.spec.ts` fails when a locale file sits at the top of
  `src/locales/` or `backend/contract/locales/`, when a locale folder lacks a language or a language's keys differ from
  `en.json`'s, when a file reads an area that is neither shared nor registered by its page, when a
  menu entry has no key, and when a
  template shows a literal word or a written-out `label`, `title`, `message`, `placeholder`,
  `aria-label`, or `alt`. The game's name is the one word allowed. Every template is checked;
  `PENDING` is empty since FE_S11_04. [V 2026-11-27]

**Who reviews a language** (owner decision, 2026-11-15): the owner reviews German and Spanish. Any
contributor may add a language, or change one other than those two, in a pull request that adds
its file in every locale folder and its entry in `LANGUAGES`; the missing-key test checks it.

## Not covered

Styling past a readable layout, sharing saves between devices (APP-17 rooms, APP-30 files), and the human CLI's level-up flow.
The app reads the session JSON the server returns and keeps it in memory only. [A]

## Play pages and the profile

The character sheet, the spellbook, and the attack form start from the current character ([sessions.md](sessions.md#playing-as-the-profile), `frontend/src/app/play.md`).
