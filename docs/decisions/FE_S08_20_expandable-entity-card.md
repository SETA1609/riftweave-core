# FE_S08_20 A list card that expands to show a character or a monster

Date: 2026-12-11

- **Decision:** one component, `rw-entity-card` in `frontend/src/app/ui/`. It takes every number as an input and calls no API; the page owns which card is open, and both pages keep one open at a time [A]. [V 2026-12-11, `e2e/entity-card.spec.ts`, `ui/entity-card.spec.ts`]
- **Decision:** the character list is now a list of cards, not a table. Its closed numbers (HP, AP, initiative) and its pools come from `derived`, worked out once per character per revision. The open card shows the attributes and up to six skills, tag skills first and then the highest. [V 2026-12-11]
- **Decision:** a picked image is cropped to its centre square and scaled to 256×256 WebP on an `OffscreenCanvas` before it is stored (`portrait.ts`). Setting it is a change, so the revision goes up and the export carries it. A different portrait at the same revision is a divergence, as BE_S08_19 rules. [V 2026-12-11, the e2e reads the exported image back at 256×256 and imports it again]
- **Decision:** the bestiary keeps its table, because its marking controls and the wuxing specs read the rows. A monster's card opens in a row directly under it and replaces the card that used to open below the table. Its numbers, attributes and skills come only from the `catalog` row and the `monster_sheet` the page already fetches for an entry shown in full. A seen monster on a player's view gets none, so the card shows only the name, description and size. [V 2026-12-11]
- **Decision:** a monster's icon is the Font Awesome icon for its first tag (beast paw, construct robot, elemental fire, familiar ghost, humanoid user, ooze droplet, plant leaf, undead skull), with a dragon when the type is hidden [A].
- **Assumption:** the stamina abbreviation is new: "SP" in English, "AU" (Ausdauer) in German, "PR" (resistencia) in Spanish [A]. A translator should check the last two.
- **Differences from the issue:**
  - **No "Open the page" link:** the entity's own page is FE_S08_21, still open.
  - **No defenses block:** neither `derived` nor `monster_sheet` returns defenses. Evasion shows among a monster's skills.
  - The Pages build was not rebuilt for this run. `pages.spec.ts` does not reach these screens.
- **Open:** should the GM's portrait change count as `changed_by: gm`? The card always marks the player today [U].
