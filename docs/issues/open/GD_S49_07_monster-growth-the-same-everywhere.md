#### GD_S49_07_monster-growth-the-same-everywhere A monster has the same attributes in every implementation
- Priority: high
- Needs: none
- Modified: 2026-12-31
- Do: Python and Go build different attributes for 40 of the 59 monsters [V 2026-12-31]. The Python validator adds the base's attribute `growth` for the levels between the base and the monster, and the Go catalog leaves it out: the shadow hound has STR 16 in one and STR 7 in the other. So the HP, the pools and the strength modifier differ too. `foe_monsters()` in the Python reference takes the growth out by hand to match Go. The decision of BE_S08_36 asked for a follow-up issue; this is it. docs/modules/monsters.md#attribute-growth--level-scaling gives the growth formula, so by the text Go is the one that is wrong. Pin a grown monster with a vector, fix Go, and remove the workaround. Then check the monster balance bands again.
- Keys: `growth`; `monsters`
- Files: ~12 (docs/modules/monsters.md, ruleset/tests/vectors/, ruleset/scripts/kernel_reference.py, backend/internal/catalog/, tests, the decision, the changelog fragment)
- See: docs/decisions/BE_S08_36_arena-fighters-from-actor-and-monster.md, docs/modules/monsters.md
- Done when: a vector gives the attributes of a monster whose base has growth and passes in Python and Go; no code removes growth to match another implementation.
