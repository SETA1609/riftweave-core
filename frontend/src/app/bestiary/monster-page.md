# monster-page.ts

Modified: 2026-12-11

`rw-monster-page` (FE_S08_21), the page for one monster at `/play/bestiary/:monster`: `core.skeleton` is `core:monster/skeleton` (`refOf`), and a full ref, URL-encoded, is itself. It adds no rule: the row is `catalog get`'s, the numbers are `monster_sheet`'s, and what is shown is the bestiary's `view` ([bestiary.md](../../../../docs/backend/bestiary.md)).

- **The viewer** is the GM (every entry in full) or the table (only what the marks and the settings show). A monster the viewer may not see shows as "Unknown monster" with "The table has not been shown this monster", no name and no sheet; one seen but not known shows its name only.
- **In full** it shows `rw-entity-card` open (HP, AP, initiative), the sheet (`monster_sheet`), and the row's attacks, reactions, and loot where it has them.
- **A key the catalog does not have** shows "Not found" with a link back to the list. Back goes to the bestiary.
- **Getting there:** "Open the page" on an opened entry of the bestiary.
