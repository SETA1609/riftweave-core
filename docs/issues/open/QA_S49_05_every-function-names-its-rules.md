#### QA_S49_05_every-function-names-its-rules Every kernel function names the page with its rules
- Priority: medium
- Needs: GD_S49_02_fight-order-and-arena-in-core, GD_S49_03_creation-build-bestiary-in-core
- Modified: 2026-12-31
- Do: Add a column to the checklist in docs/core/vectors.md with the page in `docs/core/` that holds each function's rules, and a test that the page exists and names the function. Then a new function cannot arrive with its rules somewhere else.
- Keys: the checklist in docs/core/vectors.md
- Files: ~5 (docs/core/vectors.md, ruleset/scripts/test_vectors.py, the decision, the changelog fragment)
- See: docs/core/vectors.md#checklist
- Done when: the test fails for a function without a page, for a page that does not exist and for a page outside `docs/core/`; all 30 functions pass.
