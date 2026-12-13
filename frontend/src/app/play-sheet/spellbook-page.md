# spellbook-page.ts

Modified: 2026-12-10

`rw-spellbook-page` (FE_S28_11), the route `play/spellbook`: the character's spells with a Cast button each (the play sheet's `rw-spellbook`, without its link), and what the sheet no longer holds: **learn** a spell not yet known, **research** an effect with a d100 roll, and **craft** a spell from effects (`rw-effect-editor` per effect, `rw-cost-card` for the core's mana and thresholds). Each is a session step (`spellcraft`), run, saved (`Saves.record`), and shown as the core answered, like the play sheet. It holds no rule; with no game in play it links to character creation.
