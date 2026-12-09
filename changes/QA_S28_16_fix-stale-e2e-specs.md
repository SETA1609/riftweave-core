### QA_S28_16_fix-stale-e2e-specs Fix the e2e specs the stat tiles, the creation rail, and the pool bar left stale
- Fixed: thirteen e2e specs that read the old markup (a table row for a number, the creation rail's Race step, the quick sheet's Create character button, the pool bar's value class); a shared `helpers.ts` reads a record entry whether it is a tile or a row.
