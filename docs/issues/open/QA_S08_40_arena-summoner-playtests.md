#### QA_S08_40_arena-summoner-playtests Arena playtests of the three summoner styles and the minion spells
- Priority: medium
- Needs: BE_S08_38_arena-summon-fighters, BE_S06_09_commanding-and-bonds-on-records, QA_S08_35_arena-prose-playtests, FE_S08_39_arena-summon-board
- Modified: 2026-12-16
- Delivery: Use the board and an MCP plan for the same summon. Check its first turn and dismissal in the HTTP log and replay. [Check the same action across interfaces](../../../ROADMAP.md#feature-delivery).
- Do: Owner request, 2026-12-16 (PO_S06_05): a summon is its own entity, tied to its owner, and not only a ref in the caster's input. Prose playtests (the format of `QA_S08_35`) for a bonded summoner, a commander, and a hybrid at the level their perks come at, against a level-matched foe: the summon appears and acts on its own initiative; an order gives it AP; a minion spell fills the board and the foe's strikes are spread; the limit dismisses the oldest; a summon dies and its owner's `while_summoning` bonus drops. Every round's AP is audited as in `QA_S08_35`. What the arena could not do, or a rule read two ways, is filed as an issue.
- Keys: `docs/playtests/arena/` summoner scripts
- Files: ~8 (docs/playtests/arena/*.md, runs, decision, fragment)
- See: docs/playtests/arena/README.md, docs/modules/magic.md#summon-groups
- Done when: each script runs to a result in the band it states, `arena_audit` is `ok` every round, and the run logs and saved sessions are committed.
