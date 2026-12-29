# PO_S01_20 File what the perk veto needs from the web app

Date: 2026-12-16
Modified: 2026-12-28

- **Decision (owner, 2026-12-16):** the perk veto is judged in the web app, so the app must present and test the perks first. That is a separate issue, `FE_S02_16_perk-review-in-the-compendium`, and `GD_S20_18_perk-throughput-veto` needs it. The veto's implementation waits; its red tests and contract (`perk_verdicts.py`, `test_perk_verdicts.py`) are written and stay valid.
- **Why:** the compendium's perk table shows label, type, category, prerequisites, and ranks, and the entry lists fields as words [V 2026-12-16, `compendium.md`, `catalog.go`]. A perk's level and what it changes are in no column, nothing shows who took a perk, and a rank cannot be tried, so "every perk that touches AP" cannot be listed by hand.
- **Split:** the level and the changed targets are catalog columns, which the backend owns, so `BE_S01_21_perk-columns-in-the-catalog` comes first and the frontend issue needs it (one role per issue).
- **Open:** the Taken column reads a playtest report dropped on the tab, so no playtest data ships in the app [A]. Whether `progression list_perks` needs a character, or takes a perk and a rank alone, is unchecked [U]; the frontend issue says what to do either way.
