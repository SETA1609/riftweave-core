### GD_S17_07_bow-perk-ladders Bow perk ladders: the longbow and the shortbow
- Added: two bow ladders to level 24, the longbow line (Full Draw, Bodkin Point in three tiers, Arrow Storm, Far Mark, Heart Seeker) and the shortbow line (Loose and Step, Quick Nock, Parting Shot, Running Archer, Three on the String, and a second tier of Two on the String), and the Arrow Storm maneuver.
- Added: a perk's `prerequisite.weapon`, the held weapon by skill and properties, read by `take_perk` from `actor.weapon`, and checked by `validate.py`.
- Added: `moved_heavy_attack` (-10) on a ranged shot with a `heavy` weapon after a move, and `attack_sequence`'s `range_band` input and `zone` result.
