# S11 Perk model and builds

Modified: 2026-12-28

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S11 Perk model and builds

**Goal:** Perks share one base schema and compose from it, perks can grant skill bonuses, and every play style has a suggested build.

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the `progression`, `share`, and `list_perks` vectors pass in Python and Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave catalog` lists Bardic Anthem with its base's fields and its own overrides.
3. **Page:** `./scripts/app.sh`, then `/play/compendium`: the perk table shows Bardic Anthem's level and what it changes; a level-up takes the extra tag skill perk.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "catalog|progression"}` finds both; `execute` a plan that lists the perks and levels a character, and the numbers match step 2.

**Checked:** not yet

**Delivery:** Core. Use the same build in `progression`, the level-up page (FE_S08_02) and an agent plan. Check perk eligibility, tagged skills and points after reload. [Verify across interfaces](../../ROADMAP.md#feature-delivery).

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `DE_S11_09_base-perk-schema` | DE | A base perk schema, and kinds that extend it | DE_S04_01_base-perk-schema, M5-58 | — |
| `DE_S11_10_perks-compose-from-base` | DE | Perks compose from a base perk | DE_S04_02_perks-compose-from-base, M5-59 | DE_S11_09_base-perk-schema |
| `GD_S11_11_perk-skill-bonuses` | GD | Perk skill bonuses: two skills or +10, an extra tag skill, and a skill-point ladder | GD_S04_03_perk-skill-bonuses, M5-78 | M5-67, DE_S11_09_base-perk-schema |
| `M5-61` | GD | Suggested builds: the ranged path, the arcane archer, and the ranger | — | M5-47, M5-60 |
| `GD_S04_05_builds-for-other-races` | GD | Suggested builds for races other than human, so a build shows how each race plays | — | BE_S07_05_character-from-build-cli |
| `PO_S04_06_file-race-builds-pydantic-and-monster-creator` | PO | File the race builds, pydantic, and monster creator issues | — | — |

**GitHub:** story [#262](https://github.com/SETA1609/riftweave-core/issues/262); tasks [`DE_S11_09_base-perk-schema` #288](https://github.com/SETA1609/riftweave-core/issues/288), [`DE_S11_10_perks-compose-from-base` #289](https://github.com/SETA1609/riftweave-core/issues/289), [`GD_S11_11_perk-skill-bonuses` #290](https://github.com/SETA1609/riftweave-core/issues/290).

**Done when:** every issue above is done, and perks validate against the base schema, compose from a base perk, and the ranged builds are in `ruleset/data/builds/`.

**Closed issues:**

- [x] `PO_S04_06_file-race-builds-pydantic-and-monster-creator` File the race builds, pydantic, and monster creator issues (#595, 2026-12-10)
- [x] `GD_S04_05_builds-for-other-races` Suggested builds for races other than human, so a build shows how each race plays (#692, 2026-12-17)
