#### GD_S32_14_milestone-levelling-turns Table module: milestone levelling and standard turns
- Priority: low
- Needs: GD_S32_12_optional-defence-roll, FE_S10_08_player-session-page
- Was: GD_S16_03_milestone-levelling-turns, POST-12
- Delivery: Replay one S12 level-up and one core turn on their pages. Compare costs and choices with presets enabled and disabled. [Check the same action across interfaces](../../../ROADMAP.md#feature-delivery).
- Do: Two more table helpers. Milestone levelling: the referee grants a level at story points instead of tracking the XP curve (450 x L x (L - 1)). Standard turns: printed presets such as attack + move or cast + step, so the AP pool stays but nobody adds it up every round.
- Keys: levelling and turn-preset rows in `ruleset/modules/table/`
- Files: ~5 (ruleset/modules/table/, docs/modules/table.md, ruleset/tests/vectors/, docs/guide/gm.md)
- See: docs/core/actions.md, docs/modules/progression.md
- Done when: each preset fits the AP pool of every AGI from 1 to 10, with vectors; milestone levelling is documented in `gm.md`; with the module off, every core vector is unchanged.
