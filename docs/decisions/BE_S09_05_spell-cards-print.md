# BE_S09_05_spell-cards-print Spell cards, nine to a page

Date: 2026-12-04
Modified: 2026-12-13

- **A card is 63 × 88 mm, nine to a page, five effect lines;** a longer spell continues on a numbered second card with the same header [A].
- **`print` kind `spell` now gives a card**, not the one-page layout of APP-11; `spell` takes a key or a row, and the new kind `spells` takes a list of both.
- **A row is checked by the `author` command's own check;** problems refuse the print with their list, warnings do not. A row written as `base` plus overrides without effects is refused [A].
- **Duration is the longest effect's,** and the cast threshold is the one before the skill discount, as `spellcraft` gives it [A].
- **The description is left off the card** so five effects fit [A].
- **The MCP tool needed no code:** the tools come from the contract files [V 2026-12-04, `go test ./...`].
- **Check:** `go test ./...`, the Python tests, the frontend unit tests and build pass; a sample sheet rendered in Chromium has nine cards on one A4 page, none overflowing [V 2026-12-04]. Not printed on paper, and not checked on letter paper [U].
