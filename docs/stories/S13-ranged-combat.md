# S13 Ranged combat

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S13 Ranged combat

**Goal:** Ranged weapons spend ammunition, the bow, the crossbow, the gun, and thrown weapons each have their own perk ladder, and the ranged builds take them to level 30.

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; every ranged build passes the legality test to level 30; the ranged vectors pass in Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave attack_sequence` shoots, spends a round, and reloads.
3. **Page:** `./scripts/app.sh`, then `/play/attack`: a shot spends ammunition, a reload costs AP, a grenade bursts.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "ammunition|attack"}`; `execute` a shot and a reload, and the numbers match step 2.

**Checked:** not yet

**Delivery:** Core. Use the same loadout and seed for `attack_sequence`, the S15 attack form and an MCP plan. Compare ammunition, AP and damage type after a shot and a reload. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S17_01_file-ranged-combat-issues` | PO | File the ranged combat issues | — | — |
| `GD_S17_02_ammunition-items-and-reloading` | GD | Ammunition items, the reload action, and recovering spent ammunition | — | — |
| `GD_S17_03_thrown-grenades` | GD | Grenades: thrown flasks with a fixed area damage | — | — |
| `GD_S17_04_elemental-bolts-and-bullets` | GD | Elemental bolts and bullets: a grenade's burst at the weapon's damage | — | GD_S17_02_ammunition-items-and-reloading, GD_S17_03_thrown-grenades |
| `GD_S17_05_ranged-full-attack` | GD | The full attack and the extra-strike perks with ranged weapons | — | GD_S05_01_loadout-attacks-melee-ladders, GD_S17_02_ammunition-items-and-reloading |
| `GD_S17_06_ranged-maneuvers` | GD | Ranged maneuvers: the split nock, the held breath, pinning fire, and the trigger watch | — | GD_S05_03_defense-perk-ladders, GD_S17_02_ammunition-items-and-reloading |
| `GD_S17_07_bow-perk-ladders` | GD | Bow perk ladders: the longbow and the shortbow | — | GD_S17_05_ranged-full-attack, GD_S17_06_ranged-maneuvers |
| `GD_S17_08_firearm-perk-ladders` | GD | Firearm perk ladders: pistols, long guns, and the blunderbuss | — | GD_S17_04_elemental-bolts-and-bullets, GD_S17_07_bow-perk-ladders |
| `GD_S17_09_crossbow-thrown-perk-ladders` | GD | Crossbow and thrown-weapon perk ladders | — | GD_S17_08_firearm-perk-ladders |
| `GD_S13_07_ammo-scavenging-perks` | GD | Ammunition scavenging perks: more ammunition from the field and from loot | GD_S17_10_ammo-scavenging-perks | GD_S17_09_crossbow-thrown-perk-ladders, DE_S11_09_base-perk-schema |
| `GD_S13_08_bound-ranged-weapons-ammo` | GD | Bound crossbow, pistol, and rifle, and the Bound Ammunition spell | GD_S17_11_bound-ranged-weapons-ammo | GD_S06_01_bound-weapon-materials, GD_S17_04_elemental-bolts-and-bullets, GD_S13_07_ammo-scavenging-perks, DE_S11_09_base-perk-schema |
| `GD_S13_09_ranged-builds-new-ladders` | GD | The ranged builds take the ranged ladders, and the skirmisher and the thrower | GD_S17_12_ranged-builds-new-ladders | M5-61, GD_S13_10_ranger-switch-mixed-ladders |
| `GD_S13_10_ranger-switch-mixed-ladders` | GD | Ranger ladders: switching between bow and blade, and the mixed hand | GD_S17_13_ranger-switch-mixed-ladders | GD_S13_08_bound-ranged-weapons-ammo, DE_S11_09_base-perk-schema |
| `GD_S17_14_weapon-families-for-perks` | GD | Weapon families: a perk names a pistol or a long gun once | — | GD_S17_07_bow-perk-ladders, GD_S17_08_firearm-perk-ladders |
| `GD_S17_15_ammunition-holds-damage-type` | GD | Ammunition holds the damage type of a ranged shot | — | GD_S17_04_elemental-bolts-and-bullets, GD_S17_09_crossbow-thrown-perk-ladders |
| `PO_S17_02_file-weapon-family-issues` | PO | File the weapon family, ammunition type, and damage-type triangle issues | — | — |
| `QA_S13_11_verify-ranged-combat` | QA | Verify ranged combat across the page and servers | QA_S17_16_verify-ranged-combat | — |

**GitHub:** story [#274](https://github.com/SETA1609/riftweave-core/issues/274); tasks [`PO_S17_01_file-ranged-combat-issues` #358](https://github.com/SETA1609/riftweave-core/issues/358), [`GD_S17_02_ammunition-items-and-reloading` #359](https://github.com/SETA1609/riftweave-core/issues/359), [`GD_S17_03_thrown-grenades` #360](https://github.com/SETA1609/riftweave-core/issues/360), [`GD_S17_04_elemental-bolts-and-bullets` #361](https://github.com/SETA1609/riftweave-core/issues/361), [`GD_S17_05_ranged-full-attack` #362](https://github.com/SETA1609/riftweave-core/issues/362), [`GD_S17_06_ranged-maneuvers` #363](https://github.com/SETA1609/riftweave-core/issues/363), [`GD_S17_07_bow-perk-ladders` #364](https://github.com/SETA1609/riftweave-core/issues/364), [`GD_S17_08_firearm-perk-ladders` #365](https://github.com/SETA1609/riftweave-core/issues/365), [`GD_S17_09_crossbow-thrown-perk-ladders` #366](https://github.com/SETA1609/riftweave-core/issues/366), [`GD_S13_07_ammo-scavenging-perks` #367](https://github.com/SETA1609/riftweave-core/issues/367), [`GD_S13_08_bound-ranged-weapons-ammo` #368](https://github.com/SETA1609/riftweave-core/issues/368), [`GD_S13_09_ranged-builds-new-ladders` #369](https://github.com/SETA1609/riftweave-core/issues/369), [`GD_S13_10_ranger-switch-mixed-ladders` #370](https://github.com/SETA1609/riftweave-core/issues/370).

**Done when:** every issue above is done, the combat vectors cover a shot that spends ammunition, a reload, a grenade, an elemental bolt's burst, a ranged full attack, a mixed-hand attack, a weapon swap, and each ranged maneuver, and every ranged build passes the legality test from creation to level 30 without a filler perk from the magic table.

**Closed issues:**

- [x] `PO_S17_01_file-ranged-combat-issues` File the ranged combat issues (#244, 2026-11-18)
- [x] `GD_S17_02_ammunition-items-and-reloading` Ammunition items, the reload action, and recovering spent ammunition (#445, 2026-11-23)
- [x] `GD_S17_03_thrown-grenades` Grenades: thrown flasks with a fixed area damage (#456, 2026-11-23)
- [x] `GD_S17_05_ranged-full-attack` The full attack and the extra-strike perks with ranged weapons (#457, 2026-11-24)
- [x] `GD_S17_04_elemental-bolts-and-bullets` Elemental bolts and bullets: a grenade's burst at the weapon's damage (#480, 2026-11-25)
- [x] `GD_S17_06_ranged-maneuvers` Ranged maneuvers: the split nock, the held breath, pinning fire, and the trigger watch (#479, 2026-11-27)
- [x] `GD_S17_07_bow-perk-ladders` Bow perk ladders: the longbow and the shortbow (#567, 2026-12-09)
- [x] `GD_S17_08_firearm-perk-ladders` Firearm perk ladders: pistols, long guns, and the blunderbuss (#572, 2026-12-09)
- [x] `PO_S17_02_file-weapon-family-issues` File the weapon family, ammunition type, and damage-type triangle issues (#573, 2026-12-09)
- [x] `GD_S17_14_weapon-families-for-perks` Weapon families: a perk names a pistol or a long gun once (#582, 2026-12-09)
- [x] `GD_S17_09_crossbow-thrown-perk-ladders` Crossbow and thrown-weapon perk ladders (#590, 2026-12-09)
- [x] `GD_S17_15_ammunition-holds-damage-type` Ammunition holds the damage type of a ranged shot (#683, 2026-12-17)
