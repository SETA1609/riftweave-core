# effect-editor.ts

Modified: 2026-12-10

`rw-effect-editor` (FE_S28_11): one applied effect of a spell, as `spells/core.json` writes it: the effect ref, magnitude, duration, target, and radius, and a Remove button. Shared by the spell-crafting page (`play/spell_creation`) and the spellbook page's craft card, so the two screens edit an effect with the same fields.

- **The effect** is a two-way `model`; every edit sets a new object, and fields it does not show (from a loaded row) stay.
- **Duration is typed in turns** and kept as the seconds the core counts (`withTurns`, [turns.md](../turns.md), FE_S25_11); 0 turns is instant and drops `duration`.
- **Words** are the `spells` area (`spells.effect`, `spells.magnitude`, ...), which it registers.
