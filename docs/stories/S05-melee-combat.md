# S05 Melee combat

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S05 Melee combat

**Goal:** Attacks follow the loadout, and melee, stances, defence, and maneuvers have their perk ladders.

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the `combat`, `stance`, and `attack_sequence` vectors pass in Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave attack_sequence` runs a full attack and a jab with their AP.
3. **Page:** `./scripts/app.sh`, then `/play/attack`: a full attack, a stance toggle, a shield block, a trip, and a disarm each show the command's numbers.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "attack|stance"}`; `execute` a plan that toggles a stance and attacks; the numbers match step 2.

**Checked:** not yet

**Delivery:** Core. Run a fixed strike and shield block through `combat`, the S28 attack form and QA_S08_35. Compare the defense band, DR and HP before S16 adds variants. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S05_01_loadout-attacks-melee-ladders` | GD | Attacks by loadout, the jab, the full attack, and the melee perk ladders | M3-28 | M3-27, M5-67 |
| `GD_S05_02_fighting-stances` | GD | Fighting stances: toggles a perk unlocks | M3-29 | M3-27, GD_S05_01_loadout-attacks-melee-ladders |
| `GD_S05_03_defense-perk-ladders` | GD | Defense perk ladders: shields, shield bash, evasion, no armor, and armor on casting | M3-30 | M3-27, GD_S05_02_fighting-stances, M5-47 |
| `GD_S05_04_trip-and-disarm` | GD | Trip and disarm: maneuvers a perk unlocks, and rider perks that put one on every attack | M3-31 | M3-24, GD_S05_01_loadout-attacks-melee-ladders |

**GitHub:** story [#263](https://github.com/SETA1609/riftweave-core/issues/263); tasks [`GD_S05_01_loadout-attacks-melee-ladders` #291](https://github.com/SETA1609/riftweave-core/issues/291), [`GD_S05_02_fighting-stances` #292](https://github.com/SETA1609/riftweave-core/issues/292), [`GD_S05_03_defense-perk-ladders` #293](https://github.com/SETA1609/riftweave-core/issues/293), [`GD_S05_04_trip-and-disarm` #294](https://github.com/SETA1609/riftweave-core/issues/294).

**Done when:** every issue above is done, and the combat vectors cover the jab, the full attack, stances, shields, evasion, trip, and disarm.

**Closed issues:**

- [x] `GD_S05_01_loadout-attacks-melee-ladders` Attacks by loadout, the jab, the full attack, and the melee perk ladders (#253, 2026-11-19)
- [x] `GD_S05_02_fighting-stances` Fighting stances: toggles a perk unlocks (#254, 2026-11-19)
- [x] `GD_S05_03_defense-perk-ladders` Defense perk ladders: shields, shield bash, evasion, no armor, and armor on casting (#255, 2026-11-20)
- [x] `GD_S05_04_trip-and-disarm` Trip and disarm: maneuvers a perk unlocks, and rider perks that put one on every attack (#256, 2026-11-20)
