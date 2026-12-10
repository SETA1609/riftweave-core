### BE_S08_26_player-spell-list A character's spells with their cost, and the spells it researched (backend)
- Added: `spellcraft list`: each known spell's cast AP, the mana it costs this caster, and its cast threshold, the same numbers `casting` spends.
- Fixed: a session writes a successful `spellcraft research` to the actor's known effects, so it replays and exports.
