# FE_S27_03_append-only-save-log One record per step in the save log

Date: 2026-12-13
Modified: 2026-12-16

- **Decision:** database `riftweave` goes to version 2: `saves` holds the header (session without log, `steps`, `changed_at`, index on `changed_at`), `steps` one record per step keyed `[save id, index]`. `put` is one transaction; a log that grew by n writes only the n new steps (plus the last stored one), a same-length or shorter log compares every step. [V 2026-12-13: `saves-log.spec.ts` 20 cases, hidden 5, full suite 485, `e2e/save-log.spec.ts` and `e2e/app.spec.ts` on `chromium` and `chromium-wasm`]
- **Upgrade 1 to 2** runs in the open's `versionchange` transaction: case 0 creates `saves`, case 1 creates `steps` and the indexes and moves each log. [V]
- **Extra index** `save_id` on `steps`: steps are read by it (`getAll(id)`) rather than by a key range, because the unit specs do not stub `IDBKeyRange`. The primary key is still `[save id, index]`. [A]
- **Known limit:** an earlier step changed in the same put that also appends steps is not rewritten. The game only appends, so this does not arise. [A]
- **Ties in `changed_at`** list in id-descending order. [A]
- **Cost:** `Saves.write` re-reads the full save after each put (one extra read). [U: measured]
- **Files do not change:** a backup is the session JSON byte for byte (`saves-log.spec.ts` checks an upgraded version 1 save).
