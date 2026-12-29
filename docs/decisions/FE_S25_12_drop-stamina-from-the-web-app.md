# FE_S25_12_drop-stamina-from-the-web-app The web app has no stamina pool, as a table plays turns (frontend)

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** no page of the web app shows or sends `sp` or `stamina`; the core, `derived`, and a stored actor keep it. [V 2026-12-09, `ng test`: 361 passed]
  - **The encounter tracker:** a combatant is `hp`, `mp`, and `ap` (the `sp` field, column, and locale key are gone; `ap` is added from `resources` or `derived`, and a monster's `monster_sheet`). The start input never carried pools, so what the page sends is unchanged.
  - **Every other page:** `rw-key-value-list` drops `sp` and `stamina` at any depth (`withoutStamina`), which covers the bestiary's monster sheet, the character sheet's derived stats, the combat-support answers, and an attack's stamina cost; the character sheet's stored-actor block uses the same function. The play sheet and the creation page already dropped it (FE_S25_05).
  - **Which pages showed stamina today** (the issue's [U]): the encounter tracker, the bestiary sheet and the character sheet's derived stats (`derived` and `monster_sheet` answers shown whole), the stored actor on the character sheet, and sequence answers with `stamina`. The quick sheet is FE_S25_13's.
- **Differences from the issue:** the abbreviation catalog keeps its `sp` entry, which no page reads now.
- **Risk:** the same list file is changed by FE_S25_11 (`inTurns`); whichever merges second keeps both lines.
