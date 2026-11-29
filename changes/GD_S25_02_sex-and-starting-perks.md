### GD_S25_02_sex-and-starting-perks Sex and the starting perk as creation rules
- Added: the `creation` block of `progression/core.json` gains `sexes` (male, female), `sexless_creature_types` (construct, undead, elemental, ooze, plant: read as none, "it"), and `starting_perks` (0), with the modifier target `starting_perks`.
- Changed: a human's *Ambition* adds a starting perk (a normal perk whose prerequisites the character meets) instead of a creation perk, so a human takes up to 2 creation perks like anyone else.
- Removed: the `creation_perks` modifier target, which no core row names any more (breaking).
