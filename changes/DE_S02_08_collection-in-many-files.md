### DE_S02_08_collection-in-many-files A collection can live in many files, merged into one array
- Added: `collection.py` and an integrity gate: a collection's rows are those of every file of its directory, and a key repeated across files fails. No data moved.
