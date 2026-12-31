#### PO_S49_06_licence-of-the-vectors Say which licence covers the golden vectors
- Priority: medium
- Needs: none
- Modified: 2026-12-31
- Do: LICENSING.md lists `ruleset/data/`, `ruleset/schemas/`, `ruleset/scripts/` and `docs/`, but not `ruleset/tests/` or `ruleset/modules/` [V 2026-12-31]. A second implementation has to copy the vectors, so it must know the terms. Proposal: `ruleset/tests/` under Apache-2.0, as it is run by machines, and a module's data under CC BY 4.0 like the core's. The owner decides.
- Keys: licence
- Files: ~3 (LICENSING.md, the decision, the changelog fragment)
- See: LICENSING.md
- Done when: LICENSING.md names the licence of `ruleset/tests/` and `ruleset/modules/`.
