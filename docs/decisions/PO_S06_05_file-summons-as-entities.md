# PO_S06_05_file-summons-as-entities File the summons-as-entities issues

Date: 2026-12-16
Modified: 2026-12-16

- **Found:** a summon is not an entity today: a spell's `summon` block adds a group ref to `caster.summons`, a minion spell adds refs to `caster.minions`, and the caller passes both lists in on every call. The stored actor, the session, and the arena hold nothing of a summon: no hit points, conditions, initiative, or owner. A summon matters to the rules only as numbers on its caster (`while_summoning`, bonded element damage, `command_summons` modifiers by name). The arena does not resolve a cast and has no summon as a fighter. [V 2026-12-16, `docs/core/casting.md#summons`, `docs/core/commanding.md`, `backend/contract/casting.json`, `docs/backend/sessions.md#the-arena`]
- **Owner decisions, 2026-12-16:** a summon is its own entity tied to its owner; minions are the same records; the arena board shows three or four of them, each with its own initiative, for the person to use.
- **Design [A]:**
  - **The record** `{id, owner, kind, group, monster, level, hp, conditions, modifiers, initiative, turns_left}`, kept in `session.summons` (and as an arena fighter with `owner` and `kind`); the stored actor does not change. Its numbers are `monster_sheet` of its monster at the caster's level, computed and not stored.
  - **Minions** are `kind: minion` records; the summon limit counts `summon` records only.
  - **The rules move to the records** (`caster.summons` as ids, `while_summoning` from a live record, `caster.summon_templates` dropped), which is a breaking change to the `casting` and `command_summons` contracts, landed with their vectors.
  - **The arena** resolves a `cast` entry of a summon spell only, adds the records as fighters, and orders them by their own initiative from the next round; the board has 4 slots (three summons with the Host perk plus one), more show as a count. The slot number is a setting.
- **Order:** rules (`GD_S06_06`) first, then schema (`DE_S06_07`), then casting (`BE_S06_08`), then commanding (`BE_S06_09`) and the arena (`BE_S08_38`, which also needs `BE_S08_36`), then the board (`FE_S08_39`) and the playtests (`QA_S08_40`). The arena work cannot start before `BE_S08_36`.
- **Open [U]:** whether a minion group shares one initiative roll; how long a round is in seconds (a summon's `duration` becomes rounds); what a summon does when its owner falls in play outside the arena; whether the person controls the foes' summons in a prose playtest. The rules issue settles each.
- **With S32:** none of this adds an MCP tool; a function is a registry entry found by `search` and run by `execute`.
