# FE_S25_18_play-pages-start-from-the-profile

Modified: 2026-12-28

- The playthrough does not start from the profile, although the issue says so. It replays fixed vectors with expected results, and another actor's perks change them, so the page reported "differs" for a correct core. It saves its game without choosing it. [V 2026-12-28, the e2e playthrough run from a character]
- "The sheet" is the character sheet (`play/character`) and the spellbook, not the Quick sheet, which `FE_S25_13` removes.
- A game the player starts or resumes by hand (Quick sheet, a saved game with no link to the current character) is shown until the profile changes. It is kept in memory only, so a reload returns to the profile's game. [A]
- The attack form fills the attacker's skill and luck from the game's actor, and leaves a field the player typed in.
- The pick page has no menu entry, so the screen header shows its parent's title. [U]
