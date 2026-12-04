# spellbook.ts

Modified: 2026-12-04

`rw-spellbook` (FE_S28_04), on the play sheet: cast a known spell, and learn, research, or craft. Laid out after the spellbook panel of the character sheet mockup, with the cost card of the spell editor mockup for crafting. It emits session steps; the play sheet runs, saves, and shows them.

- **The spells** to cast are the actor's `spells`; the ones to learn are the catalog's other spells; effects come from the catalog too.
- **The skill** of a spell or an effect is `<color>_magic`. Its value is the core's: `progression read_skill`, which gives the written value or the skill's start, since the session sends only the written skills.
- **Cast** sends the roll, the actor's flags and perks, its inventory as the reagents carried, and the armor class and shield the player picks. The session fills mana and writes it back. Not sent: a target, a concentration, summons, or a count roll, so a spell that needs one is refused by the core with its message. [A]
- **Learn** is `spellcraft learn`; the session adds the spell and its effects to the actor.
- **Research** is `spellcraft research`, with the roll. The session shows the outcome but does not write the effect to the actor [V 2026-12-04, backend/core/session.go, `writeSpellcraft`].
- **Craft** is `spellcraft craft`, a check of a recipe: the effects added to the list, with the mana and the thresholds the core returns. It changes nothing.
- **Every roll is a field.** "Roll" writes a random d100 into it first.

References: [casting.md](../../../../docs/core/casting.md).
