#### DE_S00_67_collections-read-subdirectories Collections read their folders, one row per file
- Merged: #729, 2026-12-28
- Priority: high
- Needs: —
- Modified: 2026-12-28
- Do: A collection's rows may sit in folders inside its directory (`monsters/undead/skeleton.json`), where the folder is a family and each file holds one row and is named after its key. This issue makes the Python reference read them; the Go core, the scripts that name one file, and the move of the data are later issues.
- Done when: `collection_rows` reads every folder but `bases/`, gate 10 reports a repeated key, a file with another name than its key, and a file in a folder with more than one row, and the ruleset tests and `validate.py` pass.
