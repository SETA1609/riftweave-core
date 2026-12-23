# Printouts

Modified: 2026-12-04

The `print` command renders a printable page from the data (APP-11), so a printed number is the
number the rules compute and a rule change is a rebuild, not an errata pass. It is an adapter like
`session`: every number on a page comes from another command's result (`derived`,
`progression read_skill`, `modifiers`, `monster_sheet`), never from a formula of its own.

```
input    kind: sheet | spell | spells | monster | npc | condition, and that kind's field below
result   title, html: one self-contained page (inline CSS, no script), ready to print
```

| `kind` | Input | The page shows |
| --- | --- | --- |
| `sheet` | `actor`, a stored actor, and `state` | attributes; every derived stat with the actor's modifiers; each raised skill (one the sheet writes, as M5-49's light sheet allows) with its **target**, the skill plus the actor's modifiers on it, so a player only checks `roll <= target`; perks with their rank; known spells |
| `spell` | `spell`, a spell key or a spell row | its [spell card](#spell-cards) |
| `spells` | `spells`, a list of keys and rows | one sheet of [spell cards](#spell-cards), nine to a page |
| `monster` | `monster`, a composed monster row (as `monster_sheet` takes), and `label` | level, attributes, HP, MP, AP, evasion, each attack with its **to-hit** (the skill it rolls with: `unarmed` for a natural weapon, the carried weapon's skill otherwise, read as `monster_sheet` reads it) and dice, and its resistances |
| `monster` | `custom`, a GM's own row, instead of `monster` | the same block for the [composed row](#custom-monsters-and-npcs), with its innate effects and spells |
| `npc` | `npcs`, each a stored actor and a `label` | a short [NPC block](#custom-monsters-and-npcs) each |
| `condition` | `condition`, a condition key | label, description, what applies and removes it, stacking, and its modifiers |

The actor's modifiers are the ones a session fills ([sessions.md](sessions.md#what-the-actor-brings-to-a-step-app-13)):
perks at their rank, then held modifiers. A target on the sheet is `modifiers` applied to the
skill's value with the modifiers on that skill, the same stacking any command uses. Each printed
number carries a `data-` attribute naming what it is (`data-target="blades"`, `data-stat="hp"`,
`data-to-hit="bite"`), so a test reads the page and compares it with the command that computes
the number. PDF is the browser's print: the page sets `@page` and print CSS. [A]

[V 2026-11-14, `go test ./core`: a sheet's targets and derived stats, a stat block's to-hit and
evasion, and a spell and a condition card each match the command that computes them]

A natural weapon's dice are not printed: they move with the creature's size, a rule the Go core
does not hold yet, so the stat block names the weapon and its type and leaves the dice to the row. [A]

## Spell cards

A spell prints as a card that cuts from a page (BE_S09_05): poker size, 63 × 88 mm, three by
three on A4 or letter [A]. The player's whole spell list is `spells` with the actor's known keys.

```
+---------------------------+
| Meteor                    |
| skill            red_magic|
| level                   24|
| mana                    94|
| cast threshold          94|
| delivery              area|
| defense      dodge or block|
| duration              10 s|
| ------------------------- |
| · damage fire 50 · area · radius 4        |
| · burn 4 · area · radius 4 · 10 s         |
+---------------------------+
```

| Line | From |
| --- | --- |
| skill, level | the row: `<color>_magic`, `level` |
| mana, cast threshold | the `spellcraft` formula on the effects, a summon block priced as its effect ([casting.md](../core/casting.md#spellcraft)); the card's cast threshold is the one before any discount |
| delivery, defense | `single` and `area` say **dodge or block**; a save says `save:` and its attribute or skill ([casting.md](../core/casting.md)) |
| duration | the longest effect duration, or `instant` when none has one [A] |
| concentration, reagents | only when the spell has them |
| effects | one line each: effect, parameter, magnitude, target, radius, seconds |

A card holds five effect lines. A longer spell continues on a second card with the same header,
numbered `(1/2)`, `(2/2)`; the font never shrinks. [A] The description is not on the card [A].

**A spell row** (made in the spell editor, or from a module) is checked first as `author` checks
it ([authoring.md](authoring.md)); one with problems does not print, and the error lists them.
Warnings do not stop it. The row must be composed: a row written as a `base` with overrides and
no effects of its own is refused [A].

[V 2026-12-04, `go test ./core`: a core and an authored spell's mana and threshold match the
formula, ten cards make two pages, eight effects make two cards, and a bad ref is refused; a
sample sheet rendered in Chromium puts nine cards on one A4 page with none overflowing]

## Custom monsters and NPCs

**A GM's monster** (BE_S09_07) is a row as the files of `monsters/` write one: flat, or a `base` (a
creature type or a core monster) with `templates` and `overrides`. It is composed and checked
before anything is printed, listed, or saved, and a row with problems is refused with all of
them:

- every `core:` reference it writes names a row;
- it composes as [composition.md](../core/composition.md) and
  [monsters.md](../modules/monsters.md) say: the base exists, a derived monster states its
  level, one template per slot, and no override equals what it inherits;
- the composed row passes `monster.schema.json`, and its level is at most `max_level`.

The stat block's numbers are `monster_sheet`'s on the composed row, its perks included. A
monster's damage reduction is the block's resistances. The innate effects print as the row
writes them [A]. A GM's monster may be built on a core monster, not on another of the GM's own
[A].

**The GM's list** is the rows an app keeps: `bestiary` takes them as `custom`, names each
`custom:monster/<key>`, lists them after the monsters a view asks for, and reveals them like any
other ([bestiary.md](bestiary.md)). One travels as a file of kind `monster`
([files.md](files.md)).

**An NPC** is a character the GM owns. It prints in full as `sheet`, or short as `npc`: its
level, attributes, HP, MP, AP, evasion, raised skills with their targets, a to-hit for each
weapon in a hand (`unarmed` with none), and its spells by key. Several blocks share a page.
Targets take the actor's modifiers, as on the sheet.

[V 2026-12-04, `go test ./...`: a custom monster's attributes, HP, evasion, and to-hit equal
`monster_sheet`'s; four broken rows are refused; an NPC block's HP, AP, and to-hit equal the
sheet's. All 59 core monsters composed by the Go code equal `validate.py`'s, in a one-off
comparison]

## Printing a character

A sheet prints the character as it is now, or fresh (BE_S09_03). `state` picks which:

- **`current`** (the default) is the session's state: next to each maximum, the HP, mana, and
  stamina left (`data-current="hp"`), the held conditions with their stacks
  (`data-condition="frightened"`), the held modifiers with their source and how long they have
  run, and the gear with its quantity, material, and the slot it is worn in
  (`data-item="core:weapon/shortsword"`). Every skill target takes the perks and the held
  modifiers, as a session step reads them ([sessions.md](sessions.md#what-the-actor-brings-to-a-step-app-13)).
- **`fresh`** is the same character for a new table: its perks, skills, spells, and gear stay; its
  conditions and held modifiers go, and the HP, mana, and stamina left are the maximums.

A condition's own modifiers reach a printed number only as a session holds them, in `modifiers`;
the sheet does not apply a condition a second time. [A]

**The human CLI** prints from the character list: `w` on a character asks for a file (the
character's name with `.html` by default; add ` --fresh` after the path for a fresh sheet), runs
`print` on the character as saved, and says where it wrote the page. Open the file in a browser to
print it or save it as PDF.
[V 2026-11-21, `print_test.go` in core and in `cmd/riftweave`]

**The browser** prints from the sheet (the character in play) and from each row of the character
list (the character as saved): **Print** and **Print fresh** run `print` with the stored actor and
`state`, and open the page in a new tab with the browser's print dialog, so a PDF is the browser's
own and the core in the page prints offline (`printPage` and `sheetPrint` in
`frontend/src/app/files.ts`, FE_S09_04). [V 2026-11-23, `e2e/print.spec.ts` over HTTP and
WebAssembly: the wounded fixture prints 41 of 71 HP, Blades 34, and burning; fresh prints 71 and no
condition]
