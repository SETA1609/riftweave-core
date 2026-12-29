# S27 Weapon advantage module

Modified: 2026-12-28

## S27 Weapon advantage module

**Goal:** An optional module, the first a module author reads: blunt, blades, and piercing beat and lose to each other by skill, as situation rows.

**Type:** module, overrides S26

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off; off, every core vector is unchanged.
2. **Backend:** `riftweave combat` with the module enabled answers as the module's vectors say.
3. **Page:** `./scripts/app.sh`, then enable the module at `/modules`; an attack names the advantage it got; disable it and the page is as before.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "combat|attack"}`; `execute` the same call with the module on, and the numbers match step 2.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S27_07_weapon-advantage-module` | GD | Weapon advantage module: the guard cycle | GD_S39_01_weapon-advantage-module, GD_S38_02_weapon-advantage-module | M3-03, PO_S21_13_licensing-audit-tag-v1, M5-20, GD_S26_02_damage-type-triangle, QA_S26_05_physical-matchups |
| `BE_S27_08_go-plays-weapon-advantage` | BE | The core commands play weapon advantage (backend) | BE_S39_02_go-plays-weapon-advantage | GD_S27_07_weapon-advantage-module |
| `FE_S27_09_show-weapon-advantage` | FE | The app shows weapon advantage (frontend) | FE_S39_03_show-weapon-advantage | BE_S27_08_go-plays-weapon-advantage |
| `QA_S27_10_verify-weapon-advantage` | QA | Verify weapon advantage across the page and servers | QA_S39_04_verify-weapon-advantage | FE_S27_09_show-weapon-advantage |
