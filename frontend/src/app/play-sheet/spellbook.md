# spellbook.ts

Modified: 2026-12-10

`rw-spellbook` (FE_S28_11), on the play sheet: the list of the spells the character knows, each with its mana cost and a Cast button. Learning, research, and crafting are on the spellbook page (`play/spellbook`), linked from this card when `linked` is set. It emits session steps; the play sheet runs, saves, and shows them.

- **The rows** are the actor's `spells`, in catalog order. Each row shows the spell's label and color, and the mana the core gives for it from one `author check` of all the rows. A spell the core gives no mana for shows no mana.
- **One roll, one armor, one shield** serve every row. "Roll" writes a random d100 into the roll field first.
- **Cast** sends the roll, the actor's flags and perks, its inventory as the reagents carried, and the armor and shield the player picks. The skill is `<color>_magic`, read from the core by `progression read_skill` (`casterSkills`), since the session sends only the written skills. The session fills mana and writes it back. Not sent: a target, a concentration, summons, or a count roll, so a spell that needs one is refused by the core with its message. [A]
- **No spell known** shows one line instead of the list.

References: [casting.md](../../../../docs/core/casting.md).
