# FE_S22_10_equal-size-panels Panels of one size

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** one `rw-panel-grid` with the issue's option (a): equal columns capped at three (`--panel-columns`), fixed row height (`--panel-height`), a card that scrolls inside its cell, and the spellbook spanning two rows. The play sheet's two panes are gone: every card is a child of the one grid, in reading order. The choice lists use a fixed row (`--choice-height`) and a four-line clamp. [V 2026-12-09, Playwright `equal-panels.spec.ts` 10 of 10 at 360, 768, and 1280px, the other chromium e2e specs 80 passed, `ng test` 406 passed]
  - **A fixed row height, not `1fr`:** `1fr` gives a row the tallest card, so the spellbook would stretch a row of short ones; a fixed height with inner scroll keeps neighbours put. The creation lists also share one height across lists (`1fr` gave 119px in the race list and 104px in the background list on one step).
  - **The child rules live in `styles.css`:** projected children carry the play sheet's scoping attribute, not the grid's, so a rule in `panel-grid.css` never reached them (the spellbook overflowed onto the Result card until it moved).
  - **The play sheet's host column is `minmax(0, 1fr)`:** the grid's three-column cap otherwise widened the page past a 375px phone.
- **Not covered:** the bestiary and the roster still stack their own cards; moving them onto `rw-panel-grid` is the "any page that stacks cards the same way" clause and is left to a follow-up. [U] The wasm and pages Playwright projects were not run here. [U]
