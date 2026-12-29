#### DE_S09_15_python-merge-reads-overrides Read overrides when the Python scripts merge modules
- Priority: high
- Needs: —
- Modified: 2026-12-29
- Delivery: Run the same fixture as `BE_S09_14_apply-module-overrides`.
- Do: Make `merge_data()` replace a row whose key the manifest lists in `overrides` instead of reporting a conflict.
- Keys: manifest `overrides`
- Files: ~4 (ruleset/scripts/module_loader.py, ruleset/scripts/test_module_system.py, docs/modules/module-system.md)
- See: docs/core/overrides.md
- Done when: A declared override merges, an undeclared duplicate still fails, and `validate.py` passes.
