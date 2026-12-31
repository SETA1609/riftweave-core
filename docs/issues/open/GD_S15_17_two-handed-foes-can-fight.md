#### GD_S15_17_two-handed-foes-can-fight A foe with a two-handed weapon can take its turn
- Priority: high
- Needs: none
- Modified: 2026-12-31
- Do: The builder gives every foe an empty off hand. The action menu wants `off: two_handed` beside `main: two_handed`, so it refuses the loadout: Go returns an error on the foe's turn and the Python reference crashes. Seven monsters are affected, such as the giant and the goblin skirmisher [V 2026-12-31]. Say in the build rules that a two-handed weapon fills both hands, for foes and for the party half, and build it so.
- Keys: `off`; `two_handed`; `foes`
- Files: ~8 (docs/backend/sessions.md, ruleset/tests/vectors/arena.json, ruleset/scripts/kernel_reference.py, backend/internal/arena/foes.go, tests, the decision, the changelog fragment)
- See: docs/backend/sessions.md#building-the-fighters, docs/core/combat.md#attacks-by-loadout
- Done when: a vector with an automatic foe that carries a two-handed weapon plays its turn in Python and Go; every monster with a carried weapon can fight.
