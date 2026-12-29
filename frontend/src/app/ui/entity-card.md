# entity-card.ts

Modified: 2026-12-13

`rw-entity-card` (FE_S08_20) is one entity in a list that opens in place: today a saved character
on the character list. The bestiary's stat block is a modal from the newer mockups (FE_S22_08,
`docs/design/mockups/monster-overview-*.html`); it can show this card's body, but not in place.

- **Closed:** the portrait as a thumbnail (or a Font Awesome icon: a silhouette for a character, the
  creature type's icon for a monster), the name, the level, and a line of key numbers (HP, AP,
  initiative). The pools are HP and MP: the web app shows no stamina (FE_S25_12). Whatever the page projects into `[meta]` sits beside them: the character list puts
  the revision, the last change, and its buttons there.
- **Open:** the portrait at full size, the pools, the attributes, the shown skills, the tags, and
  whatever the page projects as the body (the character list's portrait picker).
- **The toggle is a `<button>`** holding only the thumbnail and the name, so its accessible name is
  the name, and Enter and Space work as on any button. It carries `aria-expanded` and
  `aria-controls`; the card is a region named by the name.
- **The list decides what is open:** the card emits `toggled` and reads `open`. Both pages keep one
  card open at a time [A].
- **It holds no rule and no API call:** every number comes in as an input, from a core response
  (`derived` for a character, `monster_sheet` for a monster). A number input left null is not
  shown, so a page that may not reveal a number leaves it out.
- **The look is the design guide's** (`docs/design/README.md`): a `--surface-container-low` panel
  with an `--outline-variant` border that turns `--primary` when open, mono numbers, and small
  uppercase `--muted` labels. Every value is a token from `src/styles.css`.
- Labels are locale keys (`abbr.hp`, `abbr.str`); skill names come as words. Its own words are in
  `src/locales/entity/` (en, de, es).
