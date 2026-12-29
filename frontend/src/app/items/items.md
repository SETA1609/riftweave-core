# items.ts

Modified: 2026-12-29

`/play/items` (FE_S08_04): look up every item in one table, over the `catalog` command ([app-layout.md](../../../../docs/backend/app-layout.md#compendium)).

- **Collections:** `catalog collections` once, then `catalog list` for each item collection it has (`ITEM_COLLECTIONS`: weapons, armor, accessories, consumables, gear, materials, gems, crafted items), in that order. A module's items come with them; monsters, spells, and the other tables stay in the compendium.
- **One row per item** (`itemRow`): its ref, its kind (the collection's label), and the fields the kinds share, flat, so `rw-data-table` filters them: slot (`armor.slot`, else `accessory.accessory_type`), material (`material_key`, else `material`), phase, tier, and `price_copper`, the catalog's price in copper across coins. A field the item does not have is left out, so a price range drops a row with no price. The description is kept for the table's search.
- **The phase only with the wuxing module on** (FE_S22_13): the phase column, its filter, and an opened item's `phase` show only while `wuxing` is enabled (`AppContext.modules`), and the column is headed by the module's own word `wuxing.phase`, loaded with `loadWuxingWords` when the module is on, as the bestiary does (FE_S22_11). With the module off the page names no phase.
- **The columns** (`itemColumns`) are those seven, headed by the `items` area's words.
- **The URL** holds the open item as its whole ref (`?entry=core:armor/helmet`), since items of different kinds share keys. A ref that is not an item shows `items.not_found`.
- **The entry:** the label, ref, source, description, and every other resolved field, as words and links (`pieces` from the compendium), so a crafted item's material opens its compendium row.
- A listed row passes through `inTurns` ([turns.md](../turns.md)), so a consumable's duration reads in turns.
- Its words are the `items` area (`items/locales/`). It works offline over the WebAssembly core, as every page does.

## Notes moved from the code

### `itemRow.description`

The table's search reads a row's description beside its columns.
