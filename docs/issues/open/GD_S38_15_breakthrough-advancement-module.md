#### GD_S38_15_breakthrough-advancement-module Breakthrough advancement module
- Priority: medium
- Needs: M1-03, PO_S28_21_licensing-audit-tag-v1, FE_S10_08_player-session-page
- Modified: 2026-12-29
- Was: GD_S31_03_breakthrough-advancement-module, GD_S15_04_breakthrough-advancement-module, POST-04, RW-34
- Delivery: After ordinary S12 advancement works, show one breakthrough in progression and on the level-up page. Disable it and replay ordinary advancement. [Check the same action across interfaces](../../../ROADMAP.md#feature-delivery).
- Do: After FE_S08_02 verifies an ordinary level-up, define a single breakthrough threshold and reward as an override of the advancement policy. Pin below, at and repeated attempts in vectors. Leave core advancement independent of alchemy.
- Files: ~6 (ruleset/modules/<module>/, docs/modules/<module>.md)
- See: docs/modules/advancement.md
- Done when: manifest, data, and vectors; core unchanged.
