# FE_S08_16_action-menu-page What a character can do on their turn, and what it costs: the action menu in the app (frontend)

Date: 2026-12-11
Modified: 2026-12-13

- **Decision:** a panel `rw-action-menu` ([action-menu.md](../../frontend/src/app/action-menu.md)) over the `action_menu` command, shown in the encounter tracker under the turn of a saved character. It computes nothing: costs, availability, and reasons are the command's. [V 2026-12-11, `ng test`: 464 passed; Playwright, all projects: 181 passed, with `e2e/action-menu.spec.ts` in the API and the WebAssembly app]
  - **No stamina.** The issue asks for stamina beside the AP; the web app has none (FE_S25_12), so the panel sends none and shows the AP bar and the mana. [V 2026-12-11, `action-menu.spec.ts` checks the request and the text]
  - **The hands are chosen on the panel.** A stored actor does not say what it wields, and the menu prices attacks by loadout, so two selects (main and off hand, from `schema.json`) start at `one_handed` and `empty`. [A]
  - **A pick** emits `picked`, takes the entry's AP off, and refreshes the menu. The encounter tracker notes it as an `actions` step of the game in play (autosaved), when there is one. [A]
  - **Where it shows.** Saved characters only. A monster or a table entry has no stored perks to read; the player's own session page (`FE_S08_02`) will mount the same panel. [A]
- **Differences from the issue:** an attack, a jab, a full attack, or a maneuver does not open the attack screen filled in; the pick is noted and the AP spent, and the attack screen stays its own page. Opening it with the actor and loadout is left for `FE_S08_02`, which owns the player's turn. The AP a full attack spends is the menu's printed cost, not the whole pool [A].
- **Not done here:** the attack screen hand-off; a monster's menu.
