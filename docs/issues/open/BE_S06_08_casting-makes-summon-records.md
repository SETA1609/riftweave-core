#### BE_S06_08_casting-makes-summon-records A cast makes summon records, and the limit counts them (backend)
- Status: todo
- Priority: high
- Needs: GD_S06_06_summon-entity-rules, DE_S06_07_summon-record-schema
- Modified: 2026-12-16
- Do: Owner request, 2026-12-16 (PO_S06_05): a summon is its own entity, tied to its owner, and not only a ref in the caster's input. `casting` returns `summoned` (the records it made, each with its first hp and initiative from `monster_sheet`) and `dismissed` (records the limit or the cast ended, with why) instead of leaving the caller to add a ref; its input `caster.summons` and `caster.minions` become the live records (ids, not group refs), so the limit counts them and `banish_summoned` removes one. The caller still holds the list, as a session step or an arena keeps it. A minion cast makes `count` records. The Python reference (`ruleset/scripts/casting_reference.py`) and the Go `casting` change together; the vectors move to records. Breaking for a client that passed ref lists, so it lands with the vectors and the contract in one PR.
- Keys: `casting.summoned`, `casting.dismissed`, `caster.summons` as records
- Files: ~10 (backend/internal/casting/, backend/contract/casting.json, ruleset/scripts/casting_reference.py, ruleset/tests/vectors/casting.json, docs/core/casting.md, docs/decisions/BE_S06_08_casting-makes-summon-records.md, changes/BE_S06_08_casting-makes-summon-records.md)
- See: docs/core/casting.md#summons, docs/decisions/GD_S06_06_summon-entity-rules.md
- Done when: a summon cast returns one record; a cast at the limit dismisses the oldest with its reason; a minion cast of `1d3+1` returns that many records and dismisses none; a failed cast makes none; the vectors pass in Python and Go; the benchmark is no slower; the contract test, `validate.py`, and `go test ./...` pass.
