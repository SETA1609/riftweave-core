#### PO_S00_64_focus-in-check-order Point the focus line at the check order
- Merged: #720, 2026-12-27
- Priority: high
- Needs: PO_S00_51_incremental-feature-delivery
- Modified: 2026-12-27
- Do: The `Focus:` line lists the core stories of check-order steps 1 to 3, so `roadmap-order show` puts them first. S01 and the closed S02 leave it.
- Files: docs/stories/, docs/issues/open/, docs/decisions/, changes/
- Done when: `roadmap-order show` prints the new focus order.
