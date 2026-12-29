# S18 Homebrew and overrides

Modified: 2026-12-28

## S18 Homebrew and overrides

**Goal:** A player or a GM makes homebrew of every kind (items, perks, races, backgrounds, character templates) and overrides of core rows, checked by the core as a core row is, kept in a collection, and shared as a module file another table imports and enables. This is how a person makes the module tier themselves.

**Type:** core

**Check it:**

1. **Rules:** `python ruleset/scripts/validate.py` and `./scripts/test.sh` pass; the `author` vectors pass in Python and Go (`cd backend && go test ./...` passes).
2. **Backend:** `riftweave author` checks a homebrew perk and an override of a core spell; `riftweave file` packs them as a module zip.
3. **Page:** `./scripts/app.sh`, then make a homebrew item and an override in the editors, export the module, import it in another browser, enable it at `/modules`, and the override wins over the core row.
4. **Agent:** `riftweave mcp`: `search` `{"pattern": "author|file"}`; `execute` the same check, and the problems match step 2.

**Checked:** not yet

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `BE_S18_04_homebrew-author-and-module-files` | BE | Homebrew items, perks, races, and backgrounds, checked and packed as a module file (backend) | BE_S40_01_homebrew-author-and-module-files, BE_S29_07_homebrew-author-and-module-files | — |
| `FE_S18_05_homebrew-editors-and-collection` | FE | Homebrew editors and the collection (frontend) | FE_S40_02_homebrew-editors-and-collection, FE_S29_08_homebrew-editors-and-collection | BE_S18_04_homebrew-author-and-module-files |
| `BE_S18_06_templates-and-overrides-authored` | BE | Character templates and overrides of core rows, made, checked, saved, and exported (backend) | BE_S40_03_templates-and-overrides-authored, BE_S29_09_templates-and-overrides-authored | BE_S18_04_homebrew-author-and-module-files, GD_S20_05_character-template-model, BE_S20_14_template-slot-naming-backend |
| `FE_S18_07_templates-and-overrides-editors` | FE | Make character templates and overrides of core rows in the app (frontend) | FE_S40_04_templates-and-overrides-editors, FE_S29_10_templates-and-overrides-editors | BE_S18_06_templates-and-overrides-authored, FE_S18_05_homebrew-editors-and-collection, FE_S16_09_custom-monster-editor-page |
