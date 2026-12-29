# Review: frontend/ (Angular app: src/app, src/api, e2e, locales, scripts)

Modified: 2026-12-23

- Reviewer: Fable, session 2026-12-16
- Baseline: f3d7993e40a6881cecff6a03e73462ed884db4ae (origin/development)
- Status: in progress
- Sessions: 1

## Coverage

What was vetted. **A directory name alone means every file under it, at every depth, was vetted.**
List a file only when its directory was vetted in part. Never list both a dir and its files.

| Path | State | Session | Notes |
| --- | --- | --- | --- |
| `frontend/src/app/api.ts` | vetted | 1 | |
| `frontend/src/app/app.ts` | vetted | 1 | `app.html`, `app.css` not read |
| `frontend/src/app/app.routes.ts` | vetted | 1 | |
| `frontend/src/app/storage.ts` | vetted | 1 | |
| `frontend/src/app/saves.ts` | vetted | 1 | |
| `frontend/src/app/characters.ts` | vetted | 1 | |
| `frontend/src/app/files.ts` | vetted | 1 | |
| `frontend/src/app/portrait.ts` | vetted | 1 | |
| `frontend/src/app/file-import.ts`, `file-import.html` | vetted | 1 | |
| `frontend/src/app/context.ts` | vetted | 1 | |
| `frontend/src/app/i18n.ts` | vetted | 1 | |
| `frontend/src/app/unsaved-work-guard.ts` | vetted | 1 | |
| `frontend/src/app/wasm.ts` | vetted | 1 | |
| `frontend/src/app/character-list.ts`, `character-list.html` | vetted | 1 | `.css` not read |
| `frontend/src/app/roster.ts` | vetted | 1 | |
| `frontend/src/app/saved-games.ts`, `saved-games.html` | vetted | 1 | |
| `frontend/src/app/sheet.ts`, `sheet.html` | vetted | 1 | |
| `frontend/src/app/playthrough.ts`, `playthrough.html` | vetted | 1 | |
| `frontend/src/app/attack.ts`, `attack.html` | vetted | 1 | |
| `frontend/src/app/resolution.ts` | vetted | 1 | |
| `frontend/src/app/turns.ts` | vetted | 1 | |
| `frontend/src/app/` (rest) | not started | — | action-menu, character-page, settings-screens, settings-file, spells, dev-console*, logger, environment, translate-pipe, every spec |
| `frontend/src/app/play-sheet/` | partial | 1 | `play-sheet.ts`, `play-sheet.html`, `condition-name.ts` vetted; spellbook*, templates-panel, conditions-panel, changes, locales pending |
| `frontend/src/app/creation/` | partial | 1 | `creation.ts`, `creation.html`, `flow.ts`, `options.ts` vetted; choice-list, css, locales, spec pending |
| `frontend/src/app/encounter/` | partial | 1 | `encounter.ts` vetted; `encounter.html`, locales pending |
| `frontend/src/app/ui/` | partial | 1 | `number-field`, `select-field`, `text-field`, `alert` (.ts/.html), `key-value-list.ts`, `record.ts/.html`, `stat-grid.ts/.html`, `numbers.pipe.ts`, `data-table.ts`, `if-module.ts`, `panel-grid.ts`; templates of `pool-bar`, `point-stepper`, `step-progress` vetted; the rest pending |
| `frontend/src/app/combat-support/` | partial | 1 | `support.ts` vetted |
| `frontend/src/app/gm-world/` | partial | 1 | `hazard-block.ts` vetted |
| `frontend/src/app/modules/wuxing/` | partial | 1 | `load-words.ts` vetted |
| `frontend/src/app/bestiary/` | not started | — | |
| `frontend/src/app/compendium/` | not started | — | |
| `frontend/src/app/items/` | not started | — | only the `columns` line read for a nit |
| `frontend/src/app/attack-panels/` | not started | — | |
| `frontend/src/locales/` | not started | — | per-area en/de/es files have equal line counts [A] |
| `frontend/src/environments/` | not started | — | |
| `frontend/src/api/openapi.d.ts` | skipped | — | generated (`npm run generate`) |
| `frontend/e2e/` | not started | — | |
| `frontend/scripts/` | not started | — | |
| `frontend/` config (`angular.json`, `ngsw-config.json`, `playwright.config.ts`, `proxy.conf.json`, tsconfig) | not started | — | lock file skipped |

## Findings

### Open

#### R-001 [high] Character import trusts the file's `character` sync block; a malformed one is stored and reported as "storage unavailable"
- Where: `frontend/src/app/characters.ts:442`, `:464`, `:470`; `frontend/src/app/files.ts:78-81`
- What: `parseFile` checks only `riftweave`, `rules_version`, `modules` (is an array), and that `data` exists. `Characters.import` then casts `file.character` to `CharacterSync` and `file.modules` to `FileModule[]` without checking a single field. Only `file.data` goes to the core (`checkActor`). A file whose `character.name` is not a string, whose `character.id` is missing, or whose `revision` is not a number goes straight on: `revision` NaN makes `Math.sign(NaN) + 1` NaN, which falls into the `default` (divergence) branch; a missing `id` or non-string `name` makes `summaryOf` (`name.toLowerCase()`, line 146) or the keyPath `character.id` throw inside the write transaction. `withMemory` (storage.ts:133-136) catches that, keeps the bad record in memory, and reports it as `STORAGE_FAILURE.Unavailable` (failureOf maps a TypeError/DataError to unavailable). The next `load()` then sorts with `a.character.name.localeCompare` (line 395) and throws for every later action on the page. `modules` entries are not checked either: `makeFile` (files.ts:61) calls `a.id.localeCompare` on them at export.
- Why it matters: a hand-edited or foreign file can poison the in-memory list and break the character page until reload, and the person is told their browser storage is unavailable, which is false. The portrait is not checked either (`media_type`, the 256 KiB cap from portrait.ts:134), so a file can carry an arbitrarily large `data` string into IndexedDB.
- Evidence: [V] read `characters.ts:438-492`, `files.ts:66-82`, `storage.ts:8-21,127-137`, `summaryOf` at `characters.ts:143-151`.
- Suggestion: validate the `character` block (id non-empty string, name string, revision positive integer, changed_by in AUTHOR, changed_at string, portrait media_type in the three types and data length at most PORTRAIT_MAX_DATA) and each `modules` entry in `parseFile` or at the top of `import`, and refuse the file with a message before any write. Or send the whole envelope through the core if it can check `file.json`.

#### R-002 [medium] The character store's memory fallback covers only `all`/`put`/`remove`; `get`, profile, and draft go straight to IndexedDB
- Where: `frontend/src/app/characters.ts:360-380`
- What: the token returns `{ ...indexed, ...memory, summaries }`. `withMemory` supplies only `all`, `put`, `remove`, so `get`, `profile`, `select`, `unselect`, `draft`, and `saveDraft` are the raw IndexedDB calls. A character whose `put` failed (kept in memory) is listed by `all()` but `get(id)` does not find it; a character whose `remove` failed is hidden by `all()` but still returned by `get(id)` (the character page reads one by id). When the database cannot be opened, `Characters.load()` calls `store.profile()` (line 396), which throws, so the whole load fails even though `all()` answered from memory.
- Why it matters: the FE_S27_02 promise "keeps working from memory" holds for the list only; opening a character, selecting a profile, and the creation draft fail outright, and `load()` (called after every write) rejects, so every action on the character list shows an error once storage is gone.
- Evidence: [V] read `storage.ts:111-149` (withMemory's three methods) and `characters.ts:362-379`, `394-397`.
- Suggestion: wrap `get` with the same kept/removed sets (as `withMemorySaves.get` does in saves.ts:450-458), and make `profile`/`draft` fall back to an in-memory value with a report instead of throwing.

#### R-003 [medium] The character list reads full actors, not the summaries store the docs describe; `summaries` has no caller
- Where: `frontend/src/app/character-list.ts:86`, `frontend/src/app/characters.ts:394-396`, `frontend/src/app/roster.ts:43-46`
- What: `docs/backend/files.md:184` says "The list is read from summaries, not actors (FE_S27_04)". The page computes `rosterRows(this.characters.list(), ...)`, and `list` is `store.all()`: every full `SavedCharacter` including actors and portraits (up to 256 KiB each). `CharacterStore.summaries` is written on every put and built in the v2 upgrade, but nothing outside the store calls it (grep for `summaries(` finds only `characters.ts`). `load()` (and therefore `store.all()`) also runs after every select, export, duplicate, portrait, and import.
- Why it matters: the indexed reads the v2 upgrade paid for are dead code, the cost of the list grows with every portrait, and the docs claim a behaviour the code does not have. The two orders also disagree: `querySummaries` sorts level ascending (`bySort`), `rosterRows` level descending (`roster.ts:26`).
- Evidence: [V] grep `summaries(\|\.profile()` over `src/app` (non-spec), read the files above.
- Suggestion: either drive the roster from `summaries(query)` (and load one full character only when a card opens), or correct `files.md`/`characters.md` to say the list still reads actors. Pick one level order.

#### R-004 [medium] Character list effect re-derives every in-flight character each time one result lands (quadratic API calls)
- Where: `frontend/src/app/character-list.ts:98-102`, `105-113`
- What: the effect reads both `characters.list()` and `derived()`, and calls `derive(saved)` for every character whose stored revision differs from the derived one. `derive` writes `derived` only when its answer arrives. With N characters, the first run starts N calls; each answer updates `derived`, the effect reruns, and every character still in flight is started again. A character whose `derived` call fails is retried on every later `derived` or `list` change, each failure overwriting `error`.
- Why it matters: about N²/2 core calls on opening the page (on the synchronous WebAssembly core this blocks the main thread each time), and a persistent failure turns into a loop of repeated failing calls and error flicker.
- Evidence: [V] read the effect and `derive`; no in-flight set exists in the class.
- Suggestion: keep a set of ids (or id@revision) in flight and skip them in the effect; or use `untracked(() => this.derived())` and mark the revision as pending before the call.

#### R-005 [medium] Import page: errors after the check are unhandled; the pending module prompt is cleared before the write
- Where: `frontend/src/app/file-import.ts:85-92` (`pick`), `:121-135` (`apply`), `:113-117` (`enable`), `:134-138` (`acceptLoss`)
- What: `read` wraps only `check` in try/catch. `apply` calls `api.startSession(...)` and `saves.begin(...)` with no catch, and is reached from `read`, `enable`, and `acceptLoss`, all bound to `(click)`/`(change)` in the template, so a rejection is an unhandled promise rejection and the page shows nothing. `apply` sets `pending` to null first, so after a failed "Enable and import" the buttons are gone and the person cannot retry. `pick` awaits `picked.text()` outside any catch as well. `enable` toggles the modules in the settings before the import that may then fail, leaving modules enabled for an import that did not happen.
- Why it matters: a failed import (core refusal at session start, storage failure inside begin's load) is silent; the person believes it worked or does not know why it did not.
- Evidence: [V] read the whole of `file-import.ts` and `file-import.html`.
- Suggestion: one try/catch around `apply` that sets `error` with `failed(name, ...)`, clear `pending` only on success, and read the file text inside the same guard.

#### R-006 [medium] Character list: export and file reading are outside the error guard
- Where: `frontend/src/app/character-list.ts:193-205`
- What: `exportFile` calls `this.characters.export` (which runs `load()` and `find`, which throws for a missing id) without `run`, and `pick` awaits `file.text()` before `read` enters `run`. Both are template handlers.
- Why it matters: an export of a character deleted in another tab, or a file that cannot be read, rejects unhandled and the page shows no error, unlike every other action on the page.
- Evidence: [V] read lines 193-205 and `run` at 269-279.
- Suggestion: route both through `run(..., saved.character.name / file.name)`.

#### R-007 [medium] The app waits for the WebAssembly core even when the network setting is `server`; a Go start-up crash hangs on "starting"
- Where: `frontend/src/app/api.ts:185-195`, `frontend/src/app/app.ts:28-39`, `frontend/src/app/wasm.ts:63-80`
- What: `switchableTransport` sets `ready: local.ready`. In a static build `local` is the WebAssembly core, so a person who chose `server` (for example because the core does not start on their device) still waits for the core, and if the core fails `App` shows `failed` although every call would go to the server. In `startCore`, `go.run(instance)` is voided and only `riftweaveReady` settles `opened`; if the Go program panics or exits before it calls `riftweaveReady`, `opened` never settles and the shell stays in `starting` with no message. `fetch('riftweave.wasm')` is not checked for `ok`, so a 404 surfaces as a streaming-compile MIME error instead of "the core was not found".
- Why it matters: the network setting cannot rescue a device where the core does not start, and a crash during start-up gives the person an endless spinner.
- Evidence: [V] read the three files; `ready.then(...)` in app.ts is the only path to `ready`/`failed`.
- Suggestion: make `ready` depend on the mode at start (resolve at once when `server` with a URL), and race `opened` against `go.run(instance).then(() => { throw new Error('the core exited during start-up') })`; check `response.ok` before instantiating.

#### R-008 [medium] Every autosave reads the whole save back twice
- Where: `frontend/src/app/saves.ts:622-626` (`write`), `:526-531` (`load`)
- What: `record()` (one call per session step) runs `write`, which does `store.put`, then `load()` (list all headers, then `store.get(latest.id)`, a full read of every step of the latest save), then `store.get(record.id)` again. The latest save is the one just written, so each step reads all its steps twice. FE_S27_03 split the log into one record per step so a step costs one append (`writeSave` writes only the new rows), but the reads after it are O(log length).
- Why it matters: a long session gets slower step by step (O(n) per step, O(n²) over the session), on the path the docs say must finish "before the next step runs".
- Evidence: [V] read `Saves.load`, `write`, `record`, and `indexedDbStore.get`/`list`.
- Suggestion: after a successful put, set `current` to the record that was written (it is the full record already) and refresh only the header list; do not re-read the steps.

#### R-009 [low] Project rule: explanations live in code comments, and many `.ts` files have no sibling `.md`
- Where: `frontend/src/app/` — for example `api.ts`, `app.ts`, `app.routes.ts`, `context.ts`, `files.ts`, `file-import.ts`, `character-list.ts`, `wasm.ts`, `saved-games.ts`, `sheet.ts`, `attack.ts`, `playthrough.ts`, `resolution.ts`, `settings-screens.ts`, `settings-file.ts`, `logger.ts`, `dev-console.ts`, `attack-panels/*.ts`, `combat-support/{overwatch,share,stance,summons}-block.ts`, `combat-support/support.ts`, `creation/{choice-list,flow,options}.ts`, `gm-world/{hazard,loot,trade}-block.ts`, `gm-world/roster.ts`, `play-sheet/{changes,condition-name}.ts`, `ui/{alert,card,key-value-list,menu-grid,number-field,select-field,text-field}.ts`, `modules/wuxing/{load-words,phase-block,words}.ts` (48 files)
- What: AGENTS.md (Frontend): "Explanations go in a sibling `.md` beside each `.ts` file, not in code comments; the file keeps one pointer line." These files have no sibling `.md`, and several open with multi-line explanations (`api.ts:1-4`, `app.ts:1-2`, `context.ts:1-4`, `files.ts:1-4`, `wasm.ts:1-3`, `file-import.ts:1-3`, `character-list.ts:1-3`, `saves.ts:1-5` although `saves.md` is cited). `condition-name.ts` points at `conditions-panel.md`, and `load-words.ts` at `phase-badge.md`, which is acceptable only if those files cover them.
- Why it matters: the rule exists so the docs are findable and the code stays short; half the app does not follow it.
- Evidence: [V] a loop over every non-spec `.ts` under `src/app` checking for `<name>.md`.
- Suggestion: a docs-only issue that moves the header comments into sibling `.md` files.

#### R-010 [low] Project rule: three files per component broken by `FileImport`, `Record`, and `PanelGrid`
- Where: `frontend/src/app/file-import.ts:29-33` (no `styleUrl`, no `file-import.css`), `frontend/src/app/ui/record.ts` (no `styleUrl`), `frontend/src/app/ui/panel-grid.ts:4` (`template: '<ng-content />'` inline)
- What: docs/backend/frontend.md#conventions: "Three files per component. `name.ts`, `name.html`, `name.css`, joined with `templateUrl` and `styleUrl`. No inline `template` or `styles`."
- Why it matters: rule drift; `file-import.html` uses `.note` and `.actions` classes it has no stylesheet for, so it depends on another component's CSS leaking or on globals.
- Evidence: [V] grep for `@Component` without `styleUrl` and for `template:`.
- Suggestion: add the missing `.css`/`.html` files.

#### R-011 [low] Project rule: meaningful strings compared as literals instead of `as const` objects
- Where: `frontend/src/app/app.ts:24` (`'starting' | 'ready' | 'failed'`); `frontend/src/app/context.ts:8-9,72-73,83,95,125-126` (`Theme` union, `'system'`, `'local' | 'server' | 'room'`); `frontend/src/app/api.ts:191` (`mode !== 'server'`); `frontend/src/app/file-import.ts:122-134,151-161` (`case 'character'`, `'session'`, `'spell'`, `kind: 'spell'`); `frontend/src/app/files.ts:8` (`FILE_KINDS` a tuple, no named members); `frontend/src/app/saves.ts:613` (`'replayed' | 'saved'`)
- What: AGENTS.md "A string that means something to the code is a named constant ... TypeScript: an `as const` object with its type derived from it". These are states, modes, and kinds compared or switched on as bare literals.
- Why it matters: the rule's own reason (one name, checked by the compiler, renamed in one place); `characters.ts:25` already shows the inconsistency with `const CHARACTER: FileKind = 'character'`.
- Evidence: [V] read each line.
- Suggestion: `APP_STATE`, `THEME`, `NETWORK_MODE`, `FILE_KIND` objects.

#### R-012 [low] i18n: English messages from code reach the page inside translated wrappers
- Where: `frontend/src/app/files.ts:71,73,76,79,111,116`; `frontend/src/app/characters.ts:424,441,443,456,477,489`; `frontend/src/app/saves.ts:573,595,598`; `frontend/src/app/context.ts:126`; `frontend/src/app/file-import.ts:166` (`the spell does not check: ...`); `frontend/src/app/character-list.ts:178` (skill keys shown as `key.replaceAll('_', ' ')`)
- What: refusals, notes, and warnings are built as English strings and shown through `import.failed`/`characters.failed`/`characters.as_is` as the `reason` or text, so a German or Spanish page shows an English sentence inside a translated one. `'Unnamed character'` is stored as a character's name.
- Why it matters: i18n gap on every error path of import and the character list. Some are deliberately the CLI's words (files.ts:1-4), but the page translates the same alert for missing modules (`file-import.ts:57-63`) while `Characters.import` throws the English one.
- Evidence: [V] read the cited lines.
- Suggestion: return `Said` keys (with values) from these paths, as file-import's `alert` already does, and keep the CLI wording only in `en`.

#### R-013 [high] `Saves.record` writes into whatever save is current when the step returns, not the save the step came from
- Where: `frontend/src/app/saves.ts:549-555`; callers `frontend/src/app/playthrough.ts:36-57`, `frontend/src/app/play-sheet/play-sheet.ts:176-189`, `encounter/encounter.ts:203,254`, `bestiary/bestiary.ts:201,218`, `play-sheet/spellbook-page.ts:153`
- What: `record(session)` takes no save id; it spreads `this.current()` at the moment it runs and writes the given session under that id. Callers read the session, `await api.step(...)`, then call `record`. If `current` changed in between, the step's session is written over another save. Concrete paths: (1) Playthrough `run()` loops over every vector with awaits and is not cancelled when the page is left; the person opens Saved games and clicks Resume on save B (`saves.resume` sets `current` to B), and the next loop iteration writes the playthrough's session into B, replacing B's log (writeSave deletes B's steps past the shorter log, saves.ts:316-325). (2) Playthrough's button is never disabled, so a second click starts a second run whose `begin` switches `current`; the first run's remaining steps then overwrite the second save. (3) Any page whose step is in flight while another tab or page resumes a different save.
- Why it matters: silent, permanent loss of a saved game's log, the one thing the save layer exists to keep.
- Evidence: [V] read `Saves.record`, `resume`, `write`, `writeSave`, and `Playthrough.run` (no busy flag, no destroy check); grep for `saves.record` callers.
- Suggestion: make `record(id, session)` (or return the id from the step's start and pass it back) and refuse when the id is not `current`; disable Playthrough's button while it runs and stop the loop on destroy (`DestroyRef`).

#### R-014 [high] Saved games: Delete removes a save and all its steps with one click, no confirmation
- Where: `frontend/src/app/saved-games.html:122` (`(click)="saves.remove(record.id)"`), `frontend/src/app/saves.ts:564-567`, `:406-417`
- What: the Delete button calls `Saves.remove` directly. `indexedDbStore.remove` deletes the header and every step row. There is no confirm, no undo, and the button sits next to Resume/Download/Export in the same row of small outline buttons. The character list asks before a delete (`character-list.ts:141-149`, `confirming`), so the app has the pattern.
- Why it matters: a mis-click loses a whole campaign log; the backup reminder suggests many saves have no backup.
- Evidence: [V] read the template, `Saves.remove`, and the store's `remove`.
- Suggestion: the same two-step confirm as the character list.

#### R-015 [medium] Saved games: every row action is an unhandled promise; failures are silent
- Where: `frontend/src/app/saved-games.html:119-122`, `:143-145`; `frontend/src/app/saved-games.ts:45-60`, `80-86`
- What: `saves.resume`, `download`, `exportFile`, `saves.remove`, and `keep` are bound to `(click)` without try/catch; only `read` sets `error`. `backup()` and `session()` throw `no save <id>` when the save is gone (deleted in another tab), and `keep` can reject from `begin`.
- Why it matters: a failed backup download looks like nothing happened, and `last_backup` may or may not have been stamped (it is written before the file is offered, saves.ts:584, so a failure in the download step still marks the save as backed up).
- Evidence: [V] read both files and `Saves.backup`.
- Suggestion: one `run` helper like the character list's; stamp `last_backup` only after the download was built. `download` here also repeats `files.ts:download` line for line.

#### R-016 [medium] Quick sheet: the Level field is ignored when the character is created
- Where: `frontend/src/app/sheet.ts:216-222`, `frontend/src/app/api.ts:235-238`
- What: `create()` calls `api.newCharacter(this.attributes())`, which always makes a level-1 stored actor; `this.level()` is used only by `compute()`. After create, `kept` records the level as saved, so the unsaved-work guard says nothing is lost.
- Why it matters: a person who sets level 5, sees level-5 derived stats, and clicks Create gets a level-1 character with no warning.
- Evidence: [V] read both functions; `newCharacter` is documented "A new stored actor at level 1".
- Suggestion: either hide/disable Level for create (it is a preview input), or level the actor up through the core before starting the session. The save name `Character ${new Date().toLocaleString()}` is also hard-coded English.

#### R-017 [medium] Play sheet: pool maxima are read only when the save id changes, so they go stale after a step
- Where: `frontend/src/app/play-sheet/play-sheet.ts:116-121`, `137-141`, `176-189`
- What: the effect tracks only `this.save()?.id` and calls `readMaxima` from `untracked`. A step that changes a maximum (taking or dropping a template, a condition that lowers max HP, a level-up) leaves `maxima` at the old value; `play()` does not refresh it. On first render `start()` and the effect both call `readMaxima`, two identical core calls.
- Why it matters: the pool bars show wrong maxima (for example HP 34/30) until the page is reopened.
- Evidence: [V] read the effect, `start`, `readMaxima`, and `play`.
- Suggestion: call `readMaxima()` after `saves.record` in `play`, or key the effect on the session's log length.

#### R-018 [low] Creation: a `matchMedia` listener is added per visit and never removed; Finish has no busy guard
- Where: `frontend/src/app/creation/creation.ts:106`, `210-218`, `201-208`
- What: the constructor adds a `change` listener to a fresh `MediaQueryList` and never removes it, so every visit to creation leaves a listener holding a destroyed component. `finish()` has no busy flag: a double click runs `creation finish` and `characters.create` twice and saves two characters. `discard()` chains `saveDraft(undefined)` onto `this.saved` without a catch, so a storage failure rejects `discard` unhandled.
- Why it matters: small leak; duplicate characters on a double click.
- Evidence: [V] read the lines.
- Suggestion: remove the listener through `DestroyRef.onDestroy`; a `busy` signal that disables Finish; catch in `discard` as `keep` does.

#### R-019 [medium] `rw-record` shows top-level numbers without `inTurns`, so a seconds field becomes a tile in seconds
- Where: `frontend/src/app/ui/record.ts:11`, `frontend/src/app/ui/record.html:1-6`, `frontend/src/app/ui/stat-grid.ts`
- What: `RecordView.shown` applies only `withoutStamina`. Numbers go to `rw-stat-grid` (no `inTurns`); only the non-number rest goes to `rw-key-value-list`, which applies `inTurns`. A top-level numeric `duration` or `seconds_left` is therefore shown as seconds. Callers that pass a raw core answer: `sheet.html:15`, `attack.html:28`, `character-page.html:23`, every combat-support block (`overwatch`, `stance`, `summons`, `share`), every gm-world block (`trade`, `hazard`, `loot`), `modules/wuxing/phase-block.html:11`, `attack-panels/{ap-budget,ammunition}.html`, `ui/cost-card.html:2`. Only play-sheet, spellbook-page, bestiary, compendium, and items call `inTurns` first.
- Why it matters: breaks the "Turns only" convention (docs/backend/frontend.md#conventions, FE_S25_11): "every answer or row of the core shown goes through `inTurns`". Which of these answers carry a top-level `duration` today is [A] (stance and overwatch answers are the likely ones); the gap is in the shared component, so any future answer with one will show seconds.
- Evidence: [V] read `record.ts`, `record.html`, `stat-grid.ts`, `key-value-list.ts:18`, `turns.ts:23-35`, and grep for `inTurns` and `rw-record`.
- Suggestion: `shown = computed(() => withoutStamina(inTurns(this.entries())))` in `RecordView`, so the rule lives in the one place every record passes.

#### R-020 [low] Encounter tracker keeps combatants only in component signals; leaving the page loses the fight setup
- Where: `frontend/src/app/encounter/encounter.ts:83-95`, `206-208`, `243-245`; `frontend/src/app/app.routes.ts:93` (no `canDeactivate`)
- What: combatants, their edited HP/MP/AP, surprise flags, and the started fight (when no save is in play) are signals on the component. Navigating away (for example to the bestiary to look a monster up) destroys them; the route has no unsaved-work guard, unlike quick sheet. Only the encounter steps of a game in play are in the session; the GM's HP edits are not. The roll-off retry also decides a tie by `this.error().includes(TIE_REFUSAL)` (line 221), a substring of the core's English refusal text, which breaks silently if the core rewords it.
- Why it matters: a GM mid-fight loses the table's state with one click on the nav bar.
- Evidence: [V] read the component.
- Suggestion: keep the tracker in a root service (or a draft record like creation's), or add the guard; have the core return a refusal code for the tie.

### Dismissed / no action

- `saves.ts` `writeSave` awaiting requests inside a transaction: each `await request(...)` resumes in the success event's microtask, so the transaction stays active; the readwrite transactions over both stores serialise concurrent `record()` calls. Sound.
- `upgradeSaves` / `upgradeCharacters`: one `switch` case per version, cursor work in the upgrade's own transaction. Sound.
- `withMemorySaves`: `list`, `get`, `put`, `remove` all cover kept and removed ids. Sound (contrast R-002).

### Nits

- `frontend/src/app/saves.ts:213-216` `rollD100` uses `value % 100` on a 32-bit value: a bias of 1 in about 43 million toward 1-96; harmless, but rejection sampling is two lines.
- `frontend/src/app/saves.ts:205-210` `needsBackup` returns false for an unparseable `last_backup` (NaN comparison), so a corrupt date never reminds.
- `frontend/src/app/i18n.ts:106-108` `translateOr` reads the `late` signal only when the key exists, so a computed that fell back before `registerLate` does not recompute when the words arrive.
- `frontend/src/app/ui/number-field.ts:12` an emptied number input sets the model to `Number('') === 0`, and `min`/`max` are only HTML hints, so attributes can be sent as 0 or 99.
- `frontend/src/app/ui/data-table.ts:77` booleans show as English `yes`/`no` in every language.
- `frontend/src/app/ui/data-table.ts:166-167` sort and filter reset whenever `columns` changes; items' columns are a `computed` over `translate`, which reads `late`, so a language switch or a module's late words clear the person's filter.
- `frontend/src/app/sheet.ts:257`, `playthrough.ts:55`, `play-sheet.ts:196`, `encounter.ts:125`, `creation.ts:129` show `String(failure)`, so the page reads "Error: ..." with the class name.
- `frontend/src/app/saved-games.ts:45-52` repeats `files.ts:download` (lines 120-126) line for line.

## Resume

- Stopped at: `frontend/src/app/encounter/encounter.ts` (end) — about 70% of the session budget; finished the file and stopped taking new ones.
- Reviewed up to: the core services (api, app, routes, storage, saves, characters, files, portrait, context, i18n, wasm, guard), the import, character list, saved games, quick sheet, playthrough, attack, resolution, play sheet, creation, encounter, and the shared field/record/table components.
- Next: (1) `frontend/src/app/bestiary/` and `frontend/src/app/compendium/` (bestiary records steps through `saves.record`, see R-013); (2) `frontend/src/app/play-sheet/` rest (`spellbook*.ts`, `templates-panel.ts`, `conditions-panel.ts`, `changes.ts`), `action-menu.ts`, `character-page.ts`, `settings-screens.ts`, `settings-file.ts`, `items/`, `gm-world/`, `combat-support/`, `attack-panels/`, `ui/` rest (navbar, entity-card, roll-target, menu-grid, storage-alerts, language-select, theme-toggle, screen-header, effect-editor, color-badge, cost-card, spell-row); (3) `frontend/e2e/`, `frontend/scripts/`, `frontend/src/environments/`, locale key parity across en/de/es (line counts match per area, [A] parity, keys not compared), and the specs for the risky code above (`saves-log.spec.ts`, `storage.spec.ts`, `characters.spec.ts`, `file-import.spec.ts`).
- Open questions for the owner: (a) R-003: should the roster read the summaries store (FE_S27_04 as documented) or should the docs change? (b) R-013: is a step allowed to land in a save other than the one it was played on, ever (for example the encounter tracker's `picked` writes an action of any combatant into the game character's session, `encounter.ts:199-204`)?
- To resume: read this file, run `git diff f3d7993e40a6881cecff6a03e73462ed884db4ae..HEAD --stat -- frontend/`, mark vetted paths that changed as `stale`, continue from "Next". Keep ids from R-021.
