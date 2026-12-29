# DE_S00_67_collections-read-subdirectories Collections read their folders, one row per file

Date: 2026-12-28
Modified: 2026-12-28

- **Decision (owner):** each row is its own JSON file, and a family is a folder, so that writing and reviewing rows by hand shows small diffs. Lists read alphabetically by path.
- **Decision:** a file keeps the wrapper (`$schema` and a one-row array), so no schema changes. [A]
- **Decision:** level and difficulty stay out of folder and file names, so a rebalance moves no file.
- **Open:** tables whose order carries meaning need an `order` field before they are split. [U]
