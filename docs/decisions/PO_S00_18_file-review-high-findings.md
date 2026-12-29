# PO_S00_18_file-review-high-findings File the high findings of the three reviews

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** one issue per high finding unless an open issue already fixes it; the findings are the reviewers' and are not yet confirmed by a run (the issues say so, and each names the test that confirms it first). [A]

| Review finding | Result |
| --- | --- |
| backend R-001 (a null step input panics; no `recover`) | new `BE_S08_43` (also R-002, R-003, the same crash class) |
| frontend R-001 (import trusts the sync block) | new `FE_S07_10` |
| frontend R-013 (`Saves.record` writes into the current save) | new `FE_S27_06` |
| frontend R-014 (Delete has no confirm) | new `FE_S08_44` |
| frontend R-009 (48 files without a sibling `.md`) | already `FE_S00_08`; a line with the count added |
| design R-001 (monsters gain 17 in every skill) | new `GD_S01_18`, after `GD_S01_04`'s decision; `GD_S01_08` (done) fixed only the level 1 pool |
| design R-002 (skills cap at level 5 to 10) | already `GD_S01_04` (high, open); the review's numbers added |
| design R-008 (worn armor stops every hit) | new `GD_S01_19`; no open issue names `worn_dr` |
| design R-012 (template perks are free perks) | new `GD_S20_16` and `BE_S20_17`; `GD_S20_06` (done) made them perks without a gate |

- **Owner decisions are in three issues:** `GD_S01_04`/`GD_S01_18` (pacing and monster growth), `GD_S01_19` (armor against the damage bands), and `GD_S20_16` (the shape of a template-only mark). Each states its options and does not choose.
- **Spot checks:** `Saves.record` takes no id (read); the four perks' prerequisites are empty (computed); the review's line numbers are not all right (`saves.ts:549` does not exist in a 478-line file), so each issue cites the function, not the line. [V]
- **Not filed:** the medium and low findings; they stay in the review files until the owner picks.
- **The review files** are not on `development` until #675, #676, and #677 merge; the issues' `See` lines point at them and are dangling until then. [A]
