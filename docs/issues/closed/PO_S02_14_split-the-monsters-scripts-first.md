#### PO_S02_14_split-the-monsters-scripts-first File the Python half of the monsters split
- Merged: #662, 2026-12-15
- Priority: medium
- Needs: —
- Modified: 2026-12-15
- Do: working `GD_S02_10`, the Python readers of `monsters/core.json` came to 13 scripts and tests, with the data move over 20 counted files; its own text said to split then. This files `DE_S02_13` (the scripts and tests read the monsters through `collection_rows`) and makes `GD_S02_10` wait for it. [V 2026-12-15, grep of `ruleset/scripts`]
- Keys: `DE_S02_13_python-reads-monsters-through-collection-rows`
- Files: ~5 (the new issue, GD_S02_10, docs/stories/S02-data-integrity.md, the decision, the fragment)
- See: docs/decisions/PO_S02_14_split-the-monsters-scripts-first.md
- Done when: the issue is filed and `GD_S02_10` needs it; the changelog check passes.
