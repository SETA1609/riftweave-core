### BE_S30_01_game-log The game log: a readable line for every roll and step (backend)
- Added: the `session` operation `log`: each step of a session as an entry (who acted, an attack, a check, a cast, an encounter turn, or another step, with its roll, target, outcome, and a locale key with its values), filtered by actor, kind, and the last n; `common.json#/definitions/log_entry`.
