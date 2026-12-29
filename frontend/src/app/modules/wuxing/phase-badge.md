# phase-badge.ts, phase-matrix.ts

Modified: 2026-12-29

`rw-phase-badge` (FE_S22_03): a phase's name and value in its hue (`--phase-<key>`), dimmed (`--phase-dimmed`) when the value is none or zero. `rw-phase-matrix` draws the five phases in order, each a badge with the character's value. The ring drawing of the mockup is not built [A]. The phases belong to the `wuxing` module: use both only under `*rwIfModule="'wuxing'"` ([if-module.md](../../ui/if-module.md)). Labels: the module's own `wuxing` locale area, `locales/` beside it (`words.ts`), registered when a badge or the phase block first shows, or fetched by `loadWuxingWords` (`load-words.ts`) where a page shows a wuxing label before any of them (the combat-support tab, the bestiary's phase filter and column), so nothing of it loads while `wuxing` is off. `rw-phase-block` (FE_S22_11) is the combat-support block of the two phases and their magnitudes, shown under `@defer`.

## Notes moved from the code

### `PhaseBadge.constructor`

At `inject(I18n).register('wuxing', words);`:

The wuxing module's own words: loaded when a badge first shows, which only happens under \*rwIfModule.
