# GD_S17_15 plan and problem (temporary, deleted before the PR merges)

## Problem

A ranged weapon base stores `weapon.damage.type`, and a round with a `damage_type` overrides it at
fire time (`combat.Run`, GD_S17_04). For a bow, a crossbow, or a gun the type is a fact about the
round, not the weapon: change the ammunition and the type changes. The plain rows in
`equipment/ammunition.json` hold no type, so the weapon's stays the only source for a plain shot.

## Plan

1. **Each ammunition kind has one default round** (the plain row of the kind) and it holds the type:
   arrow, bolt, bullet, scatter: piercing; stone: bludgeoning [A] (what the bases say today).
2. **Drop `damage.type` from the ranged bases** (every base with the `ammunition` property). The
   schema makes `damage.type` optional only for such a base; melee and thrown keep it required.
3. **The combat input** takes its type from the round: `round` names the row fired, `damage.type`
   may be left out when `round` is given (`backend/contract/combat.json`). A ranged shot with neither
   is refused: "a ranged shot needs a round or a damage type". Thrown weapons stay as they are.
4. **Python reference and Go core** (`kernel_reference.with_round`, `backend/internal/combat/`) read
   the type from the round; the vectors below drive both.
5. **Callers** (the CLI, the arena, the MCP tool, the frontend) pass the default round of the
   weapon's `ammo` kind when the player named none.
6. `docs/core/combat.md#ammunition`, the decision, the fragment (the bases lose a field: breaking
   for a module that overrides `damage.type` on a ranged base), the issue to `review`. The
   damage-type triangle (GD_S15_09) reads the shot's type: the round's.

## What the red tests lock

- `ruleset/scripts/test_ammunition_type.py`: the bases, the default rows, the schema, and the two
  contract functions.
- Four new vectors in `ruleset/tests/vectors/combat.json` (names start `ammunition type:`): a plain
  arrow (piercing, shown by a piercing resist), a fire round on the same bow (fire), a thrown axe
  (unchanged), and a ranged shot with no type (refused). They run in `test_vectors.py` and in the
  Go conformance tests, so both are red until the core reads the type from the round.

## Contract (`ruleset/scripts/ammunition_type.py`)

`default_round(kind) -> str` (the ref `core:ammunition/<key>` of the kind's plain row) and
`shot_damage_type(weapon, round_ref=None) -> str`.

## Open

- [A] Scatter is piercing and stone bludgeoning, as the bases say; the owner may want shot for the blunderbuss.
- [U] `backend/contract/combat.json` and its generated models change with the optional `damage.type`.

## Ripple found while planning QA_S01_07 (readers of `weapon.damage.type`)

`level_one.weapon_kit` (`damage_type`) and `monster_reference.attack_type` read a weapon base's
`damage.type`, and the Go `internal/catalog` and the frontend item views may too. A ranged base with
no type must read as `ammunition_type.shot_damage_type(weapon)`. Implementer: grep every reader of
`damage"]["type"` and `damage.type` before dropping the field; the file count may pass 20 and the
issue then splits ruleset / backend as AGENTS.md says.
