# attack-panels

Modified: 2026-12-04

Three panels under the attack resolver (FE_S28_05), laid out after the actions panel, the AP boxes, and the resolver of the older bestiary mockup (since replaced, PO_S22_14). Each calls one command and shows its answer; none saves anything or holds a rule.

- **`rw-attack-sequence`** (`attack_sequence`): a whole attack action by loadout. The skill, LCK, defender, and damage type are the resolver's fields above it; the action, the two hands, the AP left, and the rounds carried are its own. Each roll row is one strike's attack and damage rolls; the core says which strikes it made and refuses a missing roll with its message. One foe, no maneuver, and no perks are sent. [A]
- **`rw-ammunition`** (`ammunition recover`): the rounds fired by kind, and the thrown weapons thrown.
- **`rw-ap-budget`** (`actions`): an actor's AGI and a list of actions; the pool, the cost, and what is left, as returned.
- **The choices** (hands, ammunition kinds) are the enums of `ruleset/schemas/schema.json`, and the actions are the rows of `ruleset/data/actions/core.json`, by their keys.

References: [combat.md](../../../../docs/core/combat.md), [actions.md](../../../../docs/core/actions.md).
