### FE_S25_11_turns-only-in-the-web-app The web app shows turns, never seconds (frontend)
- Changed: the web app shows every effect time in turns (12 seconds as 3 turns, an instant effect as instant) in the compendium, the bestiary, the spell editor, and every answer shown whole; the spell editor's duration is typed in turns.
- Added: one shared `inTurns` helper, replacing the play sheet's own.
