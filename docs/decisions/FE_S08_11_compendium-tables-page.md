# FE_S08_11_compendium-tables-page A compendium of every table to study a build (frontend)

Date: 2026-11-29
Modified: 2026-12-07

- **Decision (the spec step):** one page, `/play/compendium`, with the collection and the open row in the URL's query (`?collection=features&entry=low_sweep`), not the path `/play/compendium/<collection>/<key>` the issue names. The screen header takes its title and Back from the path's last segment, so path segments would title the page with a missing `menu.<key>`; the query keeps the compendium's title and Back and is as shareable [V 2026-11-29, `compendium.spec.ts`].
- **Filters run in the page**, in `rw-data-table`, not as `catalog` filters: a collection is listed once (at most 181 rows today) and every filter answers at once offline. The catalog's server-side filters stay for the CLI and the item lookup [A].
- **Per-column filters by the data:** a number column gets a range, a column of at most 40 values a choice, and the rest words only; so weapons filter by skill, spells by color, monsters by phase, with no list per collection [V 2026-11-29].
- **A bug found in the green step:** a choice of one table hid every row of the next, since the filter outlived the columns; the sort and the filter are now `linkedSignal`s of the columns, with a spec [V 2026-11-29].
- **Monsters with the setting on:** the compendium is the players' study page, so it shows the table's view (`player: table`) with the game's marks; the GM's full view stays in the bestiary [A].
- **The menu entry** is no longer pending in the web app (`menu.json` drops its issue); the CLI had it already.
- **Stacked:** the branch is on FE_S11_08_split-locale-files, so its words are folders of its own (`compendium/locales/`, `src/locales/table/`); FE_S11_08 merges first.
