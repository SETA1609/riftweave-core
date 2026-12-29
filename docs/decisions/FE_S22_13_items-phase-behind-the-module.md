# FE_S22_13_items-phase-behind-the-module The item lookup shows the phase only with the wuxing module on

Date: 2026-12-10
Modified: 2026-12-13

- **Decision:** the items page reads the enabled modules from `AppContext`, as `rwIfModule` does, and passes whether `wuxing` is on to `itemColumns`, which leaves the phase column out when it is off; the table's filters follow the columns, so the phase filter goes with it. An opened item's fields leave `phase` out the same way. [V 2026-12-10, `items.spec.ts`]
- **Decision:** the heading is `wuxing.phase`, the module's word, loaded by `loadWuxingWords` while the module is on, as the bestiary loads it; `items.column_phase` is removed from the three items locales, so no phase word lives outside the module folder (FE_S22_11). [V 2026-12-10, `i18n.spec.ts`]
- **Test changes:** `e2e/items.spec.ts` finds the price column by its heading, not by position, since the phase column before it now comes and goes; two `items.spec.ts` cases follow the new default (no phase heading with the module off; the phase filter case turns the module on first).
- **Checked:** Vitest 446 of 446; Playwright 171 of 171 on both transports, with the items page added to the wuxing off and on cases of `e2e/wuxing-module.spec.ts`. [V 2026-12-10]
- **Note:** run on servers started as Playwright starts them (`--no-hmr`); against `./scripts/app.sh`, whose `ng serve` keeps hot reload on, "the phase block is fetched only once the module is on" fails, because the hot-reload client fetches scripts of its own. [V 2026-12-10]
