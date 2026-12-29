# PO_S00_64_focus-in-check-order Point the focus line at the check order

Date: 2026-12-27
Modified: 2026-12-27

- **Decision:** The `Focus:` line lists the core stories of check-order steps 1 to 3, so `roadmap-order show` puts them first. S01 and the closed S02 leave it.
- **Reason:** The roadmap now orders features by what can be checked, and the focus line still held the old order.
- **Risk:** S01 work (release gates) is no longer marked first; it still shows as ready.
