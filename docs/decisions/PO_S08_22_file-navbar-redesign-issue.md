# PO_S08_22_file-navbar-redesign-issue File the navbar redesign issue

Date: 2026-12-04
Modified: 2026-12-07

- **Decision:** file the owner's new navbar design as `FE_S08_23_navbar-clean-menu-panel` and drop `FE_S08_18_navbar-primary-links`: the mockups hide every option in the menu, where that issue kept primary links inline beside a "More" button [V 2026-12-04, the four mockups].
- **A panel with no rule behind it is left out** (docs/design/README.md): the UI codex, the engine version "v2.4", the room and its sync status, and French and Japanese.
- **No session status** (owner, 2026-12-04): the chip dropped on 2026-11-27 does not come back; the mockup's pill is a look, worn by the game-in-play chip. Under 768px it shows only in the open menu (owner, 2026-12-04).
- **GitHub** is an icon pinned in the bar at every width (owner, 2026-12-04).
- **Views and the rest:** which entries are views, the other main-menu entries below them, and the print button are our reading [A].
- **Screenshots:** the PNGs were rendered from the mockups' HTML at 1280px and 375px with Chromium [V 2026-12-04]. At 375px the pill overlaps the language button; the issue takes it out of the bar there.
- **Open:** `FE_S22_05` still plans a side navigation from 1024px and a tab bar under 768px. Whether both stay beside a navbar that keeps every entry in its menu is the owner's call [U].
