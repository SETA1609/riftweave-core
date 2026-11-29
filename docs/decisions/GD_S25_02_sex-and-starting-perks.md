# GD_S25_02_sex-and-starting-perks Sex and the starting perk as creation rules

Date: 2026-11-29

- **Decision (the spec step):** the `creation` block of `progression/core.json` gains `sexes` (`male`, `female`, each a key and a label), `sexless_creature_types` (creature type refs: construct, undead, elemental, ooze, plant), and `starting_perks` (0); a new modifier target `starting_perks` raises it. Written in docs/modules/character-creation.md (step 1, a "Sex" section, and step 7) and docs/core/progression.md#character-creation (rules 9 and 10).
- **Ambition moves:** `human_ambition`'s modifier now adds 1 to `starting_perks`, not `creation_perks`, so a human takes up to 2 trade-off traits like anyone else and one starting perk, as its description and step 7 always said [A, the owner confirms]. The `creation_perks` target stays for other sources.
- **The worked example** (Lira, the human scout) takes *Fast Shot* as one of her two creation perks and *Ever Watchful* (`per ≥ 6`) as her starting perk.
- **Not here:** storing `sex` and the starting perks on the stored actor, and the flow's `sex` and `perks` steps, are BE_S25_03; this issue gives only the rules data they read. Until then `starting_perks` is `pending` in modifier_targets, since no command reads it [A].
- **The `none` reading is data, not a choice:** sexless creature types are named once in `creation`, so a module adds one there rather than marking each race or monster [A].
