# FE_S22_03_color-and-phase-badges Badges for the nine colors and the five phases

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** `rw-color-badge`, `rw-phase-badge`, `rw-phase-matrix`, and `*rwIfModule` in `frontend/src/app/ui/`; `color` is a shared locale area (en, de, es). The phase components and their words moved (owner, 2026-12-09) into `frontend/src/app/modules/wuxing/`, with the `wuxing` locale area beside them, registered by the badge when it first shows; no shared area carries them, so nothing of the module's words loads while `wuxing` is off. [V 2026-12-09, Vitest 391 passed incl. 9 new specs]
- **Differences from the issue:**
  - No Playwright spec: no page uses the components yet, so there is nothing to drive in a browser; FE_S22_06 and the later pages will. [U]
  - The phase badge draws a dot, not a glyph (the guide gives phases a hue only). The matrix ring is not built.
  - Light and dark hues are checked only through the tokens in `styles.css`, not by eye. [U]
- **Open:** the module code is still in the main bundle (a lazy chunk needs `@defer` at the consumer, none exists yet), and two older screens still carry phase words outside the module: the combat-support phase block's labels and the bestiary's phase column and filter. [U]
