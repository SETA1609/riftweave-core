# FE_S28_05_attack-sequences-ammunition-actions Attack sequences, ammunition, and the AP budget

Date: 2026-12-04
Modified: 2026-12-07

- **Three panels under the attack resolver** (`attack-panels/`), stateless: nothing is saved to a game.
- **Choices are data:** hands and ammunition kinds are the enums of `schema.json`, actions the rows of `actions/core.json` [V 2026-12-04].
- **A full attack with one weapon and no perk is one strike** in the core; the end-to-end spec uses two light weapons to see several [V 2026-12-04, `attack_sequence` vectors].
- **Open:** one foe, no perks, maneuvers, situations, or off-hand skill are sent, so a bash or a maneuver is refused or absent [A]. The AP budget takes only AGI as the actor.
- **Changed test:** the attack screen's field count in `app.spec.ts` goes from 12 to 27 with the panels.
- **Checks:** `npm test` (311), Playwright on `chromium` and `chromium-wasm` (99 passed, 1 skipped), and `npm run build` [V 2026-12-04].
