### GD_S17_15_ammunition-holds-damage-type Ammunition holds the damage type of a ranged shot
- Changed: the plain row of each ammunition kind holds the damage type of a ranged shot (piercing; the stone bludgeoning), and `combat` takes the type from the round, refusing a ranged shot with no round and no type.
- Removed: `weapon.damage.type` from every ranged weapon base (bows, crossbows, guns, the sling); a thrown weapon keeps its own **(breaking)**.
