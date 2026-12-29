# GD_S17_08_firearm-perk-ladders Firearm perk ladders: pistols, long guns, and the blunderbuss

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** three gun lines named by weapon properties, reusing `prerequisite.weapon` of GD_S17_07, and the scatter rule ([combat.md#scatter-weapons](../core/combat.md#scatter-weapons), [weapons.md](../modules/weapons.md#gun-lines-gd_s17_08)). [V 2026-12-09, `run_tests.py` 40 files, `go test ./...`, `validate.py`]
  - **Which gun:** a pistol is a gun with `light`; a long gun a two-handed gun without `scatter`; the blunderbuss carries the new `scatter` property. **The arquebus is the rifle:** no `rifle` base is added, so Bound Rifle (GD_S17_11) copies the arquebus. [A]
  - **The scatter rule:** `combat` takes `cone_distance` and `choke`. A scatter shot is an `area` attack; a creature past the cone (`scatter_cone` 3 in `combat/pipeline.json`, plus `scatter_cone_length` modifiers) is `outside`; a choked shot (flag `tight_choke`) is `single` at +1 damage die (`dice_bonus`), refused without the flag. The reference and the Go core agree on the vectors (a cone of 2 and 3 units hits, 4 is outside, Wide Mouth makes 4 a hit, Tight Choke at 9). The cone's own modifiers are not read by the attack roll.
  - **Perks:** pistol (Brace of Pistols 4, Barrel to the Ribs 8, Hip Shot 12 now pistol-only, Reversed Grip 14, Practiced Ramrod 20), long gun (Shoulder Brace 6, Ball Through Plate 10 / 16 / 22, Through and Through 14, and the shared Still Hunter, which gains a long-gun crit-window modifier), blunderbuss (Tight Choke 6, Powder Kick 10, Wide Mouth 16, Breach Load 20), and Hot Loads (12, any gun).
  - **Builds:** a build may name the weapon it plays with (`weapon` `{ skill, carries }`), so the Gunslinger can take the now pistol-only Hip Shot: it plays a flintlock pistol. `build_reference` passes it to `take_perk` as the held weapon.
  - **One property list:** the weapon properties are a single `weaponProperty` definition in `schema.json`, which the weapon rows, a perk's held-weapon prerequisite, and a maneuver's weapon filters reference, so a typo in a weapon row fails validation. Before, the weapon's `properties` was a free string array and the list was copied in three places. [V 2026-12-09, `validate.py` rejects `ligth` on the flintlock pistol]
- **Differences from the issue:**
  - Only the cone and Tight Choke and Wide Mouth are pinned by vectors; the other perks' numbers sit on `pending` modifier targets, as in GD_S17_07. [U]
  - Through and Through's carry, Powder Kick's push, Reversed Grip's blunt strike, Barrel to the Ribs' no-opportunity-attack, and Breach Load's and Hot Loads' bursts need rules no command has yet. [U]
  - A scatter weapon bypasses the elemental-round path in `combat` (Go): scatter charges burst along the cone is Breach Load's later work. [U]
- **Open:** the long-gun line has three perks of its own and counts Still Hunter as its fourth. [A]
- **Risk:** this branch is built on `GD_S17_07_bow-perk-ladders` (it needs its prerequisite field and the pipeline file), so it merges after it.
