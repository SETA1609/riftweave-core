# FE_S08_20 A list card that expands to show a character or a monster

Date: 2026-12-11
Modified: 2026-12-13

- **Decision:** one component, `rw-entity-card` in `frontend/src/app/ui/`. It takes every number as an input and calls no API; the page owns which card is open, and both pages keep one open at a time [A]. [V 2026-12-11, `e2e/entity-card.spec.ts`, `ui/entity-card.spec.ts`]
- **Decision:** the character list is now a list of cards, not a table. Its closed numbers (HP, AP, initiative) and its pools come from `derived`, worked out once per character per revision. The open card shows the attributes and up to six skills, tag skills first and then the highest. [V 2026-12-11]
- **Decision:** a picked image is cropped to its centre square and scaled to 256×256 WebP on an `OffscreenCanvas` before it is stored (`portrait.ts`). Setting it is a change, so the revision goes up and the export carries it. A different portrait at the same revision is a divergence, as BE_S08_19 rules. [V 2026-12-11, the e2e reads the exported image back at 256×256 and imports it again]
- **Decision (owner, 2026-12-11):** the bestiary is left out of this issue. FE_S22_08's newer mockups (2026-12-10, `bestiary-directory-*.html`, `monster-overview-*.html`) open a monster's stat block in a modal from its table row, not in place. That modal belongs to FE_S22_08, which says its body can reuse this card's (PO_S22_14, #622). So the issue's "a monster's card shows only what is revealed" is FE_S22_08's to meet. [V 2026-12-11, the mockups and FE_S22_08 read]
- **Decision (owner, 2026-12-11):** the card's look uses the design guide's tokens from `src/styles.css` (surface, outline, radius, primary, mono, label sizes), with no fallback colours. [V 2026-12-11, every `var()` in `entity-card.css` is defined there]
- **Decision:** the pools are HP and MP only. The web app shows no stamina (FE_S25_12), so the card adds no `sp`, though `derived` returns it. [V 2026-12-11, `e2e/entity-card.spec.ts`]
- **Differences from the issue:**
  - **No "Open the page" link:** the entity's own page is FE_S08_21, still open.
  - **No defenses block:** `derived` returns none.
  - **No bestiary card:** see the decision above.
  - The Pages build was not rebuilt for this run. `pages.spec.ts` does not reach these screens.
- **Open:** should the GM's portrait change count as `changed_by: gm`? The card always marks the player today [U].
