# S22 Visual design system

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S22 Visual design system

**Goal:** The Angular app takes the look of the owner's mockups ([design guide](../design/README.md)): the guide's tokens and bundled fonts in plain CSS, shared components for the colors, phases, roll targets, and meters, a side navigation and a mobile tab bar, and the sheet, spell editor, bestiary, and print pages laid out as in the mockups. Every number still comes from the core.

**Type:** foundation

**Check it:**

1. `./scripts/app.sh`, then the app renders in the guide's look in dark and light mode with the network off.
2. The sheet, the spell editor, and the bestiary follow their mockups at 1280px and 375px.
3. The sheet and a monster print on one A4 page each.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `FE_S22_01_design-guide-and-issues` | FE | A design guide from the mockups, and its issues | — | — |
| `FE_S22_02_design-tokens-and-fonts` | FE | The design guide's tokens and fonts in styles.css | — | FE_S22_01_design-guide-and-issues |
| `FE_S22_03_color-and-phase-badges` | FE | Badges for the nine colors and the five phases | — | FE_S22_02_design-tokens-and-fonts |
| `FE_S22_04_roll-target-and-meters` | FE | The roll target, the resource meter, and the stepper | — | FE_S22_02_design-tokens-and-fonts |
| `FE_S22_05_app-shell-navigation` | FE | A side navigation on desktop and a tab bar on mobile | — | FE_S22_02_design-tokens-and-fonts, FE_S08_17_pinned-navbar, FE_S08_23_navbar-clean-menu-panel |
| `FE_S22_06_character-sheet-design` | FE | The character sheet in the design guide's layout | — | FE_S22_03_color-and-phase-badges, FE_S22_04_roll-target-and-meters, FE_S22_05_app-shell-navigation |
| `FE_S22_07_spell-editor-design` | FE | The spell editor in the design guide's layout | — | FE_S09_02_spell-editor-page, FE_S22_03_color-and-phase-badges, FE_S22_04_roll-target-and-meters |
| `FE_S22_08_bestiary-design` | FE | The bestiary and its stat block in the design guide's layout | — | FE_S08_06_bestiary-page, FE_S22_03_color-and-phase-badges, FE_S22_04_roll-target-and-meters, FE_S20_04_custom-monster-editor-page |
| `FE_S22_09_print-layouts-design` | FE | Ink-light A4 print for the sheet and the stat block | — | FE_S09_04_print-character-page, FE_S09_08_custom-monster-page, FE_S22_02_design-tokens-and-fonts |
| `FE_S22_10_equal-size-panels` | FE | Panels of one size: the play sheet's cards fill columns, with a cap per row | — | FE_S22_02_design-tokens-and-fonts |
| `PO_S22_10_file-equal-size-panels` | PO | File the equal-size panels issue | — | — |
| `FE_S22_11_wuxing-words-in-the-module` | FE | Every wuxing word and screen part lives in the wuxing module folder and loads only when the module is on | — | FE_S22_03_color-and-phase-badges |
| `FE_S22_13_items-phase-behind-the-module` | FE | The item lookup shows the phase only with the wuxing module on | — | FE_S22_11_wuxing-words-in-the-module, FE_S08_04_item-lookup-page |
| `PO_S22_11_equal-size-choice-cards` | PO | Add the creation flow's cards to the equal-size panels issue | — | — |
| `PO_S22_12_file-wuxing-words-in-the-module` | PO | File the issue that moves every wuxing word into the module folder | — | — |
| `PO_S22_14_newer-mockup-replaces-older` | PO | A newer mockup replaces the older one of the same screen | — | — |

**Done when:** every issue above is done; the app renders in the guide's look in dark and light mode with the network off; the sheet, spell editor, and bestiary follow their mockups' layout at 1280px and 375px; the sheet and a monster print on one A4 page each.

**Closed issues:**

- [x] `FE_S22_01_design-guide-and-issues` A design guide from the mockups, and its issues (#442, 2026-11-23)
- [x] `FE_S22_02_design-tokens-and-fonts` The design guide's tokens and fonts in styles.css (#505, 2026-11-29)
- [x] `PO_S22_10_file-equal-size-panels` File the equal-size panels issue (#574, 2026-12-09)
- [x] `PO_S22_11_equal-size-choice-cards` Add the creation flow's cards to the equal-size panels issue (#577, 2026-12-09)
- [x] `FE_S22_03_color-and-phase-badges` Badges for the nine colors and the five phases (#584, 2026-12-09)
- [x] `PO_S22_12_file-wuxing-words-in-the-module` File the issue that moves every wuxing word into the module folder (#588, 2026-12-09)
- [x] `FE_S22_10_equal-size-panels` Panels of one size: the play sheet's cards fill columns, with a cap per row (#592, 2026-12-10)
- [x] `FE_S22_11_wuxing-words-in-the-module` Every wuxing word and screen part lives in the wuxing module folder and loads only when the module is on (#593, 2026-12-10)
- [x] `FE_S22_13_items-phase-behind-the-module` The item lookup shows the phase only with the wuxing module on (#603, 2026-12-10)
- [x] `PO_S22_14_newer-mockup-replaces-older` A newer mockup replaces the older one of the same screen (#622, 2026-12-11)
- [x] `FE_S22_04_roll-target-and-meters` The roll target, the resource meter, and the stepper (#626, 2026-12-12)
