# FE_S25_09_adopt-creator-components Use the creator's shared components in the bestiary, the sheet, and the roster (frontend)

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** a new `rw-record` (`frontend/src/app/ui/record.ts`) shows a record's numbers in `rw-stat-grid` and its other values in `rw-key-value-list`, each only when it has entries, split by the pipes `numbers` and `notNumbers`. It replaces `rw-key-value-list` in the character sheet, the bestiary (sheet and row), the attack and resolution pages, the attack panels (AP budget, ammunition), the play sheet's answer, the combat-support blocks, the GM-world blocks, and the spell check. [V 2026-12-09, `ng test` 363 passed, `ng build`]
- **Differences from the issue:**
  - **One wrapper, not a swap per page:** the pages hold records that mix numbers with text and nested values (a monster sheet has `skills` and `maneuvers`), so a bare `rw-stat-grid` would drop them; `rw-record` keeps both in one tag.
  - **Panels:** no block of a page repeats the creator's surface in its own CSS (the pages use `rw-card`), so no `rw-panel` replaces anything. [V 2026-12-09, grep of the page templates]
  - **Roster:** FE_S25_06 is not built yet and settles its own card; nothing to move. [U]
  - The creator's own `rw-key-value-list` summaries stay.
- **Open:** a record whose numbers are an id or a code would show as a tile; none is shown today. [U]
