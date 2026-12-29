# FE_S28_07_gm-hazards-loot-economy Hazards, loot, and trade for the GM

Date: 2026-12-04
Modified: 2026-12-07

- **One screen, three blocks** (`play/gm_world`, web only under GM tools), stateless.
- **Hazards, loot tables, merchants, and currency units are read from the ruleset's data files**, not from `catalog` as the issue says: the catalog has no such collections [V 2026-12-04, `backend/internal/catalog`]. Monsters do come from `catalog`. **Open (backend):** add these collections to the catalog so that a module's rows are listed.
- **One actor skill and LCK** are sent with a hazard, typed by key; no perks or modifiers [A].
- **Checks:** `npm test` (330), Playwright on `chromium` and `chromium-wasm` (107 passed, 1 skipped), and `npm run build` [V 2026-12-04].
