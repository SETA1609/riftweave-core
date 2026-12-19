### BE_S08_36_arena-fighters-from-actor-and-monster The arena builds its foes from a monster key
- Added: `arena start` takes `foes: [{ monster, count?, control? }]` and builds each foe from the monster row, as `docs/backend/sessions.md#building-the-fighters` says; identical foes from one entry are ordered by `rolls`.
- Changed: `combatants` on `arena start` needs at least 1 fighter, not 2, since the party half can stand beside foes.
