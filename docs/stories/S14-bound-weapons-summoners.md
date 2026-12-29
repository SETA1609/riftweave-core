# S14 Bound weapons and summoners

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S14 Bound weapons and summoners

**Goal:** Bound weapons work like other weapons, and the three summoner styles have their perks.

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the `casting` and `command_summons` vectors make and order summon records in Python and Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave casting` for a summon spell returns `summoned` records with hp and initiative.
3. **Page:** `./scripts/app.sh`, then the arena page: a summoner's summons sit on the board, up to four, each with its own turn.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "casting|summon|arena"}`; the QA_S06_12 playtests replay through `execute`.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S06_01_bound-weapon-materials` | GD | Bound weapons have a material, perks, and enchants | M3-09 | M3-02, M3-06 |
| `GD_S06_02_bonded-summoner-perks` | GD | Bonded summoner perks: an active summon empowers its caster | M3-21 | M3-10, M3-14, M3-20 |
| `GD_S06_03_commander-summoner-perks` | GD | Commander summoner perks: the caster spends turns to drive their summons | M3-22 | M3-10, M3-14, M3-20 |
| `GD_S06_04_hybrid-summoner-perks` | GD | Hybrid summoner perks: a spellblade or arcane archer fights beside their summons | M3-23 | M3-10, M3-14, M3-20 |
| `PO_S06_05_file-summons-as-entities` | PO | File the summons-as-entities issues | — | — |
| `GD_S06_06_summon-entity-rules` | GD | A summon is a record with an owner, and a minion is the same record (rules) | — | — |
| `DE_S06_07_summon-record-schema` | DE | The summon record in the contract and the session | — | GD_S06_06_summon-entity-rules |
| `BE_S14_07_casting-makes-summon-records` | BE | A cast makes summon records, and the limit counts them (backend) | BE_S06_08_casting-makes-summon-records | GD_S06_06_summon-entity-rules, DE_S06_07_summon-record-schema |
| `BE_S14_08_commanding-and-bonds-on-records` | BE | `command_summons` and the bonded rules read the owner's records (backend) | BE_S06_09_commanding-and-bonds-on-records | BE_S14_07_casting-makes-summon-records |
| `BE_S14_09_arena-summon-fighters` | BE | A summon is a fighter in the arena, with its own initiative (backend) | BE_S06_10_arena-summon-fighters, BE_S08_38_arena-summon-fighters | BE_S14_07_casting-makes-summon-records, BE_S08_36_arena-fighters-from-actor-and-monster, BE_S12_09_arena-party-fighters-from-actors |
| `FE_S14_10_arena-summon-board` | FE | The arena board shows the player's summons, up to four, each with its own turn (frontend) | FE_S06_11_arena-summon-board, FE_S08_39_arena-summon-board | BE_S14_09_arena-summon-fighters, FE_S12_07_arena-page, BE_S14_08_commanding-and-bonds-on-records |
| `QA_S14_11_arena-summoner-playtests` | QA | Arena playtests of the three summoner styles and the minion spells | QA_S06_12_arena-summoner-playtests, QA_S08_40_arena-summoner-playtests | BE_S14_09_arena-summon-fighters, BE_S14_08_commanding-and-bonds-on-records, QA_S12_08_arena-prose-playtests, FE_S14_10_arena-summon-board |

**Delivery:** Core. GD_S06_06 and DE_S06_07 define the record. BE_S06_08, BE_S06_09 and BE_S06_10 use it in casting and the arena. FE_S06_11 shows it. QA_S06_12 verifies the turn and dismissal before companions. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Done when:** every issue above is done, and vectors pin a bound weapon's material and enchant, and one perk of each summoner style.

**Closed issues:**

- [x] `GD_S06_01_bound-weapon-materials` Bound weapons have a material, perks, and enchants (#248, 2026-11-19)
- [x] `GD_S06_02_bonded-summoner-perks` Bonded summoner perks: an active summon empowers its caster (#249, 2026-11-19)
- [x] `GD_S06_03_commander-summoner-perks` Commander summoner perks: the caster spends turns to drive their summons (#251, 2026-11-19)
- [x] `GD_S06_04_hybrid-summoner-perks` Hybrid summoner perks: a spellblade or arcane archer fights beside their summons (#252, 2026-11-19)
- [x] `PO_S06_05_file-summons-as-entities` File the summons-as-entities issues (#667, 2026-12-16)
- [x] `GD_S06_06_summon-entity-rules` A summon is a record with an owner, and a minion is the same record (rules) (#681, 2026-12-16)
- [x] `DE_S06_07_summon-record-schema` The summon record in the contract and the session (#697, 2026-12-21)
