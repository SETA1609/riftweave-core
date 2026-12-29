# QA_S01_05_level-one-opening-fight A level 1 recommended character fights a level 1 mob

Date: 2026-12-09
Modified: 2026-12-13

- **Decision:** `--level-one` in `playtest_driver.py`, backed by `ruleset/scripts/level_one.py`: nine recommended builds at level 1 (melee: fencer, shield-bearer, two-handed; ranged: archer, arbalist, gunslinger; magic: blaster, support, summoner) against `bandit` and `skeleton`, 100 fights per pair through the agent CLI, seed `qa-s01-05`. Results: [docs/playtests/README.md](../playtests/README.md#level-1-opening-fight-qa_s01_05-2026-12-09). [V 2026-12-09, 1,800 fights run, 16 saved sessions replay, a rerun is byte-identical, `run_tests.py` green]
- **Findings:** no recommended character lost a fight (the mob hits 3 to 6 percent, a character has 55 to 81 HP); the weapon builds hit 17 to 35 percent so 17 to 66 percent of their fights do not end in 12 rounds; the blaster wins 97 percent; the fencer wins about 35 percent and the support build 16 to 20 percent. Proposed pass band [A]: win 60 to 90 percent, lose at most 10 percent, finish in 8 rounds or fewer. The band is the owner's call; GD_S01_04 or a new issue takes the numbers outside it.
- **Differences from the issue:**
  - A build carries no gear, so the kits are mine: one weapon base per weapon build (`KITS`), no armor. [A]
  - The summoner is excluded (no level 1 damage spell); `support` fights, with a dagger when it has no damage spell. Spells that heal or buff are not cast.
  - Each fight is its own session; the first of each pair is saved. 100 fights, not "a few hundred", to keep a run near 7 minutes.
  - AP spent is not reported: the session `combat` step takes no AP.
  - The fight is `combat` and `casting` steps, not the `encounter` command. [U]
- **Risk:** the weapon builds' low hit rate (17 to 35 percent) comes from the skill values `build_reference` gives at level 1 against the mob's evasion of 13; GD_S01_04 should check them before any number changes. [U]
- **Owner decisions, 2026-12-10** (review: [docs/playtests/level-one-review.md](../playtests/level-one-review.md)):
  - The evasion band becomes a quarter of the Evasion skill (GD_S01_09); level 1 readiness comes from a trained skill per background, monsters included (GD_S01_10 to FE_S01_12).
  - Fights stay level-matched; the pass test is one level 1 character against one boss-role mob and against two standard mobs, with the band 65 to 85 percent won, 5 to 20 percent lost, 8 rounds or fewer. This replaces the band proposed above.
  - The driver is fixed and rerun first (QA_S01_07); the fight is then checked by an agent through MCP and by a person in the app (QA_S01_14).
  - Open: lower player HP per END or raise monster damage, and the price of level 1 spells (GD_S01_13). [V 2026-12-10, owner in chat]
- **Filed:** QA_S01_07, GD_S01_08, GD_S01_09, GD_S01_10, BE_S01_11, FE_S01_12, GD_S01_13, QA_S01_14 in S01.
