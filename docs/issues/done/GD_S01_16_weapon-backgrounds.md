#### GD_S01_16_weapon-backgrounds A background for every weapon skill
- Status: done
- Merged: #638, 2026-12-13
- Priority: high
- Needs: GD_S01_15_flat-background-bonuses
- Modified: 2026-12-11
- Do: Owner decision, 2026-12-11 (PO_S01_17): with no trained-skill choice, a player who wants a weapon picks a background that raises it. Today no background raises blunt, piercing, unarmed, crossbows, guns, or throwing weapons [V 2026-12-11, `backgrounds/core.json`]. Add hybrid backgrounds, each one weapon skill and two others, at today's 12/10/8 (or the size GD_S01_15 settles):
  | Background | Bonuses | Category |
  | --- | --- | --- |
  | `pit_fighter` | unarmed 12, athletics 10, intimidation 8 | martial |
  | `town_watch` | blunt 12, shields 10, investigation 8 | martial |
  | `gunner` | guns 12, engineering 10, repair 8 | martial |
  | `caravan_guard` | crossbows 12, animal_handling 10, survival 8 | martial |
  | `knife_thrower` | throwing_weapons 12, sleight_of_hand 10, athletics 8 | roguish |
  | `duellist` | piercing 12, deception 10, insight 8 | martial |
  - Names, categories, and numbers are a starting proposal [A]; the GD may change them. Use the categories `backgrounds/core.json` already uses.
  - **Each also has** a description, starting equipment with its weapon (from the equipment that exists), suggested tag skills, and a source, as the other backgrounds have.
  - **Magic colors:** orange, yellow, blue, indigo, violet, and black magic still have no background. That is a later issue [U].
- Keys: six backgrounds in `backgrounds/core.json`
- Files: ~5 (ruleset/data/backgrounds/core.json, docs/modules/backgrounds.md, ruleset/tests/vectors/ (a creation vector per new weapon), docs/decisions/GD_S01_16_weapon-backgrounds.md, changes/)
- See: docs/issues/open/GD_S01_15_flat-background-bonuses.md, docs/modules/backgrounds.md
- Done when: every combat weapon skill (blades, blunt, piercing, unarmed, shields, bows, crossbows, guns, throwing_weapons) is raised by at least one background; every background has at least three bonuses; `validate.py` and the creation vectors pass in Python and Go.
