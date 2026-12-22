#### BE_S08_28_craft-preview-command See what a craft is expected to give (backend)
- Priority: low
- Needs: GD_S15_01_crafting-module, BE_S08_27_item-lookup-catalog
- Was: split from BE_S08_03_item-lookup-craft-preview (APP-32)
- Modified: 2026-12-04
- Do: A `craft_preview` command: a recipe, a base, and a material in, the resulting item and its odds out, before anything is crafted. The recipes in `ruleset/data/crafting/` are stubs with no resolution rule [V 2026-12-04, docs/modules/crafting.md]; the check and the quality rule are the crafting module's (`GD_S15_01`), which this waits for. It changes nothing.
- Keys: a `craft_preview` command and its MCP tool [A] Under S32 (PO_S32_06, 2026-12-14) an "MCP tool" is a function in the registry, found by `search` and run by `execute`; nothing is built per tool.
- Files: ~8 (backend/contract/craft_preview.json, backend/core, ruleset/scripts, ruleset/tests/vectors, docs/modules/crafting.md)
- See: docs/modules/crafting.md, ruleset/data/crafting/, ruleset/scripts/crafting_reference.py
- Done when: a vector previews one recipe's item and odds in Python and Go; an unknown recipe or a material the recipe refuses is an error; the MCP tool returns the same; the tests pass.
