# Playtests

Modified: 2026-11-15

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

The review of these results, the owner's decisions of 2026-12-10, and the issues they filed: [level-one-review.md](level-one-review.md).
