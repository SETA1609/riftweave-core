# GD_S01_19 plan and problem (temporary, deleted before the PR merges)

## Problem

Review finding R-008 (`docs/reviews/design.md`): `balance/core.json` gives the same `worn_dr` bands
at every tier (light 3-8, medium 8-18, heavy 14-28) while a monster's strongest hit grows with its
tier (early 4-7, mid 7-12, high 10-16, endgame 14-22). DR is a flat subtraction
(`docs/core/combat.md` step 6). A medium set at its floor (8) stops every early hit (top 7); a heavy
set at its floor (14) stops every early, mid, and high hit. `docs/modules/combat.md` section 10
says expected DR must stay below expected damage per hit, or the fight stalls. Today `worn_set_dr`
is a warning, so nothing fails.

## Plan

1. **Owner decision [A], to be confirmed in the PR:** scale the worn-set bands by tier, as the
   section 10 table already does (the cheapest of the three options: no new rule, no armor rows
   rewritten except where a set leaves its tier's band). Material defense per piece and percent DR
   are weighed and set aside in the decision record.
2. New check `worn_set_vs_damage` (gate) in `balance_report.py`: in no tier does a category's
   band floor reach the tier's top expected hit. Band floors stay under the hits they face.
3. `worn_set_dr` becomes a gate, with the real armor rows inside the bands (or the few that cannot
   be, accepted with a reason).
4. Data: `balance/core.json` tier bands; armor bases where a piece must move; `docs/modules/combat.md`
   section 10, `docs/modules/armor.md`, `docs/core/combat.md` say the scaled bands.
5. Rerun `balance_report.py --gate`; decision record carries the numbers per tier; fragment; issue to `review`.

## What the red tests lock (`ruleset/scripts/test_worn_armor_bands.py`)

- `worn_set_stops_every_hit(bands)` on fixtures: flat bands give findings for early medium and
  early heavy; scaled bands give none.
- `report()` knows the check `worn_set_vs_damage`, a gate.
- The real data: the bands differ by tier, `worn_set_dr` is a gate, `worn_set_vs_damage` is a gate
  with no unaccepted finding, and the whole gate set passes.
- The decision record names every tier with its numbers.

## Contract (`ruleset/scripts/balance_report.py`)

`worn_set_stops_every_hit(bands) -> list[finding]` (public; the registered check calls it).
The finding's `subject` is `<tier>/<category>`, its `value` the band floor, its `band` `[0, top hit - 1]`.

## Open

- [U] Whether the best real heavy set (steel, per-piece material defense) lands inside the scaled
  heavy band at each tier; the red tests lock the floors, the existing `worn_set_dr` locks the sets.
- Pierce halves DR and crits ignore it; the guide's numbers are for a plain hit.
