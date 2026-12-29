# DE_S06_07_summon-record-schema The summon record in the contract and the session

Date: 2026-12-19
Modified: 2026-12-23

- **Decision:** `summon_instance` (and `summon_kind`) are in `backend/contract/common.json`; `session.summons` holds the records, oldest first; `arena_combatant` and the arena state's fighters gain optional `owner` and `kind`. The Go side is `internal/summon` (`Instance`, `Check`) and `core.checkSummons`, run on every `session` call that carries a session; the Python side is `validate.summon_record_errors`. Fixture: `ruleset/tests/fixtures/summon_session.json`, run by `test_summon_session.py` and `core/session_summons_test.go`. [V 2026-12-19, `go test ./...`, `run_tests.py` 65/65, `validate.py` 65/65]
- **Refusal words** (pinned by the fixture): `summon "<id>": group "<g>" is not defined`; `summon "<id>": monster "<m>" is not a variant of "<g>"`; `summon "<id>": owner "<o>" is not a fighter of this session`; `summon "<id>": has no owner`. Python lists one per bad record, Go returns the first. [V]
- **Owners** [A]: the session's own actor has no name in the stored actor, so a record names it `actor`; a party character is its `id` or `name`; an arena fighter is its `id`. A later issue may give the actor a name.
- **Contract refactor:** `actor_conditions` and `actor_modifiers` became definitions, used by `stored_actor` and by the record; a `$ref` into `stored_actor/properties/...` broke `search` (it resolves only top-level definitions). The generated models and the contract diagram page were regenerated.
- **Differences from the issue:** summon groups are read from core data only (`summons/core.json`); a module's groups are not read yet [A]. The Python arena reference does not pass `owner` and `kind` through (no vector uses them); the Go arena does, and a Go test pins it. `caster.summons` and `caster.minions` are untouched, as the issue says.
- **Risk:** `BE_S08_36` (#695) also adds fields to `arena.Combatant`; the two merges may conflict on that struct. [U]
