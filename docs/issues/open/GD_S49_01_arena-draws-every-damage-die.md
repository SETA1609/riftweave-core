#### GD_S49_01_arena-draws-every-damage-die The arena counts every damage die it rolls
- Priority: high
- Needs: none
- Modified: 2026-12-31
- Do: The Python reference and the Go core draw different rolls when a weapon has more than one damage die. A strike uses one attack roll and one roll per damage die, and `draws` goes up by the rolls used (docs/backend/sessions.md#the-arena). Go does that; `arena_act` in Python always adds 2 per strike, so after a `2d6` strike the next attack roll repeats the second die. No vector has such a weapon, so both pass today [V 2026-12-31]. Add a vector with `2d6`, see Python fail it, and fix Python.
- Keys: `arena`; `draws`; `dice`
- Files: ~5 (ruleset/tests/vectors/arena.json, ruleset/scripts/kernel_reference.py, the decision, the changelog fragment)
- See: docs/backend/sessions.md#the-arena, backend/internal/arena/arena.go
- Done when: a vector with a `2d6` weapon fails on the old reference and passes in Python and Go; no other vector changes.
