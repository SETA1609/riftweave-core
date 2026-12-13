# numbers.pipe

Modified: 2026-12-09

`numbers` and `notNumbers` (FE_S25_09) split a record in two: the entries whose value is a number, for `rw-stat-grid`, and the rest (text, flags, nested values), for `rw-key-value-list`. `rw-record` uses them, so a page shows an answer's numbers as tiles and keeps the list for what is not a number.
