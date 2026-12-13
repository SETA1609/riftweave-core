# Saves

A save is IndexedDB database `riftweave` (version 2), two stores:

- `saves`, keyed by `id`: the header of each save (name, rules version, last played, last backup, the session with `log: []`, the step count `steps`, and `changed_at`, which equals `last_played`). Index `changed_at` orders the list.
- `steps`, keyed `[save_id, index]`: one record per step, `{ save_id, index, entry }`. The log is append-only.

`put` runs one readwrite transaction over both stores. A log that grew writes its new steps and re-checks the last stored one. A log that did not grow compares each step and writes only those that differ, and deletes steps past a shorter log. A failed write aborts the transaction, so the stored count stays.

Version 1 kept each whole save in `saves`. The upgrade moves each log into `steps` and rewrites the save as a header; a save reads back as it was.

`get` joins the steps back into `session.log`, keeping the key order, so the JSON matches what was put. `list` reads only `saves`.
