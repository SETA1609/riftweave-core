### BE_S24_17_crud-op-names CRUD names for the contract's read operations, starting with `held`
- Changed: `progression` `operation: held` is now `list_perks`, and its result key `held` is now `perks`; the vectors are `list_perks.json` (breaking).
- Changed: the Go and Python names of a character's perks follow: `listPerks`, `perkModifiers`, `list_perks`, `build_perk_modifiers`; the docs say "a character's perks", not "held".
