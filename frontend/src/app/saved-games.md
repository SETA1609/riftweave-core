# Saved games

Modified: 2026-12-23

The saves in this browser, a backup file for each, and opening a file, by picking it or dropping it here. Opening replays the file first ([docs/backend/frontend.md#saves](../../../docs/backend/frontend.md#saves)).

## Delete asks first (FE_S08_44)

Delete removes a save and every step of its log, so the button only asks: `askDelete(record)` sets `confirming` to the save's id, and that row shows "Delete <name> and its <n> steps?" with a Yes, delete button (`confirmRemove`, which removes the save and closes the question) and a Cancel button (`cancelDelete`). One save is asked about at a time, as in the character list. Nothing is removed until Yes.
