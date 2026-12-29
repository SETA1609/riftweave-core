# GD_S20_11_monster-balance-guideline A guideline that says whether a custom monster is balanced, never a limit

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** a Python reference function `monster_balance.verdict(row)`; it reads the two bands the data has (strongest hit, hits to kill) and says `balanced`, `under`, or `over` with findings and plain words. `over` wins when stats disagree. It never raises and never limits; it reads a level past the top tier at the top tier. [A]
- **Left out:** to-hit, evasion, DR, and AP, which have no bands; the command and a shared vector (a vector file maps to a contract command, so a vector now would fail the Go runner); they come with BE_S20_03 and FE_S20_04. The issue's "a vector gives the verdict" is therefore met by `test_monster_balance.py` only, not by a vector. [A]
- **Why:** owner decision 2026-12-10: only note a far-out monster, never refuse it. [V 2026-12-16, `run_tests.py` 60/60, `validate.py` 65/65]
- **Test change:** my role tests swapped a standard monster's role, but the role multiplies hit points, so it read balanced; the implementer found it, and the tests now tune END to leave the band. [V]
- **Open:** a boss or minion with hit points far from the middle of its band by a different multiplier is judged only by hits to kill [U]. The implementation reads the level clamped to the tiers for HP, since the monster sheet refuses a level past 30 [A].
