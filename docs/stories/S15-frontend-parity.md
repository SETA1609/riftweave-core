# S15 Frontend parity

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S15 Frontend parity

**Goal:** Every command of the contract a player or a GM uses has a screen in the web app, laid out after the [design mockups](../design/README.md). Parity also needs the open page issues of other stories: creation (S00), the roster and entity pages (S00, S12), the player session, item lookup, and action menu (S12), spell cards and custom monsters (S17, S16), templates (S16), and rooms (S38).

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the `rest`, `consume`, and `conditions` vectors pass in Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave conditions` applies a condition with a duration and counts it down.
3. **Page:** `./scripts/app.sh`, then the play sheet rests, uses a potion, and applies a condition with its duration from the panel.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "rest|consume|condition"}`; `execute` the same steps, and the sheet matches step 2.

**Checked:** not yet

**Delivery:** Core. Compare one rest, meal and expiring condition in `rest`, `consume`, `conditions` and the sheet. Use this baseline before S31 adds meters. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S28_01_file-frontend-parity-issues` | PO | File the frontend parity issues | — | — |
| `FE_S28_02_play-sheet-rest-consume` | FE | Rest and use items on the character in play | — | FE_S22_02_design-tokens-and-fonts |
| `FE_S28_03_conditions-panel` | FE | Conditions on the character in play, and their printed cards | — | FE_S28_02_play-sheet-rest-consume |
| `FE_S28_04_spellbook-cast-and-learn` | FE | Cast, learn, craft, and research spells | — | FE_S28_02_play-sheet-rest-consume |
| `FE_S28_05_attack-sequences-ammunition-actions` | FE | Attack sequences, ammunition, and the AP budget | — | FE_S22_02_design-tokens-and-fonts |
| `FE_S28_06_stances-overwatch-party-support` | FE | Stances, overwatch, summon orders, sharing, and the phase cycle | — | FE_S22_02_design-tokens-and-fonts |
| `FE_S28_07_gm-hazards-loot-economy` | FE | Hazards, loot, and trade for the GM | — | FE_S22_02_design-tokens-and-fonts |
| `PO_S28_08_close-landed-parity-issues` | PO | Close the parity issues that landed through one pull request | — | FE_S28_07_gm-hazards-loot-economy |
| `FE_S28_11_spellbook-page-and-cast-list` | FE | A spell list with a cast button on the play sheet, and a spellbook page for the rest | — | FE_S28_04_spellbook-cast-and-learn, FE_S09_02_spell-editor-page |
| `PO_S28_12_file-spellbook-page-issue` | PO | File the spellbook page and cast list issue | — | — |
| `QA_S28_16_fix-stale-e2e-specs` | QA | Fix the e2e specs the stat tiles, the creation rail, and the pool bar left stale | — | — |

| `BE_S28_13_condition-duration-on-apply` | BE | A condition holds its duration from the moment it is applied | — | FE_S28_03_conditions-panel |
| `FE_S15_13_conditions-panel-sets-the-status` | FE | The conditions panel picks the effect, the duration, and its count, then applies | FE_S28_14_conditions-panel-sets-the-status | BE_S28_13_condition-duration-on-apply |
| `PO_S28_15_file-conditions-panel-issues` | PO | File the conditions panel issues | — | — |

| `FE_S28_09_pass-turn-and-status` | FE | Pass a turn on the play sheet, and show what a turn or a rest changed | — | FE_S28_02_play-sheet-rest-consume, FE_S28_03_conditions-panel |
| `PO_S28_10_file-pass-turn-issue` | PO | File the pass-turn and status issue | — | — |

**Done when:** every issue above is done, and each command named in them can be run from the web app over both transports.

**Closed issues:**

- [x] `FE_S28_02_play-sheet-rest-consume` Rest and use items on the character in play (#538, 2026-12-04)
- [x] `FE_S28_03_conditions-panel` Conditions on the character in play, and their printed cards (#538, 2026-12-04)
- [x] `FE_S28_04_spellbook-cast-and-learn` Cast, learn, craft, and research spells (#538, 2026-12-04)
- [x] `FE_S28_05_attack-sequences-ammunition-actions` Attack sequences, ammunition, and the AP budget (#538, 2026-12-04)
- [x] `FE_S28_06_stances-overwatch-party-support` Stances, overwatch, summon orders, sharing, and the phase cycle (#538, 2026-12-04)
- [x] `FE_S28_07_gm-hazards-loot-economy` Hazards, loot, and trade for the GM (#538, 2026-12-04)
- [x] `PO_S28_01_file-frontend-parity-issues` File the frontend parity issues (#538, 2026-12-04)
- [x] `PO_S28_08_close-landed-parity-issues` Close the parity issues that landed through one pull request (#539, 2026-12-04)
- [x] `PO_S28_10_file-pass-turn-issue` File the pass-turn and status issue (#575, 2026-12-09)
- [x] `PO_S28_12_file-spellbook-page-issue` File the spellbook page and cast list issue (#576, 2026-12-09)
- [x] `PO_S28_15_file-conditions-panel-issues` File the conditions panel issues (#578, 2026-12-09)
- [x] `QA_S28_16_fix-stale-e2e-specs` Fix the e2e specs the stat tiles, the creation rail, and the pool bar left stale (#580, 2026-12-09)
- [x] `FE_S28_09_pass-turn-and-status` Pass a turn on the play sheet, and show what a turn or a rest changed (#583, 2026-12-09)
- [x] `BE_S28_13_condition-duration-on-apply` A condition holds its duration from the moment it is applied (#591, 2026-12-10)
- [x] `FE_S28_11_spellbook-page-and-cast-list` A spell list with a cast button on the play sheet, and a spellbook page for the rest (#600, 2026-12-10)
