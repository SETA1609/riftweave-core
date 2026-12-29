# PO_S01_17 Replace the trained skill with flat background bonuses and weapon backgrounds

Date: 2026-12-11
Modified: 2026-12-13

- **Decision (owner, 2026-12-11):** a background gives flat bonuses to at least three skills, so those start higher than the rest. There is no choice at creation. GD_S01_10's trained skill, one pick from a background's `trained_skills` for +20, is withdrawn: with `skill_bonuses`, `trained_skills` and `suggested_tag_skills`, one background carried three overlapping skill lists. The scout's bows was in all three.
- **Decision (owner, 2026-12-11):** weapon variety comes from more backgrounds, one per weapon skill or a hybrid, rather than a choice inside one background. GD_S01_16 proposes six hybrids so that each weapon skill no background raised today has one.
- **Decision (owner, 2026-12-11):** monsters lose `trained_skill` too. A GM writes a monster's skills, and keeping the word only for monsters would bring back the overlap.
- **Dropped:** BE_S01_11 (PR #617 closed without merging) and FE_S01_12. GD_S01_10 stays done; GD_S01_15 removes what it added.
- **Repointed:** QA_S01_14 needs GD_S01_16 in place of FE_S01_12. GD_S01_13 also needs GD_S01_15, because the bonus size changes how strong a level 1 character is.
- **Open:** GD_S01_10 gave +20 because level 1 characters were too weak to fight (`docs/playtests/level-one-review.md`). Whether a background's main skill now takes a larger flat bonus than today's +6 to +12 is GD_S01_15's to decide [U].
