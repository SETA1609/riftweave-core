#### PO_S02_12_file-go-monster-readers File the Go monster readers that GD_S02_10 needs
- Merged: #657, 2026-12-15
- Priority: medium
- Needs: —
- Modified: 2026-12-14
- Do: starting `GD_S02_10` (split `monsters/core.json`), three Go readers were found that still name that one file, so the split would break them. This files `BE_S02_11` for them and adds it to `GD_S02_10`'s `Needs` and the S02 table. [V 2026-12-14, `grep monsters/core.json backend`]
- Keys: `BE_S02_11_go-monster-readers-read-collection-files`
- Files: ~5 (the new issue, GD_S02_10, docs/stories/S02-data-integrity.md, the decision, the fragment)
- See: docs/decisions/PO_S02_12_file-go-monster-readers.md
- Done when: the issue is filed and `GD_S02_10` needs it; the changelog check passes.
