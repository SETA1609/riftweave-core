# entity-card.ts

`rw-entity-card` (FE_S08_20) is one character or monster in a list that opens in place.

- **Closed:** the portrait as a thumbnail (or a Font Awesome icon: a silhouette for a character, the
  creature type's icon for a monster), the name, the level, and a line of key numbers (HP, AP,
  initiative). Whatever the page projects into `[meta]` sits beside them: the character list puts
  the revision, the last change, and its buttons there.
- **Open:** the portrait at full size, the pools, the attributes, the shown skills, the tags, and
  whatever the page projects as the body (the character list's portrait picker; the bestiary's
  description, phase, sheet, and row).
- **The toggle is a `<button>`** holding only the thumbnail and the name, so its accessible name is
  the name, and Enter and Space work as on any button. It carries `aria-expanded` and
  `aria-controls`; the card is a region named by the name.
- **The list decides what is open:** the card emits `toggled` and reads `open`. Both pages keep one
  card open at a time [A].
- **It holds no rule and no API call:** every number comes in as an input, from a core response
  (`derived` for a character, `monster_sheet` for a monster). A number input left null is not
  shown, which is how the bestiary keeps an unrevealed monster's stats off a player's view.
- Labels are locale keys (`abbr.hp`, `abbr.str`); skill names come as words. Its own words are in
  `src/locales/entity/` (en, de, es).
