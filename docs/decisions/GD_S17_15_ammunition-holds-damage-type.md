# GD_S17_15_ammunition-holds-damage-type A round overrides the damage type; the weapon still holds it

Date: 2026-12-17
Modified: 2026-12-23

- **Decision (owner, 2026-12-17, reversing the 2026-12-09 request):** the weapon holds a ranged shot's damage type, and a round only **overrides** it. A ranged base keeps `weapon.damage.type`; a plain round (arrows, bolts, bullets, scatter, stones) names no `damage_type`, so its shot is the weapon's; a row that sets `ammunition.damage_type` replaces the type for that shot (the elemental rounds of GD_S17_04 already do). [V 2026-12-17, vectors `ammunition type:` in `combat.json`]
- **Why:** if the round were the only holder, every ammunition row would have to carry a type, a weapon fired with no round named would have none, and a later store-bought, special, or summoned round (GD_S17_11's Bound Ammunition) could only differ by restating it. As an override, a row says only what it changes, and the weapon is never typeless. Other systems do the same: 5e and PF2e keep the type on the weapon and let special ammunition add to it; GURPS and Shadowrun let ammunition change it [A, from memory].
- **What this branch kept:** the vectors (a plain arrow keeps the weapon's piercing; the same bow with a fire round does fire; a thrown axe keeps its own type and fires no round) and the rule in [combat.md#ammunition](../core/combat.md#ammunition).
- **What it dropped:** the first version's default round per kind holding the type, `damage.type` removed from the ranged bases, the "needs a round or a damage type" refusal, `ammunition_type.py`, and the schema and contract changes. None of it merged, so nothing is breaking.
- **Open:** [A] replace, not add: a fire round's shot is fire only, so piercing resistance does not apply to it. [U] The damage-type triangle (GD_S15_09) reads the shot's type, which is the round's when it overrides.
