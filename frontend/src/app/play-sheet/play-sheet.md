# play-sheet.ts

Modified: 2026-12-04

`rw-play-sheet` (FE_S28_02), the route `play/character`: the character of the game in play, and what a player does with it between fights. Laid out after the character sheet mockups ([design guide](../../../../docs/design/README.md)): the pools on top, then status and equipment beside the actions; one column on a phone. It holds no rule.

- **The pools** are the stored actor's `resources`. Their maxima come from a `derived` step sent through the session, so the actor's perks and templates count ([sessions.md](../../../../docs/backend/sessions.md#what-the-actor-brings-to-a-step-app-13)). The session it answers with is dropped: reading a maximum is not a step of the game.
- **Rest** is a `rest` step. The occasions and their names are the rows of `ruleset/data/rest/core.json`. A stored condition has a key and stacks but no duration, which `rest` needs to clear it, so the player says how long each held one lasts; a condition left blank is not sent and stays. The meal is a consumable of type `food`, or none.
- **Use an item** is a `consume` step: the item, and the turns that pass after it, as two events of one call. The session keeps no running effects between steps, so an effect over time runs for the turns given here. The sheet counts turns only: a `seconds_left` in an answer is shown as `turns_left` (`ceil(seconds / seconds_per_turn)`), since seconds are for real-time clients; the helper is shared with every page ([turns.md](../turns.md)). [A] The step does not take the item out of the inventory, because `consume` does not.
- **Pass turn** (FE_S28_09) is a `consume` step with one `turns` event and no item. The Changes card after any step (pass, rest, item) lists each pool and condition that moved, comparing the actor before and the actor in the answer's session ([changes.ts](changes.ts)); stamina is left out as everywhere. Turns only. The card holds no rule: every number is the response's. [V 2026-12-09, Vitest 381, Playwright play-sheet 9 at 1280 and 375px]
- **Saving:** each `rest` and `consume` step is written to the save before the page shows its result (`Saves.record`), so a reload resumes it and a replay rebuilds the actor.
- **A refusal** is the core's message, as it wrote it.
- **With no game in play** the page links to character creation.
- **Conditions** are their own panel ([conditions-panel.md](conditions-panel.md)).
- **Spells** are their own panel ([spellbook.md](spellbook.md)).
- **Later:** level up and perks are FE_S08_02.

References: [rest.md](../../../../docs/core/rest.md), [modifier.md](../../../../docs/core/modifier.md).
