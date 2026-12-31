#### GD_S15_18_natural-weapon-foes A foe can fight with a natural weapon
- Priority: high
- Needs: GD_S15_17_two-handed-foes-can-fight
- Modified: 2026-12-31
- Do: 41 of the 59 monsters attack with a natural weapon first, and the builder refuses them: `"core:natural_weapon/bite" is not a weapon` [V 2026-12-31]. So no wolf, rat, troll or dragon can enter the arena. The rules exist (docs/modules/monsters.md#natural-weapons): the `unarmed` skill, dice moved by the creature's size, the attack's own `ability` and damage type. Only the bestiary reference in Python applies them. Write down which loadout a natural weapon is, build the fighter from its row, and do the size steps in Go too. The attack's `effects` stay out, as they do for a carried weapon.
- Keys: `natural_weapons`; `foes`; `size_steps`
- Files: ~10 (docs/backend/sessions.md, ruleset/tests/vectors/arena.json, ruleset/scripts/kernel_reference.py, backend/internal/arena/, backend/internal/data/, tests, the decision, the changelog fragment)
- See: docs/modules/monsters.md#natural-weapons, ruleset/scripts/monster_reference.py
- Done when: a wolf and a large natural attacker fight to the end in Python and Go with the same ledger; the size moves the dice as the bestiary test says; no monster is refused for its natural weapon.
