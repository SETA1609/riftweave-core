# creation

Modified: 2026-12-27

`rw-creation` (FE_S25_05), the route `play/character_creation`: a character made step by step over the `creation` command ([creation.md](../../../../docs/backend/creation.md)). The page holds no rule: the flow, each step's status and problems, the points left, and the sheet are the core's.

- **The flow** is `rules.flow`. From 768px a group's steps show on one page; under it, one step (`shownSteps`). `rw-step-progress` names every step with `check`'s status; a done step opens again.
- **The rail** is one tab per group on a wide screen (a group is done when all its steps are, shows problems when any has) and one per step on a phone. It follows the Stitch creator mockup: tabs, selectable cards, attribute tiles, a sticky sheet column.
- **Next** is disabled while a shown step has messages. It goes to `check.next` when that lies further on, else to the following step, so an optional step left empty (`todo`, no message) does not hold the flow (`stepAfter`). **Previous step** goes one back; on the first step it is **Discard draft**, which asks.
- **Every change** runs `check`; an answer that arrives after a newer change is dropped.
- **Choices** (`rw-choice-list`) come from `rules`, described by their `catalog` rows, each linking to its compendium entry. The limits are not enforced here: choosing too many is the core's message.
- **Attributes** are `rw-point-stepper`s: + stops with no points left or at the maximum, − at the minimum, both numbers from `rules`. The number shown is the sheet's (`check.attributes`: points, race, and trait modifiers), the same as the side column; the limits read the base, start plus points.
- **The side sheet** shows the attributes and the derived stats as `rw-stat-grid` tiles, the derived ones under their `abbr` names and without stamina (`sp`, for real-time games).
- **Starting perks:** every `catalog` perk is checked as the draft's starting perk, eight at a time, when the step opens; the ones with no message are offered (`options.ts`). There is no command that lists them.
- **The draft** and the open step are kept in the characters database's `drafts` store ([characters.md](../characters.md)), so a reload or leaving keeps them.
- **Finish** calls `finish`, saves the character to the list, and drops the draft. Then: **Play as this character** makes it the profile (`characters.select`), starts a game with it, and opens the play sheet; **Export character** downloads its file.
- **The old one-page sheet** (attributes and level, `derived`, a quick session) is now the route `play/quick_sheet`.
- **Not here yet:** a race that reads no sex.

References: [FE_S25_05](../../../../docs/issues/open/FE_S25_05_creation-flow-page.md). [V] 2026-12-04, `creation.spec.ts` and `e2e/creation.spec.ts`
