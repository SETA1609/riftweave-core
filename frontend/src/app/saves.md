# Saves

Modified: 2026-12-23

A save is IndexedDB database `riftweave` (version 2), two stores:

- `saves`, keyed by `id`: the header of each save (name, rules version, last played, last backup, the session with `log: []`, the step count `steps`, and `changed_at`, which equals `last_played`). Index `changed_at` orders the list.
- `steps`, keyed `[save_id, index]`: one record per step, `{ save_id, index, entry }`. The log is append-only.

`put` runs one readwrite transaction over both stores. A log that grew writes its new steps and re-checks the last stored one. A log that did not grow compares each step and writes only those that differ, and deletes steps past a shorter log. A failed write aborts the transaction, so the stored count stays.

Version 1 kept each whole save in `saves`. The upgrade moves each log into `steps` and rewrites the save as a header; a save reads back as it was.

`get` joins the steps back into `session.log`, keeping the key order, so the JSON matches what was put. `list` reads only `saves`.

## A step names the save it belongs to (FE_S27_06)

`record(id, session)` writes the session under `id` only while `id` is the current save; with another current save, or none, it rejects with "save <id> is not the current save" and writes nothing. A caller reads `saves.current()?.id` before its first `await` and passes it back, so a step that returns after the person resumed another save cannot replace that save's log (a log written shorter deletes the steps past its end). The page's own error handling shows the refusal. A call without an id is refused with words.

The playthrough keeps the id `begin` returned, disables its Run button while it runs (`running`), and stops at the next `await` once the page is destroyed (`DestroyRef`): no `step`, no `record`, no signal update after that.
