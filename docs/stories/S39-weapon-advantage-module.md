# S39 Weapon advantage module

## S39 Weapon advantage module

**Goal:** An optional module, the first a module author reads: blunt, blades, and piercing beat and lose to each other by skill, as situation rows.

**Type:** module, overrides S38

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off; off, every core vector is unchanged.
2. **Backend:** `riftweave combat` with the module enabled answers as the module's vectors say.
3. **Page:** `./scripts/app.sh`, then enable the module at `/modules`; an attack names the advantage it got; disable it and the page is as before.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "combat|attack"}`; `execute` the same call with the module on, and the numbers match step 2.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S39_01_weapon-advantage-module` | GD | Weapon advantage module: the guard cycle | GD_S38_02_weapon-advantage-module | M3-03, PO_S01_01_licensing-audit-tag-v1, M5-20, GD_S38_01_damage-type-triangle, QA_S38_05_physical-matchups |
| `BE_S39_02_go-plays-weapon-advantage` | BE | The core commands play weapon advantage (backend) | — | GD_S39_01_weapon-advantage-module |
| `FE_S39_03_show-weapon-advantage` | FE | The app shows weapon advantage (frontend) | — | BE_S39_02_go-plays-weapon-advantage |
| `QA_S39_04_verify-weapon-advantage` | QA | Verify weapon advantage across the page and servers | — | FE_S39_03_show-weapon-advantage |
