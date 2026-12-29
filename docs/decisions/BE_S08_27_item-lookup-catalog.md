# BE_S08_27_item-lookup-catalog Every item in the catalog, crafted ones too, and a price in copper

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** the `crafted_items` collection, composed from its base, material, and gem with a computed phase (gem, else material, else base), and a computed `price_copper` on every row with a `cost`; a crafted item's price is the base's times the material's `value_factor`, rounded down. Neither is stored. [V 2026-12-09, `go test ./...`, complexity and literal gates, `run_tests.py`]
- **Differences from the issue:**
  - No Python vectors: the catalog has no Python reference and no `catalog.json` vectors today (only Go tests), so the new behavior is tested in Go only. [V grep of `ruleset/scripts` and `ruleset/tests/vectors`]
  - The human TUI's compendium test moved one row down, since the new collection shifts the list; the TUI is otherwise untouched.
- **Open:** a gem adds nothing to a crafted item's price, and enchantments and coatings are not priced. [A]
