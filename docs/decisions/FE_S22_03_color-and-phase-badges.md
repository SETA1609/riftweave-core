# FE_S22_03_color-and-phase-badges Badges for the nine colors and the five phases

Date: 2026-12-09

- **Decision:** `rw-color-badge`, `rw-phase-badge`, `rw-phase-matrix`, and `*rwIfModule` in `frontend/src/app/ui/`; the names are two shared locale areas, `color` and `phase` (en, de, es). [V 2026-12-09, Vitest 391 passed incl. 9 new specs]
- **Differences from the issue:**
  - No Playwright spec: no page uses the components yet, so there is nothing to drive in a browser; FE_S22_06 and the later pages will. [U]
  - The phase badge draws a dot, not a glyph (the guide gives phases a hue only). The matrix ring is not built.
  - Light and dark hues are checked only through the tokens in `styles.css`, not by eye. [U]
