# GD_S17_07_bow-perk-ladders Bow perk ladders: the longbow and the shortbow

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** two bow ladders, each from level 4 to 24, split by the one weapon property that sets the longbow apart, `heavy` ([weapons.md](../modules/weapons.md#bow-lines-gd_s17_07)).
  - **The held-weapon prerequisite:** `prerequisite.weapon` `{ skill, allow_properties, deny_properties }` on a feature. `take_perk` reads `actor.weapon` `{ skill, properties }` and reports a miss as `{ needs: "weapon", skill, ... }`; an actor with no weapon fails it. `validate.py` fails a perk whose skill no weapon base uses, or whose property mix no weapon base meets (`check_weapon_prerequisites`). The property field is `allow_properties`, because a field named `properties` trips the casing check. [V 2026-12-09, `test_weapon_prerequisites.py`, the progression vectors]
  - **Longbow line:** Full Draw (4), Bodkin Point (8 / 14 / 20, 25 / 50 / 75% armor pierce), Arrow Storm (12), Far Mark (18), Heart Seeker (24). **Shortbow line:** Loose and Step (4), Quick Nock (8), Two on the String tier 2 (12), Parting Shot (14), Running Archer (18), Three on the String (24). Two on the String becomes a two-tier perk (`rank_levels` `[6, 12]`); tier 1 is unchanged.
  - **The moved longbow:** `moved_heavy_attack` (-10) in `combat/pipeline.json`, applied to a ranged attack with a `heavy` weapon when `moved` is set. [V 2026-12-09, combat vectors]
  - **Arrow Storm:** an `attack_sequence` maneuver: all the AP left (at least attack + 2, so 5 with a bow), 5 strikes at -20 and 5 rounds, `area` radius 2, `range_band` long, a `heavy` weapon. The caller names a target for every strike, and every foe given (the creatures in the zone) must be named at least once. The result carries `zone`. [V 2026-12-09, attack_sequence vectors]
  - **Python and Go both:** the vectors run in both, so the reference, the Go core, the `progression` and `attack_sequence` contracts, and the generated API types change together.
- **The generic `bow` base names its skill:** the template (not an item, no row uses it as a base) had no `skill`, while every other weapon base has one; it now names `core:skill/bows`. No behavior changes. [V 2026-12-09, `validate.py` and the tests pass]
- **Differences from the issue:**
  - The perks' numbers (Full Draw's STR cap, Bodkin's pierce, Far Mark's range, Heart Seeker's dice, Loose and Step, Quick Nock, Parting Shot, Running Archer, Three on the String, Split Nock's -10) are modifiers on new `pending` targets: no consumer reads them yet, so no vector pins them. Only the prerequisite, the moved penalty, and Arrow Storm are pinned. [U]
  - The moved penalty is read by `combat` only; `attack_sequence` strikes do not pass `moved` yet. [U]
  - Arrow Storm's spread of strikes over the creatures is the caller's (`targets`), as Split Nock's.
- **Open:** every number is an [A] from the issue; Heart Seeker's "doubles its damage dice once more" has no rule to run on yet.
- **Risk:** a bow with `heavy` that is not a longbow (a future ballista bow) joins the war archer line; the property is the contract.
