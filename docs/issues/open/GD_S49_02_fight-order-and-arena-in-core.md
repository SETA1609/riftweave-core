#### GD_S49_02_fight-order-and-arena-in-core The rules of the encounter and the arena are in docs/core
- Priority: high
- Needs: GD_S49_01_arena-draws-every-damage-die
- Modified: 2026-12-31
- Do: `encounter` and `arena` are kernel functions, but their rules are only in docs/backend/sessions.md. Move the rule text to a page in `docs/core/`: the turn order and surprise, the turn, the verdicts, the automatic fighter, the end of a fight, and how a fighter is built. Write the random generator out in full, with its constants, its 64-bit wrap and the order of the draws, so nobody has to read the code for it. The backend page keeps what a session does and links to the rules.
- Keys: `encounter`; `arena`; SplitMix64
- Files: ~8 (docs/core/encounter.md, docs/backend/sessions.md, docs/core/vectors.md, docs/core/state.md, comments that name the old place, the decision, the changelog fragment)
- See: docs/backend/sessions.md#encounters, docs/core/derived.md#initiative-ties
- Done when: every rule the `encounter` and `arena` vectors check can be found in `docs/core/`; a short program written from the page alone draws the rolls of the first arena vector; links resolve.
