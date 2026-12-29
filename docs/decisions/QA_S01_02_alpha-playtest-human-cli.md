# QA_S01_02 Alpha playtest through the human CLI

Date: 2026-12-10
Modified: 2026-12-13

- **Decision:** the alpha pass is agent-played through the agent CLI. The owner settled on 2026-12-10 that the terminal app is retired (PO_S23_02), an agent tests the agent CLI, a person tests the web app, and an agent will later test the web app through WebMCP (story S32). So the human pass M5-18 left open is not run; this rerun of `ruleset/scripts/playtest_driver.py` closes the issue. [V 2026-12-10, owner]
- **Decision:** eight builds, not five: melee, ranged, five casters that together cover the nine colors, and a spellblade. All eight saved sessions (`docs/playtests/sessions/`) reach level 30 and replay to the same actor. [V 2026-12-10, the driver's `session replay` check]
- **Decision:** two driver fixes, no rule change. A spell's mana is computed (DE_S02_05), so the driver prices it with `casting_reference.spell_cost`; and a cast passes the `casting` command its `target`, so the command applies the damage through combat steps 2 to 8 (M3-18) instead of the driver. [V 2026-12-10]
- **Decision:** each finding is an issue or a decision ([README](../playtests/README.md#alpha-agent-pass-qa_s01_02-2026-12-10)): QA_S01_07 (the driver plays one strike a round with no gear; no fight was lost), GD_S01_04 (fights that do not end; skills at 100 by level 5 to 9), GD_S01_03 (level-ups with no eligible perk; perks never taken). No run contradicted a vector, so none became one. [V 2026-12-10]
- **Why:** an agent can play every step through real core calls and replay it, which is what this issue needs to check; what a person decides is better found in the web app, where they play.
- **Open:** what a person has to decide is still not measured: the driver follows a fixed build plan (its first-choice perks, then the first eligible perk by key), so a perk early in the alphabet is over-counted. The web app pass and the WebMCP agent (story S32) are where it gets measured. [A]
- **Risk:** no test runs the driver, so it broke silently when DE_S02_05 removed `cost.mana`. A rerun is the only check. [V 2026-12-10]
- **Risk:** a perk that names only `pending` targets changed nothing in these runs: no rule reads those targets yet. 81 of 185 perks are such.

## Perks: how often the runs took each, and what it changes

Runs is how many of the eight builds took the perk; ranks taken counts each rank. Each modifier shows the kind of target it names: an attribute, a skill, a derived stat, an action, or a damage type (for `resist`) is read by a kernel rule; `kernel` is a `modifier_targets` row a vector covers; `pending` is a row no rule reads yet. A perk with no modifier unlocks a maneuver, a stance, or a summon template, or carries a `command`, `share`, `summon_bonus`, `bound_weapon_effects`, or `rider` block. 185 perks; 118 were never taken; 81 name only pending targets.

| Perk | Runs | Ranks taken | What it changes |
| --- | --- | --- | --- |
| `arcane_reservoir` | 6 of 8 | 18 | `add mp 10` (derived) |
| `archmage` | 4 of 8 | 4 | `multiply spell_cost 0.8` (kernel) |
| `armored_evasion` | 2 of 8 | 6 | `add evasion 5` (skill) |
| `arrow_storm` | 0 of 8 | 0 | unlocks `maneuver/arrow_storm` |
| `assassin` | 1 of 8 | 1 | `grant sneak_attack_crit 1` (pending) |
| `backstab` | 1 of 8 | 1 | `multiply sneak_attack_damage 1.5` (pending) |
| `ball_through_plate` | 0 of 8 | 0 | `add long_gun_armor_pierce 25` (pending) |
| `bardic_anthem` | 0 of 8 | 0 | `add persuasion 5` (skill); `share` |
| `bardic_inspiration` | 0 of 8 | 0 | `add persuasion 5` (skill); `share` |
| `bare_knuckle` | 0 of 8 | 0 | unlocks `stance/bare_knuckle` |
| `barrel_to_the_ribs` | 0 of 8 | 0 | `grant pistol_melee_shot 1` (pending) |
| `battle_tempo` | 8 of 8 | 8 | `add ap 1` (derived) |
| `beast_friend` | 0 of 8 | 0 | `add animal_handling 10` (skill) |
| `berserker` | 1 of 8 | 1 | `multiply damage_below_half_hp 1.2` (pending); `add evasion -10` (skill) |
| `bind_and_wrench` | 2 of 8 | 2 | unlocks `maneuver/disarm` |
| `bodkin_point` | 0 of 8 | 0 | `add heavy_bow_armor_pierce 25` (pending) |
| `bolt_and_board` | 0 of 8 | 0 | `add hand_crossbow_after_block_ap -1` (pending) |
| `bonded_marksman` | 0 of 8 | 0 | `add agi 1` (attribute); `add per 1` (attribute) |
| `bonded_vanguard` | 0 of 8 | 0 | `add str 1` (attribute); `add end 1` (attribute) |
| `boss_strike` | 0 of 8 | 0 | `add boss_strike 1` (kernel) |
| `brace_of_pistols` | 0 of 8 | 0 | `grant second_pistol_draw_free 1` (pending); `add two_pistol_attack 10` (pending) |
| `brawler` | 0 of 8 | 0 | `add unarmed_damage 2` (kernel) |
| `breach_load` | 0 of 8 | 0 | `add scatter_burst_reach 1` (pending) |
| `brutal_charge` | 0 of 8 | 0 | `grant heavy_power_attack_surcharge_ignored 1` (pending) |
| `buckler_play` | 0 of 8 | 0 | unlocks `stance/buckler_play` |
| `bulwark` | 0 of 8 | 0 | `grant bulwark 1` (kernel) |
| `carry_through` | 2 of 8 | 2 | `grant carry_through 1` (kernel) |
| `catch_breath` | 1 of 8 | 1 | `grant catch_breath 1` (pending); `add second_wind_hp 20` (pending) |
| `circle_cut` | 0 of 8 | 0 | `grant can_circle_cut 1` (kernel) |
| `commanding_summons_magic` | 0 of 8 | 0 | `add persuasion 5` (skill); `summon_bonus` |
| `commanding_summons_physical` | 0 of 8 | 0 | `add intimidation 5` (skill); `summon_bonus` |
| `conjurer` | 1 of 8 | 1 | `multiply summon_duration 1.5` (pending) |
| `crossed_guard` | 2 of 8 | 2 | `add two_weapon_evasion_band 5` (kernel) |
| `crushing_blow` | 0 of 8 | 0 | `add ignore_armor_dr 2` (pending) |
| `diplomat` | 0 of 8 | 0 | `grant hostile_parley 1` (pending) |
| `drilled_hands` | 8 of 8 | 8 | `add swap -1` (action) |
| `easy_stride` | 1 of 8 | 1 | `grant medium_armor_surcharge_ignored 1` (pending) |
| `elemental_harmony` | 5 of 8 | 5 | `add generating_multiplier 0.25` (pending) |
| `elemental_kinship` | 1 of 8 | 1 | `add bonded_element_damage 4` (kernel) |
| `empath` | 0 of 8 | 0 | `add insight 10` (skill) |
| `espada_y_daga` | 1 of 8 | 1 | unlocks `stance/espada_y_daga` |
| `ever_watchful` | 1 of 8 | 1 | `add initiative 10` (derived); `grant surprise_immune 1` (pending) |
| `executioner` | 0 of 8 | 0 | `multiply crit_damage 1.5` (pending) |
| `far_mark` | 0 of 8 | 0 | `multiply heavy_bow_range 1.5` (pending); `grant held_breath_long_range 1` (pending) |
| `fast_reload` | 0 of 8 | 0 | `add reload -1` (action) |
| `fates_reprieve` | 0 of 8 | 0 | `add reroll_per_rest 1` (pending) |
| `fencers_measure` | 0 of 8 | 0 | unlocks `stance/fencers_measure` |
| `field_command` | 0 of 8 | 0 | `command` |
| `field_medic` | 0 of 8 | 0 | `multiply medicine_healing 1.5` (kernel) |
| `fleet_footed` | 1 of 8 | 1 | `add speed 1` (pending) |
| `flowing_step` | 0 of 8 | 0 | `grant flowing_step 1` (pending) |
| `follow_up` | 8 of 8 | 8 | `add full_attack_strikes 1` (kernel) |
| `fortune_favored` | 0 of 8 | 0 | `add crit_window 3` (pending) |
| `forward_guard` | 2 of 8 | 2 | unlocks `stance/forward_guard` |
| `full_draw` | 0 of 8 | 0 | `add heavy_bow_strength_damage 3` (pending) |
| `full_weight` | 2 of 8 | 2 | `multiply melee_damage 1.25` (pending) |
| `gap_finder` | 1 of 8 | 1 | `add ranged_crit_window 10` (pending) |
| `ghost` | 1 of 8 | 1 | `multiply detection_chance 0.75` (pending) |
| `glassfire_conjuring` | 0 of 8 | 0 | unlocks `material/obsidian` |
| `guardian` | 0 of 8 | 0 | `add guardian 1` (pending) |
| `haggler` | 0 of 8 | 0 | `add barter_shift 5` (pending) |
| `hallowed_conjuring` | 0 of 8 | 0 | `bound_weapon_effects` |
| `hamstring_shots` | 0 of 8 | 0 | `rider` |
| `hand_to_throw` | 0 of 8 | 0 | `grant thrown_draw_free 1` (pending) |
| `hardened_hide` | 8 of 8 | 24 | `add hp 15` (derived) |
| `heads_down` | 1 of 8 | 2 | unlocks `maneuver/pinning_shot`; unlocks `maneuver/pinning_fire` |
| `healer` | 1 of 8 | 2 | `multiply green_magic_magnitude 1.15` (pending) |
| `heart_seeker` | 0 of 8 | 0 | `grant held_breath_crit_dice 1` (pending) |
| `heavy_armor_expert` | 0 of 8 | 0 | `multiply heavy_armor_surcharge 0.5` (pending) |
| `hip_shot` | 0 of 8 | 0 | `add guns_crit_window 5` (pending) |
| `hooking_blows` | 0 of 8 | 0 | `rider` |
| `hot_loads` | 0 of 8 | 0 | `add bullet_burst_radius 1` (pending) |
| `illusionist` | 1 of 8 | 1 | `multiply yellow_magic_duration 1.25` (pending) |
| `intimidating_presence` | 0 of 8 | 0 | `add intimidation 10` (skill) |
| `iron_drill` | 0 of 8 | 0 | `command` |
| `iron_fist` | 0 of 8 | 0 | `multiply unarmed_strike_damage 1.5` (pending) |
| `iron_stomach` | 1 of 8 | 1 | `add poison_resistance 25` (pending); `add disease_resistance 25` (pending) |
| `kindred_focus` | 1 of 8 | 1 | `add red_magic 10` (skill); `add orange_magic 10` (skill); `add yellow_magic 10` (skill); `add green_magic 10` (skill); `add blue_magic 10` (skill); `add indigo_magic 10` (skill); `add violet_magic 10` (skill); `add white_magic 10` (skill); `add black_magic 10` (skill) |
| `kindred_mind` | 1 of 8 | 1 | `add int 1` (attribute); `add wil 1` (attribute) |
| `knife_fan` | 0 of 8 | 0 | unlocks `maneuver/knife_fan` |
| `knuckle_shot` | 1 of 8 | 1 | unlocks `maneuver/disarming_shot` |
| `leader` | 0 of 8 | 0 | `add aura_ally_attack 5` (pending) |
| `lever_cock` | 0 of 8 | 0 | `grant hand_crossbow_free_reload 1` (pending) |
| `light_fingers` | 0 of 8 | 0 | `add sleight_of_hand 10` (skill) |
| `lingering_conjuring` | 0 of 8 | 0 | `bound_weapon_effects` |
| `lobbing_arm` | 0 of 8 | 0 | `grant lobbing_arm 1` (kernel); `multiply grenade_range 1.5` (pending) |
| `locksmith` | 0 of 8 | 0 | `add lockpick 10` (skill) |
| `long_guard` | 2 of 8 | 2 | unlocks `stance/long_guard` |
| `long_throw` | 1 of 8 | 1 | `multiply thrown_range_penalty 0.5` (pending) |
| `loose_and_step` | 0 of 8 | 0 | `add free_move_after_light_bow 1` (pending) |
| `low_aim` | 0 of 8 | 0 | unlocks `maneuver/tripping_shot` |
| `low_guard` | 8 of 8 | 8 | unlocks `stance/low_guard` |
| `low_sweep` | 0 of 8 | 0 | unlocks `maneuver/trip` |
| `magazine_drill` | 0 of 8 | 0 | `add repeating_magazine 2` (pending); `add pinning_fire_rounds -1` (pending) |
| `mailed_casting` | 4 of 8 | 12 | `multiply armor_cast_penalty 0.75` (kernel) |
| `mana_flow` | 5 of 8 | 5 | `multiply mp_regen 1.25` (pending) |
| `marksman_ascendant` | 0 of 8 | 0 | `add agi 1` (attribute); `add per 1` (attribute) |
| `master_alchemist` | 0 of 8 | 0 | `multiply potion_magnitude 1.25` (pending) |
| `master_smith` | 0 of 8 | 0 | `add crafted_quality 1` (pending) |
| `meditative` | 5 of 8 | 5 | `multiply rest_mp 1.5` (pending) |
| `menacing` | 0 of 8 | 0 | `grant frighten_on_crit 1` (pending) |
| `necromancer` | 1 of 8 | 1 | `add thrall_limit 1` (pending) |
| `night_eyes` | 1 of 8 | 1 | `grant darkvision 1` (pending); `add darkvision_range 6` (pending) |
| `off_hand_drill` | 2 of 8 | 2 | `add mainhand_penalty 10` (kernel); `add offhand_penalty 10` (kernel) |
| `pack_mule` | 1 of 8 | 2 | `add carry 25` (derived) |
| `parting_shot` | 0 of 8 | 0 | `grant parting_shot 1` (pending) |
| `phalanx` | 0 of 8 | 0 | unlocks `stance/phalanx` |
| `piercing_conjuring` | 0 of 8 | 0 | `bound_weapon_effects` |
| `pincer_strike` | 1 of 8 | 1 | `add beside_summon_attack 10` (kernel) |
| `polyglot` | 6 of 8 | 6 | `add languages 2` (pending) |
| `powder_kick` | 0 of 8 | 0 | `grant powder_kick 1` (pending) |
| `practiced_ramrod` | 0 of 8 | 0 | `add pistol_reload_ap -1` (pending) |
| `precise_thrust` | 0 of 8 | 0 | `add piercing_crit_window 5` (pending) |
| `press_on` | 1 of 8 | 1 | `add full_attack_strikes 1` (kernel) |
| `pyromancer` | 2 of 8 | 4 | `multiply red_magic_magnitude 1.15` (pending) |
| `quarrel_through_mail` | 0 of 8 | 0 | `add crossbow_armor_ignore 25` (pending) |
| `quick_caster` | 0 of 8 | 0 | `add cast -1` (action) |
| `quick_learner` | 6 of 8 | 6 | `add skill_points_per_level 2` (pending) |
| `quick_nock` | 0 of 8 | 0 | `add light_bow_attack_ap -1` (pending) |
| `ready_hand` | 2 of 8 | 2 | `add swap_cost -1` (pending) |
| `reaping_arc` | 1 of 8 | 1 | `grant reaping_arc 1` (kernel) |
| `reversed_grip` | 0 of 8 | 0 | `grant pistol_butt_strike 1` (pending) |
| `riposte` | 1 of 8 | 1 | `grant riposte 1` (kernel) |
| `running_archer` | 0 of 8 | 0 | `grant running_archer 1` (pending) |
| `scavenger` | 0 of 8 | 0 | `add loot_roll 10` (kernel) |
| `scholar` | 1 of 8 | 1 | `add lore 10` (skill) |
| `scissor_cut` | 0 of 8 | 0 | `grant scissor_cut 1` (kernel) |
| `shared_wellspring` | 1 of 8 | 1 | `multiply spell_cost 0.8` (kernel) |
| `sharp_orders` | 0 of 8 | 0 | `add command -1` (action) |
| `shield_rest` | 0 of 8 | 0 | `add hand_crossbow_still_attack 10` (pending) |
| `shield_training` | 0 of 8 | 0 | `add shield_dr 2` (kernel) |
| `shield_wall` | 0 of 8 | 0 | `add block_band 3` (kernel) |
| `short_fuse` | 0 of 8 | 0 | `add grenade_area_roll -10` (pending) |
| `shoulder_brace` | 0 of 8 | 0 | `add long_gun_still_attack 10` (pending) |
| `sidestep` | 2 of 8 | 2 | `add dodge -1` (action) |
| `silver_tongue` | 0 of 8 | 0 | `add persuasion 10` (skill); `add barter_shift 10` (pending) |
| `skalds_saga` | 0 of 8 | 0 | `add intimidation 5` (skill); `share` |
| `skalds_war_chant` | 0 of 8 | 0 | `add intimidation 5` (skill); `share` |
| `skipping_edge` | 0 of 8 | 0 | `add thrown_carry_reach 2` (pending); `add thrown_carry_attack -10` (pending) |
| `smooth_liar` | 0 of 8 | 0 | `add deception 10` (skill) |
| `snap_cut` | 8 of 8 | 8 | unlocks `maneuver/quick_strike` |
| `sniper` | 0 of 8 | 0 | `multiply ranged_range_penalty 0.5` (pending) |
| `spell_ward` | 0 of 8 | 0 | `add spell_ward 1` (kernel) |
| `steady_aim` | 0 of 8 | 0 | `add aimed -1` (action) |
| `still_hunter` | 0 of 8 | 0 | `add long_gun_held_breath_crit_window 5` (pending); unlocks `maneuver/held_breath` |
| `streetwise` | 0 of 8 | 0 | `add fence_shift 10` (pending) |
| `stripping_shots` | 0 of 8 | 0 | `rider` |
| `summon_ancient` | 0 of 8 | 0 | `add orange_magic 5` (skill); unlocks `monster_template/ancient` |
| `summon_angelic` | 1 of 8 | 1 | `resist radiant 5` (damage type); unlocks `monster_template/angelic` |
| `summon_demonic` | 0 of 8 | 0 | `resist fire 5` (damage type); unlocks `monster_template/demonic` |
| `summon_dire` | 1 of 8 | 1 | `add orange_magic 5` (skill); unlocks `monster_template/dire` |
| `summon_elder` | 0 of 8 | 0 | `add orange_magic 5` (skill); unlocks `monster_template/elder` |
| `summon_host` | 0 of 8 | 0 | `add summon_limit 1` (kernel) |
| `summon_otherworldly` | 0 of 8 | 0 | `resist psychic 5` (damage type); unlocks `monster_template/otherworldly` |
| `summon_retinue` | 0 of 8 | 0 | `add summon_limit 1` (kernel) |
| `survivor` | 2 of 8 | 2 | `grant last_stand 1` (pending) |
| `telekinetic` | 1 of 8 | 1 | `multiply indigo_magic_range 1.5` (pending) |
| `tempered_conjuring` | 0 of 8 | 0 | unlocks `material/steel` |
| `three_on_the_string` | 0 of 8 | 0 | `add split_nock_strikes 1` (pending) |
| `through_and_through` | 0 of 8 | 0 | `grant through_and_through 1` (pending) |
| `thrown_mastery` | 0 of 8 | 0 | `add throwing_weapons_damage 2` (kernel) |
| `tight_choke` | 0 of 8 | 0 | `grant tight_choke 1` (kernel) |
| `tinkerer` | 0 of 8 | 0 | `add repair 10` (skill) |
| `tracker` | 0 of 8 | 0 | `add survival 10` (skill) |
| `transmuter` | 1 of 8 | 1 | `multiply blue_magic_duration 1.25` (pending) |
| `trap_sense` | 0 of 8 | 0 | `add trap_detect 15` (pending) |
| `twin_rhythm` | 0 of 8 | 0 | `add full_attack_off_strikes 1` (kernel) |
| `two_on_the_string` | 0 of 8 | 0 | `add split_nock_attack 0` (pending); unlocks `maneuver/split_nock` |
| `unarmored_grace` | 1 of 8 | 2 | `add unarmored_evasion_band 5` (kernel) |
| `unbinding_edge` | 0 of 8 | 0 | `bound_weapon_effects` |
| `unraveler` | 1 of 8 | 1 | `add dispel_level 1` (pending) |
| `unshaken` | 2 of 8 | 2 | `grant frightened_immune 1` (pending) |
| `unstoppable` | 0 of 8 | 0 | `grant staggered_immune 1` (pending) |
| `vanguard_ascendant` | 0 of 8 | 0 | `add str 1` (attribute); `add end 1` (attribute) |
| `voice_of_the_host` | 0 of 8 | 0 | `command` |
| `ward_breaker` | 5 of 8 | 5 | `add ignore_spell_resist 5` (pending) |
| `warded_mind` | 2 of 8 | 2 | `add mental_resist 10` (pending) |
| `watchful_aim` | 0 of 8 | 0 | unlocks `maneuver/trigger_watch` |
| `watchful_blade` | 0 of 8 | 0 | `grant reactions_from_agi 1` (kernel) |
| `wide_burst` | 0 of 8 | 0 | `add crossbow_burst_radius 1` (pending) |
| `wide_mouth` | 0 of 8 | 0 | `add scatter_cone_length 1` (kernel) |
| `wind_up` | 1 of 8 | 1 | unlocks `maneuver/heavy_swing` |
| `windlass_draw` | 0 of 8 | 0 | `grant windlass_draw 1` (kernel) |
| `wrenching_blows` | 1 of 8 | 1 | `rider` |
| `zealot` | 1 of 8 | 2 | `multiply white_magic_magnitude 1.15` (pending) |
