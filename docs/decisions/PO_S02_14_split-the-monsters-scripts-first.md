# PO_S02_14_split-the-monsters-scripts-first File the Python half of the monsters split

Date: 2026-12-15
Modified: 2026-12-16

- **Found:** the Python readers of `monsters/core.json` are `validate.py` (two reads), four reference scripts, and six tests [V 2026-12-15, grep]; with the nine or so family files, the docs, and the usual decision and fragment, the split is over 20 counted files. `GD_S02_10` already said to split then.
- **Decision:** `DE_S02_13` changes the readers to `collection_rows` with the data where it is (safe to merge at any time, no test changes what it asserts); `GD_S02_10` then moves the rows and checks the split equals the old file. `GD_S02_10` needs `BE_S02_11` (Go), `DE_S02_13` (Python), and `BE_S02_09`. [A]
