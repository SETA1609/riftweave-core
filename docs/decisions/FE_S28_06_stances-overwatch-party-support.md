# FE_S28_06_stances-overwatch-party-support Stances, overwatch, summon orders, sharing, and the phase cycle

Date: 2026-12-04
Modified: 2026-12-07

- **One screen, five blocks** (`play/combat_support`, web only under GM tools), stateless.
- **The phase block** is listed only with the `wuxing` module enabled, read from `AppContext.modules()`; FE_S22_03's `*rwIfModule` does not exist yet [V 2026-12-04].
- **Keys are typed** (perks, skills), and the core refuses what does not fit; one stance event, perk, and sharer per call [A].
- **`api.command`** posts a command by name for these screens, so their inputs are not typed from the OpenAPI document [A].
- **Size:** the branch is over 20 counted files, so before a pull request it splits by command, as the issue says, or is accepted as it is (owner) [U].
- **Checks:** `npm test` (320), Playwright on `chromium` and `chromium-wasm` (103 passed, 1 skipped), and `npm run build` [V 2026-12-04].
