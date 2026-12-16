# GD_S20_16 plan and problem (deleted in the docs commit)

## Problem [V 2026-12-16, review R-012]

`phylactery`, `vampiric_bite`, `fed_regeneration`, and `night_sight` are `type: perk` with empty prerequisites. `take_perk` accepts them for a new character, so a player can make death non-final (`phylactery_return`) or take free drain and darkvision. Only the lich and vampire templates are meant to grant them.

## Decision to make (the owner's call) [A]

A flag, not a new type: `template_only: true` on a `perk` row. A new type would break every place that lists perk types (build, options, catalog). `take_perk` refuses it with the unmet entry `{needs: "template"}`; a template's `perks` grant is untouched. `validate.py` fails a `template_only` row that no template grants, and a `template_only` on a feature that is not a perk.

## Plan

1. Red tests (commit 2): `ruleset/scripts/test_template_only_perks.py`, and a stub `check_template_only_perks(features, templates)` in `validate.py` that raises NotImplementedError. The Go `take_perk` and a shared vector follow in `BE_S20_17` (a vector now would fail Go).
2. Implementation (one Haiku worker): schema property, flag on the four rows, `take_perk` refusal, the validator check.
3. Docs: `progression.md` rule 5 and `templates.md`, decision, fragment, issue to `review`, delete this file.
