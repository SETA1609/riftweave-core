#### GD_S15_19_foes-that-attack-by-effect A foe without a weapon attacks with its effect
- Priority: medium
- Needs: GD_S15_18_natural-weapon-foes
- Modified: 2026-12-31
- Do: Six monsters list no attack and hurt with an effect: the wisp, four oozes and the wraith [V 2026-12-31]. The builder refuses them, `monster "core:monster/ooze" has no attacks`. Decide how such a monster takes its turn in the arena: what it costs in AP, what it rolls to hit, and how the effect's magnitude becomes damage. Then build it.
- Keys: `effects`; `foes`
- Files: ~10 (docs, ruleset/tests/vectors/arena.json, ruleset/scripts/kernel_reference.py, backend/internal/arena/, tests, the decision, the changelog fragment)
- See: docs/modules/monsters.md, docs/backend/sessions.md#building-the-fighters
- Done when: an ooze and a wisp fight to the end in Python and Go; all 59 monsters can enter the arena.
