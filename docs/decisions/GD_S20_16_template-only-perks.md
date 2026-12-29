# GD_S20_16_template-only-perks A perk only a template grants cannot be taken at a level up (ruleset)

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** a boolean `template_only: true` on a `perk` row, not a new `type`. `take_perk` adds the unmet entry `{needs: template}`; a template's `perks` grant is untouched. The four rows of review R-012 carry it. `validate.py` fails a flagged row that is not a perk, or that no character template grants. [A: the shape is the owner's call, and this is the smaller one]
- **Why:** a new `type` would touch every place that lists perk types (build, options, the catalog) and `take_perk`'s own "not a perk" refusal would then hide the real reason. [V 2026-12-16, `test_template_only_perks.py`, `validate.py` 65/65, `run_tests.py` 60/60, `balance_report.py --gate` 0 failing; the Go suite still loads the data]
- **Left out:** the Go `take_perk` and a shared vector, in BE_S20_17: a vector now would fail the Go runner. A character who already holds one of the four perks (an old save) keeps it; only taking it is refused.
- **Open:** a monster's perks are not checked by `take_perk`, so the flag does not limit monsters [U]. The perk-options listing (`options`) is not tested to hide flagged perks; it shows them as not taken, with the same unmet entry [U].
