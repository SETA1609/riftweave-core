# Character templates

Owner request, 2026-11-20 (GD_S20_05). A character can take on a **template** later in play, such
as a lich, a vampire, or a werebeast. A template improves the base: it adds attributes, skills,
pools, and perks on top of what the character already is, and it comes off again. It is a row of
`ruleset/data/character_templates/core.json` (`core:template/<key>`), with its own
schema, `character_template.schema.json`.

```
template      key, label, description
  slot        nature (element and power as well, where a row needs them): the slot it fills, as a monster's
  family      one held template per family: undeath (lich, vampire, revenant), lycanthropy (werebeasts)
  prerequisite?  { level, perks[] }, as a perk's
  attributes  { ability: n }   added to the attribute; a missing one counts 0, and the sum may pass 10
  skills      { core:skill/<key>: n }   added to the skill, where a sheet reads it
  modifiers[] modifiers on the derived keys (hp, mp, sp, ap), resistances, and drawbacks, each
              with the innate origin, so origins/core.json's stacking applies
  perks[]     { perk, rank }   granted while the template is held, not counted against perks_per_level
  tags[]      the template's tags (undead, shapechanger)
  creature_type?  core:creature_type/<key>: the character also counts as it (a bane, turn undead,
              and a condition immunity read it)

a held template   { template, how }   how: granted (a GM's story or game event) or outside_rules
```

- **Applied, not baked in:** a held template is kept on the stored actor (`templates`), never
  folded into its attributes. The `derived` command takes `templates` and adds each one's
  attributes, then its modifiers and its perks' modifiers at their ranks, to the sheet. Without
  them the sheet is what it was: removing a template removes everything it gave. [A]
- **One per family:** two held templates in one family are refused, by `derived` and when a stored
  actor is checked. [A]
- **Who may take one** (owner, 2026-11-20): by the rules a player cannot pick a template; it is no
  level-up choice, and the GM grants it through a story or a game event (`how: granted`). The app
  has a checkbox, off by default, to take one anyway, for a supposed character (an NPC, a
  one-shot, a what-if build): `how: outside_rules`, so the sheet shows the character was built
  outside the rules. The checkbox lifts only the grant rule; one per family still holds. [A]
- **Validation:** `validate.py` checks that every ref resolves (skills, perks, the creature type),
  that every modifier is innate, and that each slot is one of the slots above. [A]
- **Cost:** a template costs nothing by itself; a row may carry its price as drawbacks (negative
  modifiers, a vulnerability). Whether one should also cost XP or a perk pick is open. [U]

## The names

GD_S20_13: a **base** is what a row is (a creature type, a race, a monster, an equipment base) and is
never called a template. A **template** is a layer on a base, named by the **slot** it fills; an
**override** is the row's own `overrides` object, which lands last, and is not a kind of template.

| Slot | Answers | Examples |
| --- | --- | --- |
| `element` | what it is made of | fire, frost, storm, acid, venom |
| `power` | how mighty it is | dire, elder, ancient |
| `nature` | what it became | demonic, angelic, revenant, lich, vampire, werewolf |
| `minion` | a lesser copy (monsters only) | minion |

- **One ref:** `core:template/<key>` for a monster's template and a character's alike. The slot is a
  field of the row, not a part of the ref, and a key is unique across both tables
  (`validate.py` fails a key they share), so a later issue can let a monster row name a character
  template. [A]
- **A character's template is a `nature` template held at run time.** The two differ in when they
  apply, not in what they are: a monster's is composed once, when the row is built; a character's is
  held on the stored actor and applied by `derived`, so it comes off again. Only a character's may add a
  creature type.
- **`undeath` and `lycanthropy` are families,** the groups in which one template is held at a time.
  A vampire and a werewolf are different families, so they may be held together, as before. [A]

## The undead

GD_S20_06: the first `nature` templates of the `undeath` family, so one is held at a time (a vampire and a lich are refused together). Both count as `undead`. [V 2026-12-12, `test_undead_templates.py`, the `derived` vectors]

| Template | Attributes | Pools and resistances | Drawbacks | Granted perks |
| --- | --- | --- | --- | --- |
| `lich` | INT +3, WIL +2, CHA -2; Black Magic +10 | +20 MP; cold and necrotic resistance 50 | radiant vulnerability 25 | `phylactery` |
| `vampire` | STR +2, AGI +2, CHA +2 | +20 HP, +15 SP | radiant vulnerability 25; sunlight sensitive, and the `sunlight_weakness` condition (-10 on attack rolls) | `vampiric_bite`, `fed_regeneration`, `night_sight` |

- **Pending:** the drain of the bite, the regeneration while fed, the phylactery's return, and the three resistance and vulnerability targets are written as data on pending modifier targets: no engine reads them yet, so they change no sheet number. Their sizes are placeholders. [A]
- **The numbers are checked** by the `template_power` balance check ([balance.md](balance.md#checks)): no template doubles a character's HP, MP, or SP at level 5, 10, or 20.

## Taking one on

The `character_template` command (BE_S20_08) takes a template on or off a character; in a session
it is a step that reads the actor's `templates` and writes the list back, so it replays and the
character file keeps it ([sessions.md](../backend/sessions.md#what-a-step-reads-and-writes)).

```
input   operation   take | remove
        templates   the held list before (a session fills it)
        template    core:template/<key>
        by          gm | player            needed for take
        outside_rules?                     take it anyway: held as outside_rules
output  templates   the held list after, in the order taken
```

- **take** is refused, in this order, when the ref is no template, when it is already
  held, when `by` is missing, when a player takes one without `outside_rules`, and when its family
  is already held. The GM's take is held as `granted`; a take with `outside_rules` as `outside_rules`,
  by the GM or a player. [V 2026-12-11, `character_template.json` in Python and Go]
- **remove** takes a held template off; one not held is refused. Without it, `derived` gives the
  sheet the character had before. [V 2026-12-11, an MCP session test]
- **Not yet:** a template's `prerequisite` is not checked on take, a werebeast's form change waits
  for the werebeast rows (GD_S20_07), and only `derived` reads a held template so far; `combat` and
  `casting` steps do not add its modifiers yet (BE_S20_08's decision). [U]

## Monster templates stay separate

A monster template (`monsters/templates.json`, [monsters.md](../modules/monsters.md#templates)) is
applied when a monster row is composed, in its `element`, `power`, and `nature` slots, and never
changes the monster's creature type. A character template is held at run time and comes off
again. The two keep separate tables: a GM's vampire monster is a monster row with its own numbers,
and a vampire character is a character with the `vampire` template. A later issue may let a monster
row name a character template. [A]

## Perks only a template grants

A perk a template grants and a player may not pick carries `template_only: true` in `features/core.json` (GD_S20_16): the lich's Phylactery and the vampire's Vampiric Bite, Fed Regeneration, and Night Sight. The level-up list refuses it with `{needs: template}` ([progression.md](progression.md#rules)); the template's `perks` still grant it, and `validate.py` fails a flagged perk no template grants. [V 2026-12-16]
