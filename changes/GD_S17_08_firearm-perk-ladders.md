### GD_S17_08_firearm-perk-ladders Firearm perk ladders: pistols, long guns, and the blunderbuss
- Added: three gun lines, the pistol (Brace of Pistols, Barrel to the Ribs, Reversed Grip, Practiced Ramrod), the long gun (Shoulder Brace, Ball Through Plate in three tiers, Through and Through) and the blunderbuss (Tight Choke, Powder Kick, Wide Mouth, Breach Load), and Hot Loads for any gun. Hip Shot is now for pistols.
- Added: the `scatter` weapon property, with a cone rule in `combat` (`cone_distance`, `choke`; `cone` and `dice_bonus` in the answer), and a build's `weapon`.
- Changed: the weapon properties are one `weaponProperty` list in `schema.json`, used by the weapon, perk and maneuver schemas; a weapon row with an unknown property now fails validation.
