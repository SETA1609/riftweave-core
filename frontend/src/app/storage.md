# storage.ts

Modified: 2026-11-29

The browser's storage for both databases (FE_S27_02): opening at a version, upgrading, other tabs, failed writes, and persistent storage. Why each rule: [indexeddb.md](../../../docs/theory/indexeddb.md#the-rules-with-their-reasons).

## `openDatabase`

- Opens one database at the version its file names (`SAVES_DATABASE` in `saves.ts`, `CHARACTERS_DATABASE` in `characters.ts`) and runs that file's upgrade (`upgradeSaves`, `upgradeCharacters`) with the version the device had.
- **An upgrade** is a loop from the old version to the newest with a `switch` on each version, one `case` per step: version 0 to 1 creates today's store, unchanged. A new step adds a `case` and raises the version. The loop stands in for a fall-through `switch`, which `noFallthroughCasesInSwitch` in `tsconfig.json` refuses. A step that moves records runs in the open's `versionchange` transaction, which the upgrade gets as its third argument (FE_S27_04 builds the character summaries through it), which commits only once every step is done, so a half-done migration is never kept [U: whether a browser writes that transaction with strict durability is not checked].
- **Another tab upgrades:** each connection closes on `versionchange` and sets `StorageStatus.updatedElsewhere`, so the other tab's open is not held up and this one says to reload.
- **Blocked:** an open another tab holds up sets `blocked` until it succeeds.

## `withMemory`

A store that keeps working when storage does not. A write that fails is kept in memory and reported (`StorageStatus.report`), and a read that fails returns what memory holds; for the same key, memory wins over the database. Both stores' injection tokens wrap their IndexedDB store with it, so a full disk or a private window shows the alert and the page goes on, unsaved.

## `failureOf`

The failure a `DOMException`'s name means, from a table (`FAILURE_BY_NAME`): `QuotaExceededError` is full storage, `AbortError` an aborted write, and the rest (`InvalidStateError` and `SecurityError` in some private windows, `UnknownError`, `NotFoundError`, or any other error) storage the browser does not give. Each has its own words ([storage-alerts.md](ui/storage-alerts.md)).

## `StorageStatus`

The signals the shell and the settings page read: `updatedElsewhere`, `blocked`, `failure`, `persisted`, and `usage`.

- `persist()` asks `navigator.storage.persist()` once per page, from the first save of a game (`Saves.begin`) or a character (`Characters.put`).
- `refresh()` reads `navigator.storage.persisted()` (until `persist` has answered) and `navigator.storage.estimate()`, for the settings page.

## Tests

`storage.spec.ts` runs on `fake-indexeddb`, a fresh `IDBFactory` per spec: each database written at version 1 with a record opens with it, a fresh one gets its store, a second connection's upgrade closes the first, a blocked open is said, and a failed write stays in memory.

References: [IndexedDB `versionchange`](https://developer.mozilla.org/en-US/docs/Web/API/IDBDatabase/versionchange_event), [`blocked`](https://developer.mozilla.org/en-US/docs/Web/API/IDBOpenDBRequest/blocked_event), [StorageManager](https://developer.mozilla.org/en-US/docs/Web/API/StorageManager), [fake-indexeddb](https://github.com/dumbmatter/fakeIndexedDB). [U]
