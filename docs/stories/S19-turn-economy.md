# S19 Turn-based action economy

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S19 Turn-based action economy

**Goal:** A turn at the table is a set of small, priced choices, as in Fallout and Divinity: Original Sin 2, not one attack or one spell. A move goes a set distance; drawing, swapping, and readying a weapon each have a cost; unspent AP either guards you or carries a little, never into a burst; a fight starts on a partial pool; perks, traits, and conditions can change the pool; a minor spell costs less AP than a major one; and initiative ties break one way everywhere.

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the `actions` and `action_menu` vectors pass in Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave action_menu` prices a move, a draw, a swap, and a guard at pool 3 and pool 4.
3. **Page:** `./scripts/app.sh`, then the action menu shows at least two choices each turn for every loadout, and passing a turn banks or guards.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "action"}`; `execute` the same menu, and the prices match step 2.

**Checked:** not yet

**Delivery:** Core. Verify individual initiative and a priced move via `encounter`, `actions`, the tracker and QA_S08_35. GD_S19_10 is tracked here under its original ID and belongs to the later S16 module check. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S19_01_file-turn-economy-issues` | PO | File the turn-based action economy issues | — | — |
| `GD_S19_02_movement-distance-per-ap` | GD | How far one move goes: squares per AP from the race's speed | — | — |
| `GD_S19_03_swap-draw-costs` | GD | Drawing, sheathing, and swapping a loadout cost AP | — | GD_S05_02_fighting-stances |
| `GD_S19_04_ready-and-opportunity-attacks` | GD | Opportunity attacks as reactions in the pipeline | — | GD_S19_02_movement-distance-per-ap, GD_S19_05_ap-bank-cap-and-guard |
| `GD_S19_05_ap-bank-cap-and-guard` | GD | Carry a little AP, and turn the rest into guard | — | — |
| `GD_S19_06_combat-start-ap` | GD | A fight starts on a partial pool | — | GD_S19_05_ap-bank-cap-and-guard |
| `GD_S19_07_ap-perks-traits-haste-slow` | GD | Perks, creation traits, and conditions that change the AP pool | — | GD_S19_05_ap-bank-cap-and-guard |
| `GD_S19_08_spell-ap-by-level` | GD | A minor spell costs less AP than a major one | — | — |
| `GD_S19_09_initiative-ties` | GD | One rule for initiative ties | — | — |
| `GD_S19_10_side-initiative-table-module` | GD | Side initiative for the table: fast foes, players, slow foes | — | GD_S19_09_initiative-ties, GD_S16_01_optional-defence-roll |

**GitHub:** story [#384](https://github.com/SETA1609/riftweave-core/issues/384); tasks [`PO_S19_01_file-turn-economy-issues` #374](https://github.com/SETA1609/riftweave-core/issues/374), [`GD_S19_02_movement-distance-per-ap` #375](https://github.com/SETA1609/riftweave-core/issues/375), [`GD_S19_03_swap-draw-costs` #376](https://github.com/SETA1609/riftweave-core/issues/376), [`GD_S19_04_ready-and-opportunity-attacks` #377](https://github.com/SETA1609/riftweave-core/issues/377), [`GD_S19_05_ap-bank-cap-and-guard` #378](https://github.com/SETA1609/riftweave-core/issues/378), [`GD_S19_06_combat-start-ap` #379](https://github.com/SETA1609/riftweave-core/issues/379), [`GD_S19_07_ap-perks-traits-haste-slow` #380](https://github.com/SETA1609/riftweave-core/issues/380), [`GD_S19_08_spell-ap-by-level` #381](https://github.com/SETA1609/riftweave-core/issues/381), [`GD_S19_09_initiative-ties` #382](https://github.com/SETA1609/riftweave-core/issues/382), [`GD_S19_10_side-initiative-table-module` #383](https://github.com/SETA1609/riftweave-core/issues/383).

**Done when:** The core issues through GD_S19_09 pass. Each turn choice has Python and Go vectors, and playtests at pools 3 and 4 show at least two choices per turn for every `attack_sequences/core.json` loadout. Verify the ledger and replay independently of S16.

**Closed issues:**

- [x] `PO_S19_01_file-turn-economy-issues` File the turn-based action economy issues (#385, 2026-11-19)
- [x] `GD_S19_02_movement-distance-per-ap` How far one move goes: squares per AP from the race's speed (#427, 2026-11-21)
- [x] `GD_S19_03_swap-draw-costs` Drawing, sheathing, and swapping a loadout cost AP (#428, 2026-11-21)
- [x] `GD_S19_05_ap-bank-cap-and-guard` Carry a little AP, and turn the rest into guard (#429, 2026-11-21)
- [x] `GD_S19_08_spell-ap-by-level` A minor spell costs less AP than a major one (#430, 2026-11-21)
- [x] `GD_S19_09_initiative-ties` One rule for initiative ties (#431, 2026-11-21)
- [x] `GD_S19_04_ready-and-opportunity-attacks` Opportunity attacks as reactions in the pipeline (#435, 2026-11-23)
- [x] `GD_S19_06_combat-start-ap` A fight starts on a partial pool (#458, 2026-11-24)
- [x] `GD_S19_07_ap-perks-traits-haste-slow` Perks, creation traits, and conditions that change the AP pool (#459, 2026-11-24)
