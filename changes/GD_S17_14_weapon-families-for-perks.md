### GD_S17_14_weapon-families-for-perks Weapon families: a perk names a pistol or a long gun once
- Added: a `weapon_families` table (pistol, long gun, blunderbuss), and `prerequisite.weapon` may name a family instead of a skill and properties; the twelve gun perks do. A weapon's family is computed from its skill and properties, never stored on a weapon row.
- Changed: a refused perk names the family (`{ needs: weapon, family: pistol }`).
- Changed: a weapon requirement's `with_properties` and `without_properties` are now `allow_properties` and `deny_properties`.
