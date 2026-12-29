# FE_S28_04_spellbook-cast-and-learn Cast, learn, craft, and research spells

Date: 2026-12-04
Modified: 2026-12-07

- **A panel of the play sheet** (`rw-spellbook`) that emits `casting` and `spellcraft` session steps.
- **Skill values come from the core** (`progression read_skill`), because the session fills only the written skills and a new character has none, so `casting` refused it [V 2026-12-04, probed against riftweave-server].
- **The caster** carries the actor's flags, perks, and inventory refs as reagents; armor class and shield are the player's picks [A].
- **Backend gap:** `spellcraft research` is not written to the actor by the session (`writeSpellcraft` handles `learn` only), so the researched effect is lost; the page says so. A backend issue should fix it [V 2026-12-04].
- **Open:** no target, concentration, summons, or count roll is sent, so instant spells that need a save and minion spells are refused by the core [A].
- **Checks:** `npm test` (303), Playwright on `chromium` and `chromium-wasm` (95 passed, 1 skipped), and `npm run build` [V 2026-12-04].
