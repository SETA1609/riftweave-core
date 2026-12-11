# App layout

Modified: 2026-11-29

The human CLI (`riftweave play`) and the Angular app (APP-27) show the same menus, so a player
who learns one finds their way in the other. The menu tree is one file,
[`backend/contract/menu.json`](../../backend/contract/menu.json): the CLI embeds it, and the
Angular app imports it. Everything works offline: a GM and four players can run a whole session
with no connection, and the network only adds what a shared table needs online (APP-35).

## The menu tree

Each entry has a `key`, the `parent` menu it sits in (`main` for the main menu), a `label`, the
`issue` that adds it while that issue is not merged (with `issue_apps` when the issue is one
app's half, so the other app already shows the entry), and `apps` when only one app shows it
(`cli` or `web`), and `nav` when the web app's navbar lists it among its views (FE_S08_23): Quit is the CLI's, and Saved games and Playthrough are the browser's, which
keeps its saves in IndexedDB (APP-27). **Back** is not in the file: the CLI adds it at the end of
every menu but the main one, and the browser shows it in the screen header of every screen but
the main menu (FE_S08_12).

```
Main menu
├── Start
│   ├── GM tools
│   │   ├── Resolve an attack
│   │   ├── Hazards, loot, trade   web only, FE_S28_07
│   │   ├── Stances and support    web only, FE_S28_06
│   │   ├── Encounter tracker          APP-34
│   │   └── Playthrough                web only
│   ├── Character creation
│   ├── Quick sheet                    web only, FE_S25_05
│   ├── Character                      web only, FE_S28_02
│   ├── Spellbook                      web only, FE_S28_11
│   ├── Spell creation                 APP-22 in the CLI
│   ├── Skill resolution
│   ├── Bestiary                       FE_S08_06 in the web app
│   ├── Compendium
│   ├── Items                          web only, FE_S08_04
│   └── Saved games                    web only
├── Characters
├── Settings
├── Modules
├── Network
├── Import                           APP-30
└── Quit                             CLI only
```

In the Angular app the main menu is the home page at `/`, Start is `/play`, a tool is
`/play/<key>`, and the other main entries are `/<key>` ([frontend.md](frontend.md#screens)).

- **A pending entry** (one with an `issue`) is shown dimmed with that issue's id, and choosing
  it says which issue brings it, so the menus are the same in both apps from the start. [A]
- **Esc** goes back one menu, to the entry it came from. From a form or a screen it goes back
  to the menu that opened it.
- **Back in the browser** (FE_S08_12): every route but `/` shows the screen header,
  `rw-screen-header`, with the screen's title and **Back**. Back goes to the menu the screen's
  entry sits in, read from this file, not to the browser's history, so a screen opened by its URL
  still has a way back; a path with no entry goes to the menu its parent path names. Esc does the
  same unless a field or an open dialog has focus. A screen that holds unsaved work (the web
  app's quick sheet, while its form has edits no character was created from) asks before leaving.
  [V 2026-11-27, `e2e/menus.spec.ts` walks every screen and back]
- **Keys** are the menu keys of the file. The i18n keys of APP-28 hang off the same keys. [A]

## Start: the tools

- **GM tools** holds the attack screen (`combat`) and, with APP-34, the offline encounter
  tracker. On a turn, the action menu (`action_menu`, [actions.md](../core/actions.md#the-action-menu))
  lists what the actor can do and what it costs; an agent asks for it through its MCP tool, and
  the web page is FE_S08_16.
- **Character creation** is the step-by-step flow of the `creation` command in the web app (FE_S25_05, [creation.md](creation.md#the-flow)). The web app's **Quick sheet** is eight attributes and a level, run through `derived`.
- **Skill resolution** is one d100 check through `resolution`: the skill and its value, LCK, a
  target modifier (an `add` on the skill, source `situation:gm`), and the roll. A blank roll is
  rolled by the app, and the input it sends names that roll, so the check can be replayed with
  the agent CLI and gives the same result.
- **Compendium** is every table to study a build, over `catalog` ([api.md](api.md#catalog)).
- **Bestiary** is the monsters and what the players know of them, over `catalog` and `bestiary` ([bestiary.md](bestiary.md)).

## Compendium

The human CLI's Compendium (BE_S08_10) lists the collections with their row counts; Enter opens
one as a table, with the columns the `catalog` command names, scrolled with up and down. `/`
types a filter, words found in the label or the description; Enter on a row opens it in full,
its ref, its source (core or a module), and every field of the resolved row. Esc goes back one
step: from a row to the table, from the table to the collections, from there to Start. The
screen sends the same input the agent CLI takes, so `riftweave catalog` gives the same rows.
[V 2026-11-21, `compendium_test.go`]

The web app's page (`/play/compendium`, FE_S08_11) shows the collections as tabs with their counts
and the shown one as a table (`rw-data-table`): a header sorts, the filter row takes words and,
per column, a choice or a range. A row opens beside the table as its entry, with its ref, its
source, and every field; a ref in it to a row of a collection is a link to that row, so a perk's
prerequisite walks the ladder. The URL holds the collection and the row
(`#/play/compendium?collection=features&entry=low_sweep`), so a link to one row can be shared.
With the bestiary setting `players_see_only_known` on, the monsters are the table's view: only
what the GM revealed, and a seen monster only its name, description, and size
([compendium.md](../../frontend/src/app/compendium/compendium.md)). [V 2026-11-29,
`compendium.spec.ts`, and offline over WebAssembly in `e2e/compendium.spec.ts`]

The item lookup (`/play/items`, FE_S08_04, web only) puts every item collection of `catalog`
(weapons, armor, accessories, consumables, gear, materials, gems, and crafted items) in one
table, each row flattened to the fields the kinds share: kind, slot, material, phase, tier, and
price in copper, so the filter row picks a kind or a phase and takes a price range across coins.
A row opens beside the table with every resolved field; a ref in it links to its compendium row.
The URL holds the item's whole ref (`#/play/items?entry=core:armor/helmet`). Agents and the CLI
read the same rows with `catalog list` ([items.md](../../frontend/src/app/items/items.md)).
[V 2026-12-10, `items.spec.ts`, and `e2e/items.spec.ts` over both transports]

## Characters

The character list ([files.md](files.md#the-character-list), BE_S07_03). In the human CLI the
screen lists each saved character with its level, its last change (local time), who made it,
and its revision, then **Import a character file**, **Export the party of the open session**, and
**Back**. On a character, enter opens it (it becomes the character a dev session starts from, as
Import does), `e` exports it to a path, `d` duplicates it, `x` deletes it after a typed `yes`, and
`p` adds it to the party of the open session (one imported from a file or started in dev mode).
Import applies the sync rule (a file without sync fields is named after its file name); on a divergence it shows both sides' last change, and enter on
Import again asks which to keep (`saved` or `incoming`; anything else keeps both as they were).
[V 2026-11-20, `play_test.go`] The frontend page (`/characters`, FE_S07_04) lists the same columns
with **Export**, **Duplicate**, and **Delete** on each row and **Import a character file** below;
a refused import shows its note, and a diverged one shows both sides with **Keep the saved one**
and **Keep the incoming one**. [V 2026-11-21, `characters.spec.ts` and `e2e/characters.spec.ts`
over both transports]

## Settings, Modules, and Network

These three screens edit the settings file of APP-25 ([settings.md](settings.md)). Every change
is checked by the settings rules and saved at once; a change the rules refuse (a language code
that is not one, a module named twice) is shown, and nothing is saved.

- **Settings:** the language, the theme (system, light, dark; the CLI sets its colours for a
  light or dark background), whether players see only the monsters they know (APP-29), and
  export and import of the whole file.
- **Modules:** every module in `ruleset/modules/`, by manifest id, with a check box, saved in
  `settings.modules`. Core heads the list, always checked and locked, because core is always
  loaded. Today the choice is saved for both apps; loading only the checked modules is not part
  of APP-26. [A]
- **Network:** `local` (the default: the core in the program, offline) or `server` (the HTTP API
  at `server_url`, [api.md](api.md)). In server mode every command goes to
  `POST <server_url>/v1/commands/<name>` with the same input, so each screen works the same way
  with either. Server mode needs a URL. `room` is listed and disabled until APP-17. In the
  Angular app `local` is the build's own transport (the core in the page, or the API a dev
  build names), and the network setting switches the `Transport` of `api.ts` on the next call.
  A server on another origin than the page needs CORS, which the API does not send yet
  ([api.md](api.md#not-covered)). [U]
