# S06 Bound weapons and summoners

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S06 Bound weapons and summoners

**Goal:** Bound weapons work like other weapons, and the three summoner styles have their perks.

**Delivery:** Core. GD_S06_06 and DE_S06_07 define the record. BE_S06_08, BE_S06_09 and BE_S08_38 use it in casting and the arena. FE_S08_39 shows it. QA_S08_40 verifies the turn and dismissal before companions. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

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
| `BE_S06_08_casting-makes-summon-records` | BE | A cast makes summon records, and the limit counts them (backend) | — | GD_S06_06_summon-entity-rules, DE_S06_07_summon-record-schema |
| `BE_S06_09_commanding-and-bonds-on-records` | BE | `command_summons` and the bonded rules read the owner's records (backend) | — | BE_S06_08_casting-makes-summon-records |

**Status:** the four perk issues are done on `development` and `main` (#248, #249, #251, #252, then #257 / #391); the summons-as-entities issues are open (2026-12-16).

**GitHub:** none. S06 was already done when the GitHub story and task issues were filed.

**Done when:** every issue above is done, and vectors pin a bound weapon's material and enchant, and one perk of each summoner style.

**Closed issues:**

- [x] `GD_S06_01_bound-weapon-materials` Bound weapons have a material, perks, and enchants (#248, 2026-11-19)
- [x] `GD_S06_02_bonded-summoner-perks` Bonded summoner perks: an active summon empowers its caster (#249, 2026-11-19)
- [x] `GD_S06_03_commander-summoner-perks` Commander summoner perks: the caster spends turns to drive their summons (#251, 2026-11-19)
- [x] `GD_S06_04_hybrid-summoner-perks` Hybrid summoner perks: a spellblade or arcane archer fights beside their summons (#252, 2026-11-19)
- [x] `PO_S06_05_file-summons-as-entities` File the summons-as-entities issues (#667, 2026-12-16)
- [x] `GD_S06_06_summon-entity-rules` A summon is a record with an owner, and a minion is the same record (rules) (#681, 2026-12-16)
- [x] `DE_S06_07_summon-record-schema` The summon record in the contract and the session (#697, 2026-12-21)
