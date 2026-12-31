# S49 Write the rules again from the docs alone

Modified: 2026-12-31

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S49 Write the rules again from the docs alone

**Goal:** Someone writes Riftweave's rules in another language from `ruleset/data/`, `ruleset/schemas/`, `docs/core/` and the golden vectors, and never has to open the Python or Go code.

**Type:** foundation

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass, and `cd backend && go test ./...` passes.
2. **Docs:** Pick three functions from the [checklist](../core/vectors.md#checklist). Find every rule their vectors check in the page the checklist names.
3. **Page:** n/a (no web change).
4. **Agent:** n/a (no new command).

**Checked:** not yet

**Why:** The [roadmap](../../ROADMAP.md#what-core-srd-means) promises this, and the vectors are there for all 30 functions. But five functions have their rules only in `docs/backend/`, the stored actor's schema is only in `backend/contract/`, and the two implementations disagree on an arena roll and on the attributes of 40 monsters, which no vector covers [V 2026-12-31].

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `GD_S49_01_arena-draws-every-damage-die` | GD | The arena counts every damage die it rolls | — | — |
| `GD_S49_02_fight-order-and-arena-in-core` | GD | The rules of the encounter and the arena are in docs/core | — | GD_S49_01_arena-draws-every-damage-die |
| `GD_S49_03_creation-build-bestiary-in-core` | GD | The rules of creation, builds and the bestiary are in docs/core | — | — |
| `DE_S49_04_kernel-input-schemas-in-ruleset` | DE | The stored actor and the kernel inputs have a schema in the ruleset | — | — |
| `QA_S49_05_every-function-names-its-rules` | QA | Every kernel function names the page with its rules | — | GD_S49_02_fight-order-and-arena-in-core, GD_S49_03_creation-build-bestiary-in-core |
| `PO_S49_06_licence-of-the-vectors` | PO | Say which licence covers the golden vectors | — | — |
| `GD_S49_07_monster-growth-the-same-everywhere` | GD | A monster has the same attributes in every implementation | — | — |

**Done when:** every issue above is done, and a function written from the docs alone passes its vectors.

**Closed issues:**
