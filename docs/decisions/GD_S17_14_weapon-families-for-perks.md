# GD_S17_14_weapon-families-for-perks Weapon families: a perk names a pistol or a long gun once

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** a `weapon_families` table of three gun families, and a held-weapon prerequisite that may name one (`{ family }`) in place of a skill and properties ([weapons.md](../modules/weapons.md#weapon-families)). [V 2026-12-09, `run_tests.py` 41 files, `go test ./...`, `validate.py`, the complexity and literal gates]
  - **Computed, never stored:** a weapon's family is read from its skill and properties. No weapon row has a `family` field, because a stored family beside `skill` and `properties` is a fact about two non-key fields (third normal form, [Kent 1983](https://www.bkent.net/Doc/simple5.htm)). A test checks that no weapon base carries one.
  - **Rows:** `pistol` (guns, `light`), `long_gun` (guns, `two_handed`, not `scatter`), `blunderbuss` (guns, `scatter`). Every gun is in exactly one family (a test).
  - **Perks:** the twelve gun perks of GD_S17_08 now name their family, so no perk repeats a predicate. The bow lines keep naming a skill with properties: their skill already names them. [A]
  - **A refusal names the family:** `{ "needs": "weapon", "family": "pistol" }`. The Python reference, the Go core, and the contract agree on five updated vectors.
  - **The name is `family`:** `type` and `kind` already mean other things in the schemas (1,097 and 10 schema properties).
- **Differences from the issue:**
  - The issue asked for `kind` nowhere; it said `family` and this keeps it.
  - `validate.py` also fails a family ref that does not resolve, and a family no weapon fits.
- **Open:** a module may add a family by its own namespace (`module:<name>/weapon_family/<key>`); the Go core reads core families only. [U]
- **Risk:** `GD_S17_09` (crossbow and thrown perks) should name families only where it needs a gun kind; it has none today.
- **Rename (owner, 2026-12-09):** `with_properties` and `without_properties` became `allow_properties` and `deny_properties` in the family rows, the held-weapon prerequisite, the unmet entry, the Python reference, the Go core, the contract, and the vectors. `with` reads as an exact match when it is a subset test. `white`/`black` were not used: both are magic color keys. [V 2026-12-09, all checks green]
