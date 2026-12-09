# phase-badge.ts, phase-matrix.ts

Modified: 2026-12-09

`rw-phase-badge` (FE_S22_03): a phase's name and value in its hue (`--phase-<key>`), dimmed (`--phase-dimmed`) when the value is none or zero. `rw-phase-matrix` draws the five phases in order, each a badge with the character's value. The ring drawing of the mockup is not built [A]. The phases belong to the `wuxing` module: use both only under `*rwIfModule="'wuxing'"` ([if-module.md](../../ui/if-module.md)). Labels: the module's own `wuxing` locale area, `locales/` beside it, registered when a badge first shows, so nothing of it loads while `wuxing` is off.
