# compendium.ts

Modified: 2026-12-29

`/play/compendium` (FE_S08_11): every table a player or a GM studies before building, over the `catalog` command ([app-layout.md](../../../../docs/backend/app-layout.md#compendium)).

- **Collections:** `catalog collections` once, shown as tabs with their counts; the first is shown when the URL names none. A collection's rows are listed once (`catalog list`) and kept while the page is open.
- **The URL** holds the state: `?collection=<name>&entry=<key>`, the entry a core row's key or a module row's whole ref (`entryOf`). The router binds both to the inputs (`withComponentInputBinding`), so a link to one row opens it. The query, not path segments, keeps the screen header's title and Back on the compendium ([screen-header.md](../ui/screen-header.md)).
- **The table** is `rw-data-table` with the columns the command names; a row opens by navigating to its URL.
- **The entry:** the row's label, ref, source, description, and every other field, each as words and links (`pieces`). A ref of a collection (`COLLECTION_OF`, by the ref's category) is a link to its row (`linkOf`), so a perk's prerequisite perk, a spell's effect, or a weapon's skill opens in place; a ref of anything else (a maneuver) stays words.
- **Monsters** follow the bestiary setting `players_see_only_known`: with it on, the page asks `bestiary view` as the table (`player: table`) with the marks of the game in play, and shows only the monsters it returns; one seen and not known shows only its name, description, and size ([bestiary.md](../../../../docs/backend/bestiary.md)). With it off, every monster shows in full.
- Its words are the `compendium` area (`compendium/locales/`). The collections' and columns' labels are the command's, like other ruleset content.
- It works offline over the WebAssembly core, as every page does.

A listed row passes through `inTurns` ([turns.md](../turns.md)): an effect's `duration` in seconds reads as `turns` (FE_S25_11).

## Notes moved from the code

### `Compendium.view`

At `this.viewed.set((viewed?.entries ?? []) as Viewed[]);`:

With the setting on, the view leaves out what the table was not shown.
