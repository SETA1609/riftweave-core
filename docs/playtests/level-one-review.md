# Level 1 opening fight: review and decisions

Modified: 2026-12-10

What the QA_S01_05 results mean, what was decided, and which issue takes each change. The results are in [README.md](README.md#level-1-opening-fight-qa_s01_05-2026-12-09); the balance research written for them was checked against its sources and against the rules here. Tags follow AGENTS.md: **[V]** checked on 2026-12-10, **[A]** assumption, **[U]** unverified.

## What went wrong

In 1,600 fights no level 1 character lost; weapon builds hit 17 to 35 percent, mobs 3 to 6, and many fights did not end in 12 rounds. Four causes, in order of weight [V]:

1. **The driver does not play the rules.** One strike a round whatever the AP; a cast's damage skips the evasion band, crits, and fumbles; monster damage has no attribute modifier and no effects; no build has a background, gear, or armor; the fencer fights with a skill it did not tag.
2. **A level 1 monster has no skill growth.** `start + 17 × (level − 1)` is the bare start at level 1 (attack 11, evasion 13), while a level 1 player has spent a creation pool (27 to 38). A mob hits only on crits.
3. **Half the Evasion skill is too wide a band** for skills of 25 to 40 on both sides.
4. **HP against damage:** 55 to 81 HP against a mob's 1d6 cannot be lost, whatever the hit chance.

## Decisions (owner, 2026-12-10)

- **The evasion band is a quarter of Evasion** ([GD_S01_09](../issues/open/GD_S01_09_evasion-quarter-band.md)). The half band fails at both ends (see [the endgame](#evasion-at-the-endgame)).
- **Level 1 readiness comes from the background** (replaced 2026-12-11 by flat bonuses on at least three skills, with no trained-skill choice: [GD_S01_15](../issues/open/GD_S01_15_flat-background-bonuses.md)) ([GD_S01_10](../issues/open/GD_S01_10_background-trained-skill.md)): each background trains one fighting skill at +20, and a monster's main attack skill gets the same. This replaces a flat raise of every combat skill.
- **Fights are level-matched; role and count set the threat.** The pass test is one level 1 character against one boss-role mob, and against two standard mobs. The pass band: 65 to 85 percent won, 5 to 20 percent lost, 8 rounds or fewer, a round being the full AP spent ([QA_S01_07](../issues/open/QA_S01_07_driver-plays-the-rules.md)). Fighting higher-level monsters is not the baseline (see [why](#why-not-fight-up)).
- **The fight is checked by the driver, by an agent through MCP, and by a person in the app**, once MCP, the tooling, and the web app cover it ([QA_S01_14](../issues/open/QA_S01_14_level-one-agent-human-pass.md)).
- **Open, the owner's call in GD_S01_13:** lower player HP per END, or raise monster damage.

## The issues

| Issue | What | Needs |
| --- | --- | --- |
| [QA_S01_07](../issues/open/QA_S01_07_driver-plays-the-rules.md) | The driver plays the rules; rerun against both encounters | — |
| [GD_S01_08](../issues/open/GD_S01_08_monster-level-one-pool.md) | Monster growth counts the creation pool: `start + 17 × level` | — |
| [GD_S01_09](../issues/open/GD_S01_09_evasion-quarter-band.md) | `evasion_rate` = Evasion ÷ 4 | — |
| [GD_S01_10](../issues/open/GD_S01_10_background-trained-skill.md) | Backgrounds train one fighting skill (+20); monsters too | GD_S01_08 |
| [BE_S01_11](../issues/open/BE_S01_11_trained-skill-creation-command.md) | The creation command takes the trained skill | GD_S01_10 |
| [FE_S01_12](../issues/open/FE_S01_12_trained-skill-creation-step.md) | The creation flow picks it | BE_S01_11 |
| [GD_S01_13](../issues/open/GD_S01_13_level-one-damage-and-cost.md) | Damage against HP, and the price of level 1 spells | QA_S01_07, GD_S01_08 to 10 |
| [QA_S01_14](../issues/open/QA_S01_14_level-one-agent-human-pass.md) | Agent pass through MCP, human pass in the app | GD_S01_13, FE_S01_12, FE_S08_16, FE_S29_06 |

All of it bears on [GD_S01_04](../issues/open/GD_S01_04_skill-damage-pacing.md) (M5-50): main skills reach 100 by level 5 to 8, and a higher start brings that earlier unless growth slows.

## Evidence

### Hit chances

Hit chance is about `max(skill − band, crit window)`. This model matches the measured table within 1 to 2 points for the weapon builds [V].

| Change | Weapon builds | Blaster | Foe against characters |
| --- | --- | --- | --- |
| Today | 21–32% | 41%* | 5% |
| + monster pool (GD_S01_08) | 12–23% | 32% | 13–22% |
| + quarter band (GD_S01_09) | 20–31% | 40% | 21–25% |
| + trained skill +20 (GD_S01_10) | 40–51% | 60% | 36–40% |

\* 47 percent measured: the driver skips the band on spells.

### Damage against HP

A character after the three changes (45 percent to hit, 1d8 + 2) against 23-HP mobs hitting 40 percent, one strike a round, 12 rounds at most, 4,000 fights a row [A: the driver's current loop]:

| Character HP | Mobs | Mob damage | Won | Lost | Rounds to win |
| --- | --- | --- | --- | --- | --- |
| 75 (today) | 1 | 1d6 (today) | 85% | 0% | 7.7 |
| 75 | 1 | 2d8 + 3 | 81% | 6% | 7.6 |
| 75 | 2 | 1d6 + 3 | 14% | 9% | 10.8 |
| 45 | 1 | 1d6 + 3 | 84% | 4% | 7.7 |
| **45** | **1** | **2d6 + 2** | **76%** | **15%** | **7.4** |
| 45 | 1 | 2d8 + 3 | 62% | 33% | 7.0 |

A mob is a threat when a hit takes about a fifth of the character's HP. A bandit's authored `damage_force` 6 would bring its 1d6 to about 9.5, if the core applies it on a monster's attack [U].

### Evasion at the endgame

A defender with 100 Evasion against attackers of skill 100, 80, and 60; the dodge stance doubles the band, then Unarmored Grace tier 4 (+20) and Low Guard (+10) add; crit floor about 7 percent. **Bold** means hit only by crits.

| Attacker | Defender | Half band (before) | Quarter band (decided) |
| --- | --- | --- | --- |
| 100 | plain | 50% | 75% |
| 100 | dodge stance | **7%** | 50% |
| 100 | dodge + Grace t4 | **7%** | 30% |
| 100 | dodge + Grace t4 + Low Guard | **7%** | 20% |
| 80 | dodge stance | **7%** | 30% |
| 60 | dodge stance | **7%** | 10% |

With half the skill, a maxed dodger in the stance is immune to any attacker, and attack cannot grow past the cap. With a quarter, it stays the best defense and cuts an equal attacker to 20 to 30 percent.

### Why not fight up

A level 4 monster fights at start + 51: about 62 attack and 64 evasion, HP near 26 [A: average attributes]. A level 1 fencer (blades 27, Evasion 30) hits it only on crits (about 7 percent) and is hit about 47 percent. That is a wall, not a harder fight: skills grow 17 a level and HP barely. Fighting up becomes a second test (a level 1 character against a level 2 to 3 standard monster, 30 to 50 percent won) once GD_S01_04 makes a level gap a slope.

## Where the ideas come from

| System | Takeaway | Used for |
| --- | --- | --- |
| D&D 5e | About 65 percent to hit on level (CR 0–1/2: AC 13, +3); monsters hit PCs 40 to 50 percent; low level 1 HP | the hit band, the damage-to-HP ratio |
| Pathfinder 2e | Creature stats by level (level 1 AC 19/16/15/13); encounter budget by level offset; one same-level creature is an extreme threat for one PC | level-matched fights, threat by role and count |
| Fallout 1 and 2 | High base for combat skills plus tag (Small Guns 35 + AG in Fallout 1); skill points from Intelligence | the trained skill; INT keeps its part in the skill pool |
| Divinity: Original Sin 2 | 95 percent base accuracy; defense through armor layers; casting limited by AP and cooldowns | casters limited by a resource |
| RuneQuest (RQG) | d100 roll-under like ours; crits at 1/20 and specials at 1/5 of skill; starting weapon skills 65 to 95 percent from homeland and occupation; HP about 12 to 15 over hit locations; growth slows near the top | the trained skill from the background, lethality, the slower curve |

The research was checked: 5e AC 13 and +3 at low CR, PF2e level 1 AC, Fallout 1 Small Guns, and DOS2 base accuracy hold. Its "monsters hit PCs 50 to 65 percent" for 5e is 40 to 50 against AC 14 to 16. Its PF2e Strike and HP rows were not checked. DOS2 sources disagree on whether dodge multiplies or subtracts; nothing here depends on it. Its "skill 65 = 65 percent" does not hold here, because Riftweave subtracts a band.

## Sources

- 5e: [Monster Statistics by Challenge Rating (DMG table)](https://sghs.fireflycloud.net/resource.aspx?id=61387), [The Finished Book: baseline monster stats](https://tomedunn.github.io/the-finished-book/monsters/baseline-monster-stats)
- Pathfinder 2e: [Table 2–5: Armor Class](https://2e.aonprd.com/Rules.aspx?ID=2889), [EN World on the encounter budget](https://www.enworld.org/goto/post?id=7830487)
- Fallout: [Fallout engine calculations](https://falloutmods.fandom.com/wiki/Fallout_engine_calculations)
- Divinity: Original Sin 2: [Dodging (Fextralife)](https://divinityoriginalsin2.wiki.fextralife.com/Dodging), [Mechanics (ludo.guide)](https://www.ludo.guide/guide/divinity-original-sin-2/mechanics-2), [base accuracy (Steam)](https://steamcommunity.com/app/435150/discussions/0/1495615865208850908)
- RuneQuest: [The Game System](https://rqwiki.chaosium.com/rules/the-game-system.html) and [Combat](https://rqwiki.chaosium.com/rules/combat.html) (RQ wiki), [Quickstart Q&A](https://wellofdaliath.chaosium.com/cha4027-runequest-roleplaying-in-glorantha-quickstart-qa/), [Chapter 5 Q&A](https://wellofdaliath.chaosium.com/home/catalogue/publishers/chaosium/runequest-roleplaying-in-glorantha/cha4028-runequest-roleplaying-in-glorantha-qa-by-chapter/cha4028-runequest-roleplaying-in-glorantha-chapter-06-game-system/), [pregen folios](https://downloads.chaosium.com/runequest/reference-downloads/pre-gens/RuneQuest_Glorantha_Pregen_Folios.pdf), [elder race pregens](https://downloads.chaosium.com/runequest/reference-downloads/pre-gens/RuneQuest_Glorantha_Elder_Race_Adventurers.pdf), [Wikipedia](https://en.wikipedia.org/wiki/RuneQuest)
- In this repository: `docs/core/combat.md`, `docs/core/actor-sheet.md`, `ruleset/data/combat/pipeline.json`, `ruleset/data/progression/core.json`, `ruleset/data/derived/core.json`, `ruleset/data/casting/core.json`, `ruleset/data/backgrounds/core.json`, `ruleset/data/monsters/core.json`, `ruleset/scripts/level_one.py`
