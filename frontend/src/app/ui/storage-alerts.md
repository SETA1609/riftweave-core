# storage-alerts.ts

Modified: 2026-11-29

`rw-storage-alerts` (FE_S27_02): what the app shell says about the browser's storage, above every screen, from `StorageStatus` ([storage.md](../storage.md)).

- **Updated in another tab:** another tab opened a newer version of a database, so this tab's connections closed; the person reloads (`app.storage_updated`).
- **Blocked:** an open waits for another tab to close its connection; the person closes the other tabs (`app.storage_blocked`).
- **A failed write:** the record is kept in memory and the page keeps working, but it is not saved; each failure says what to do, export first (`FAILURE_KEY`: full storage, storage the browser does not give, as in some private windows, and an aborted write).
- Nothing shows while storage works.
