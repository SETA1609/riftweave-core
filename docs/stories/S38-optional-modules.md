# S38 Take a breakthrough on level-up

Modified: 2026-12-29

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S38 Take a breakthrough on level-up

**Goal:** Take one optional breakthrough on the level-up page. Prove eligibility, payment and replay before expanding the rewards.

**Type:** module, overrides S15

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass with the module on and off; off, every core vector is unchanged.
2. **Backend:** `riftweave progression` with the module enabled answers as the module's vectors say.
3. **Page:** `./scripts/app.sh`, then enable the module at `/modules`; the level-up page offers a breakthrough; disable it and the page is as before.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "progression|level"}`; `execute` the same call with the module on, and the numbers match step 2.

**Checked:** not yet

**Overrides:** After the S15 level-up check and 1.0, replace the progression threshold policy by key in the module manifest. GD_S15_04 settles the key. Test with the module absent, enabled and disabled again.

**Delivery:** GD_S15_04 defines the threshold → BE_S15_10 resolves it in `progression` → FE_S15_11 presents it → QA_S15_12 compares the saved result over HTTP and MCP.

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S38_15_breakthrough-advancement-module` | GD | Breakthrough advancement module | GD_S31_03_breakthrough-advancement-module | M1-03, PO_S28_21_licensing-audit-tag-v1, FE_S13_13_player-session-page |
| `BE_S38_16_breakthrough` | BE | Resolve breakthrough through progression | BE_S31_04_breakthrough | GD_S38_15_breakthrough-advancement-module |
| `FE_S38_17_breakthrough` | FE | Show breakthrough on the level-up page | FE_S31_05_breakthrough | BE_S38_16_breakthrough |
| `QA_S38_18_breakthrough` | QA | Verify breakthrough across the page and servers | QA_S31_06_breakthrough | FE_S38_17_breakthrough |

**Done when:** Each module validates independently. Its report identifies the keys overridden, a changed result with the module on, a rejected input and the original core result after disabling. Run each scenario through the command, Angular, HTTP and MCP.

**GitHub:** story [#272](https://github.com/SETA1609/riftweave-core/issues/272); tasks [`GD_S15_01_crafting-module` #347](https://github.com/SETA1609/riftweave-core/issues/347), [`GD_S15_02_alchemy-module` #348](https://github.com/SETA1609/riftweave-core/issues/348), [`GD_S15_03_enchanting-module` #349](https://github.com/SETA1609/riftweave-core/issues/349), [`GD_S38_15_breakthrough-advancement-module` #350](https://github.com/SETA1609/riftweave-core/issues/350), [`GD_S15_05_companions-module` #351](https://github.com/SETA1609/riftweave-core/issues/351), [`GD_S15_06_mounts-vehicles-ships-module` #352](https://github.com/SETA1609/riftweave-core/issues/352), [`GD_S15_07_survival-needs-module` #353](https://github.com/SETA1609/riftweave-core/issues/353), [`GD_S15_08_weapon-advantage-module` #354](https://github.com/SETA1609/riftweave-core/issues/354).
