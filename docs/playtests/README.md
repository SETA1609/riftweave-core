# Playtests

Modified: 2026-12-10

## M5-18 agent runs (2026-11-12)

The alpha playtest asks for a person to play through the human CLI. These runs are the agent
pass that comes first: `ruleset/scripts/playtest_driver.py` plays eight builds from creation to
level 30 through the agent CLI's `session` command, so every step is a real call into the core
and every roll is in its step's input. The saved sessions replay to the same actor. **They are
agent-played, not human-played**; M5-18 stays open for the human pass
([decision](../decisions/M5-18.md)).

Rerun (from the repository root):

```
(cd backend && go build -o ../cache/riftweave ./cmd/riftweave)
python ruleset/scripts/playtest_driver.py --binary cache/riftweave --out docs/playtests
```

To check one saved session, run `cache/riftweave --dev session` on
`{"operation": "replay", "session": <the file's JSON>}`; `matches` is true for all eight.

The seed (`m5-18`) fixes every roll, so a rerun on the same data writes the same files.

### What a run does

Per level: one fight against a monster within two levels (the nearest if none), up to 12 rounds,
a long rest, then the level-up: `progression level` with the next level's XP, `level_up` with
rolled luck and pool rolls, the pool spent on the build's skills in order, the first eligible perk
from the build's list (then any eligible perk), and the spells of its colors it can cast. A caster
casts its strongest affordable damage spell and falls back to its weapon.

### Results

| Build | Won / fled / lost | Monster hit rate | Skill at the cap, by level | Level-ups with no eligible perk | Steps | Replays |
| --- | --- | --- | --- | --- | --- | --- |
| Black and orange mage (`caster_black_orange`) | 17 / 13 / 0 | 29% | black_magic 6, orange_magic 8, evasion 10 | 6 of 29 | 976 | yes |
| Blue and green mage (`caster_blue_green`) | 23 / 7 / 0 | 25% | blue_magic 5, green_magic 8, evasion 10 | 11 of 29 | 849 | yes |
| Red mage (`caster_red`) | 25 / 5 / 0 | 30% | red_magic 6, evasion 8, lore 10 | 13 of 29 | 720 | yes |
| White and violet mage (`caster_white_violet`) | 28 / 2 / 0 | 26% | white_magic 6, violet_magic 9, evasion 11 | 10 of 29 | 799 | yes |
| Yellow and indigo mage (`caster_yellow_indigo`) | 20 / 10 / 0 | 26% | yellow_magic 5, indigo_magic 8, evasion 10 | 12 of 29 | 856 | yes |
| Spellblade (`hybrid_blades_red`) | 10 / 20 / 0 | 27% | blades 7, red_magic 10, evasion 13, medium_armor 22 | 15 of 29 | 1128 | yes |
| Blades fighter (`melee_blades`) | 10 / 20 / 0 | 24% | blades 8, evasion 13, heavy_armor 17, athletics 29 | 16 of 29 | 1092 | yes |
| Archer (`ranged_bows`) | 13 / 17 / 0 | 32% | bows 8, evasion 13, stealth 17, light_armor 29 | 11 of 29 | 1082 | yes |

### Findings

| Finding | Filed as |
| --- | --- |
| A session cannot buy a skill rank, take a perk, or learn a spell; every run did all three through dev mode. | [APP-12](../issues/done/APP-12.md) |
| A session never applies the actor's perks, held modifiers, race, or gear to a command, so no perk changed any result in these runs. | [APP-13](../issues/done/APP-13.md) |
| Monsters attack and evade with their starting skill at every level and won no fight. | [M3-17](../issues/done/M3-17.md) |
| No command applies a cast's damage to a target; the driver did it by hand. Orange, green, and violet have no damaging spell. | [M3-18](../issues/done/M3-18.md) |
| Main skills reach 100 by level 5 to 8, and weapon damage does not grow while monster HP does. | [M5-50](../issues/open/M5-50.md) |
| 38 of 88 perks were never taken, and 94 of 232 level-ups had no eligible perk for the build. | [M5-19](../issues/open/M5-19.md), through the perk table in the decision record |
| The XP for a level comes from the driver, not from the fights: XP awards are GM guidance ([progression.md](../core/progression.md#not-in-the-data)). | decision, no change |

No run produced a result that contradicts a vector, so no new vector came from these runs.

## Level 1 opening fight (QA_S01_05, 2026-12-09)

Can a recommended level 1 character win against a level 1 mob? The recommended characters are the
`builds` rows played to level 1 (`build_reference.play(build, until=1)`), against the two level 1
monsters of the bestiary, `bandit` and `skeleton` (23 HP, attack 11, evasion 13 each). Each pair is
100 fights of up to 12 rounds, through the agent CLI's `session` command, seed `qa-s01-05`.

Rerun (from the repository root):

```
(cd backend && go build -o ../cache/riftweave ./cmd/riftweave)
python ruleset/scripts/playtest_driver.py --binary cache/riftweave --out docs/playtests --level-one --fights 100 --seed qa-s01-05
```

It writes `docs/playtests/level-one/<build>_<mob>.json` (the first fight of each pair, a session
that replays to the same actor: all 16 do), `report.json`, and `table.md`. The same seed gives the
same files [V 2026-12-09, a rerun of the blaster compared byte for byte].

| build | mob | fights | won | lost | fled | rounds | hit rate | foe hit rate | HP left on a win |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| fencer | bandit | 100 | 35% | 0% | 65% | 10.8 | 21% | 4% | 72.7 |
| fencer | skeleton | 100 | 34% | 0% | 66% | 11.0 | 23% | 5% | 72.6 |
| shield_bearer | bandit | 100 | 56% | 0% | 44% | 9.5 | 20% | 6% | 80.2 |
| shield_bearer | skeleton | 100 | 55% | 0% | 45% | 9.0 | 21% | 4% | 81.2 |
| two_handed | bandit | 100 | 69% | 0% | 31% | 8.1 | 19% | 3% | 81.4 |
| two_handed | skeleton | 100 | 58% | 0% | 42% | 9.2 | 17% | 5% | 81.0 |
| archer | bandit | 100 | 76% | 0% | 24% | 8.3 | 32% | 4% | 65.2 |
| archer | skeleton | 100 | 57% | 0% | 43% | 10.2 | 35% | 6% | 63.8 |
| arbalist | bandit | 100 | 70% | 0% | 30% | 8.4 | 27% | 5% | 81.3 |
| arbalist | skeleton | 100 | 61% | 0% | 39% | 9.4 | 33% | 5% | 81.1 |
| gunslinger | bandit | 100 | 83% | 0% | 17% | 7.2 | 31% | 5% | 65.2 |
| gunslinger | skeleton | 100 | 64% | 0% | 36% | 9.4 | 30% | 5% | 64.4 |
| blaster | bandit | 100 | 97% | 0% | 3% | 6.3 | 47% | 6% | 72.7 |
| blaster | skeleton | 100 | 97% | 0% | 3% | 6.4 | 46% | 5% | 73.2 |
| support | bandit | 100 | 16% | 0% | 84% | 11.6 | 19% | 4% | 55.9 |
| support | skeleton | 100 | 20% | 0% | 80% | 11.5 | 19% | 5% | 55.4 |

"Fled" is a fight not over in 12 rounds. "Rounds" and "hit rate" are the character's; "foe hit rate" is the mob's.

What the table says:

- **No character lost a fight.** The mob hits 3 to 6 percent of the time against the characters' evasion and a level 1 character has 55 to 81 HP against a mob's 1d6, so a level 1 fight cannot be lost in 12 rounds. The fight is not dangerous at level 1.
- **Whether it ends is the question.** The weapon builds hit 17 to 35 percent of the time, so 17 to 66 percent of their fights are still going after 12 rounds. The fencer (34 to 35 percent won) is the weakest weapon build; the gunslinger and the archer are the strongest against the bandit (83 and 76 percent) and fall against the skeleton (64 and 57), whose `piercing` resist is 3.
- **The blaster wins 97 percent in about 6 rounds**, casting `fire_bolt` (8 damage, 46 percent success) until it runs dry of MP, then a dagger. The support build, with no damage spell it can use well, wins 16 to 20 percent. The summoner has no level 1 damage spell and does not fight alone.
- **No build carries gear**, so each weapon build fights with one weapon of its skill from the weapon bases and no armor (`KITS` in `level_one.py` [A]).

A pass band is the owner's call. Proposed [A]: a recommended character wins 60 to 90 percent of level 1 fights, loses at most 10 percent, and finishes in 8 rounds or fewer. By that band the shield-bearer, two-handed, arbalist, and gunslinger builds are in, the blaster is above it, and the fencer and the support build are below it. Those are findings for GD_S01_04 (pacing) or a new issue; no rule changed here.

The owner's level 1 pass (2026-12-10) is one boss and two standard level 1 mobs: 65 to 85 percent of fights won, 5 to 20 percent lost, and a mean of 8 rounds or fewer (`level_one.verdict`). The table above is still the one-strike run against one mob; the driver does not play the two encounters yet (QA_S01_07, [decision](../decisions/QA_S01_07_driver-plays-the-rules.md)).

The review of these results, the owner's decisions of 2026-12-10, and the issues they filed: [level-one-review.md](level-one-review.md).

## Alpha agent pass (QA_S01_02, 2026-12-10)

The owner settled on 2026-12-10 that the terminal app is retired and an agent plays the agent CLI,
so this rerun of the M5-18 driver is the alpha pass; a person tests the web app, and an agent will
later test it through WebMCP (story S32). The command is the same as above. Two driver fixes came
first: a spell's mana is now computed (DE_S02_05), so the driver prices a spell with
`casting_reference.spell_cost`; and a cast now hands the `casting` command its `target` (HP,
resist, evasion, attributes, the insight skill, and a save roll), so the command applies the
damage through the combat steps and the driver no longer does it by hand (M3-18).

All eight sessions reach level 30 and replay to the same actor [V 2026-12-10, the driver's replay
check on each file].

| Build | Won / fled / lost | Monster hit rate | Player hit or cast rate | Skill at the cap, by level | Steps | Replays |
| --- | --- | --- | --- | --- | --- | --- |
| Archer (`ranged_bows`) | 13 / 17 / 0 | 73% | 67% | bows 8, evasion 13, light_armor 26, stealth 17 | 1030 | yes |
| Black and orange mage (`caster_black_orange`) | 14 / 16 / 0 | 73% | 93% | black_magic 6, evasion 10, orange_magic 8 | 1030 | yes |
| Blades fighter (`melee_blades`) | 8 / 22 / 0 | 75% | 64% | athletics 27, blades 8, evasion 14, heavy_armor 17 | 1070 | yes |
| Blue and green mage (`caster_blue_green`) | 26 / 4 / 0 | 73% | 87% | blue_magic 5, evasion 10, green_magic 8 | 761 | yes |
| Red mage (`caster_red`) | 26 / 4 / 0 | 81% | 93% | evasion 8, lore 10, red_magic 6 | 710 | yes |
| Spellblade (`hybrid_blades_red`) | 11 / 19 / 0 | 76% | 71% | blades 7, evasion 13, medium_armor 20, red_magic 10 | 1104 | yes |
| White and violet mage (`caster_white_violet`) | 25 / 5 / 0 | 73% | 90% | evasion 11, violet_magic 9, white_magic 6 | 820 | yes |
| Yellow and indigo mage (`caster_yellow_indigo`) | 10 / 20 / 0 | 74% | 87% | evasion 10, indigo_magic 8, yellow_magic 5 | 1021 | yes |

### Findings

| Finding | Filed as |
| --- | --- |
| No fight of 240 was lost, though monsters now hit 73 to 81 percent of their attacks (M5-18: 24 to 32; the quarter evasion band, GD_S01_09, and the level 1 pool, GD_S01_08). The driver strikes once a round, gives no build armor, gear, or background, and rests to full before every fight; the same gaps the level 1 review found in its own driver. | [QA_S01_07](../issues/open/QA_S01_07_driver-plays-the-rules.md), [level 1 review](level-one-review.md) |
| Weapon builds leave 17 to 22 of 30 fights unfinished after 12 rounds; casters 4 to 20. Main skills still reach 100 by level 5 to 9, and weapon damage does not grow. | [GD_S01_04](../issues/open/GD_S01_04_skill-damage-pacing.md) |
| 25 of 232 level-ups had no eligible perk for the build (M5-18: 94). 118 of 185 perks were never taken, and 81 name only targets no rule reads yet (`pending`). | [GD_S01_03](../issues/open/GD_S01_03_perk-throughput-veto.md), through the perk table in the [decision record](../decisions/QA_S01_02_alpha-playtest-human-cli.md) |
| The driver had stopped running (a spell's `cost.mana` was removed in DE_S02_05) and nothing noticed: no test runs it. | decision, no change |

No run produced a result that contradicts a vector, so no new vector came from these runs.
