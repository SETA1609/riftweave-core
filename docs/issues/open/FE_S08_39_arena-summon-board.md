#### FE_S08_39_arena-summon-board The arena board shows the player's summons, up to four, each with its own turn (frontend)
- Priority: medium
- Needs: BE_S08_38_arena-summon-fighters, FE_S08_34_arena-page
- Modified: 2026-12-16
- Do: Owner request, 2026-12-16 (PO_S06_05): a summon is its own entity, tied to its owner, and not only a ref in the caster's input. On the arena page (`FE_S08_34`) the owner's summons and minions sit in a row of up to **4** slots beside their owner: name, kind, hp bar, conditions, turns left, and initiative; the turn order shows them in their place. When one is on turn, the action menu panel is its own, and the person plays it (`control: manual`) unless they switch it to auto; more than four entities show the first four and a count (`+3`) that opens the rest. A summon dismissed or killed leaves its slot with the reason in the ledger. The four-slot number is a setting, not a rule [A]: three summons (the Host perk) plus one more fits. Holds no rule: every number comes from the `arena` command.
  - **Read first** (frontend conventions): the arena mockup, `docs/backend/frontend.md#conventions`, and the design guide's tokens; the Playwright spec is committed red before the implementation.
- Keys: `rw-summon-board`, the board slots
- Files: ~10 (frontend/src/app/arena/summon-board.ts, .html, .css, .md and spec, arena.ts and .html, locales, frontend/e2e/arena-summons.spec.ts, docs/backend/frontend.md, changes/FE_S08_39_arena-summon-board.md)
- See: docs/issues/open/FE_S08_34_arena-page.md, docs/backend/sessions.md#the-arena
- Done when: a caster casts a summon in the arena page and sees it in a slot with its initiative, plays its turn from its own menu, sees a dismissal in its slot and the ledger; five entities show four and a count; e2e and unit specs pass.
