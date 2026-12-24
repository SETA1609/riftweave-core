#### BE_S06_09_commanding-and-bonds-on-records `command_summons` and the bonded rules read the owner's records (backend)
- Priority: medium
- Needs: BE_S06_08_casting-makes-summon-records
- Modified: 2026-12-16
- Delivery: Pass the commanded record to FE_S08_39 and QA_S08_40. Compare the next legal order and the bond after dismissal. [Check the same action across interfaces](../../../ROADMAP.md#feature-delivery).
- Do: Owner request, 2026-12-16 (PO_S06_05): a summon is its own entity, tied to its owner, and not only a ref in the caster's input. `command_summons` takes the commander's live records (order targets are ids), gives each ordered record its AP modifier on that record, and a held command gives every live summon of the owner its attack bonus; `while_summoning` is true while the owner has a live record of kind `summon`; `bonded_element_damage` reads the element templates of those records, so `caster.summon_templates` stops being an input. Python and Go together, vectors moved.
- Keys: `command_summons` on records; `while_summoning` from records
- Files: ~8 (backend/internal/commandsummons/, backend/internal/casting/, backend/internal/modifier/, backend/contract/command_summons.json, ruleset/scripts/command_summons_reference.py, ruleset/tests/vectors/command_summons.json, docs/core/commanding.md, decision, fragment)
- See: docs/core/commanding.md, docs/core/casting.md#the-bonded-summoner
- Done when: an order to a record by id gives that record its AP and none to another; a minion gets no order bonus; `caster.summon_templates` is gone from the contract; every commanding and bonded vector passes in Python and Go; the gates pass.
