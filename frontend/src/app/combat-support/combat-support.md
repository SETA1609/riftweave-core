# combat-support

Modified: 2026-12-29

`rw-combat-support` (FE_S28_06), the route `play/combat_support` under GM tools: the commands a table needs around an attack. Laid out as the older bestiary mockup's two panes (since replaced, PO_S22_14): the blocks listed on the left, the picked one on the right; one column on a phone. Nothing is saved to a game, and no rule is here.

| Block | Command | Inputs |
| --- | --- | --- |
| `rw-stance-block` | `stance` | the hands and the main weapon's skill, the perks, the active stance, and one event: take (at the start of the turn or mid-turn) or end |
| `rw-overwatch-block` | `overwatch` | the maneuver, the shooter's perk and rank, the weapon's properties, the hands, AP, rounds, and what the table saw |
| `rw-summons-block` | `command_summons` | the commander and perk, the summons, and the ones the order reaches |
| `rw-share-block` | `share` | one sharer: name, CHA, perk, rank, distance, and the turns elapsed |
| `rw-phase-block` (in `modules/wuxing/`) | `wuxing` | the two phases and magnitudes; listed only with the `wuxing` module enabled, and fetched as its own chunk (`@defer`) |

- **Keys are typed.** Perks and skills are keys the player types (`fencers_measure`, `piercing`); the page sends them as refs. The core refuses one that does not fit, with its message. [A]
- **One of each:** a stance event, a perk, and a sharer per call. [A]
- **The choices** are data: the hands and phases are the enums of `schema.json`, the stances the rows of `stances/core.json`. The two overwatch maneuvers are constants.

References: [combat.md](../../../../docs/core/combat.md), [actions.md](../../../../docs/core/actions.md), [commanding.md](../../../../docs/core/commanding.md), [share.md](../../../../docs/core/share.md), [wuxing.md](../../../../docs/modules/wuxing.md).

## Notes moved from the code

### `CombatSupport.constructor`

At `effect(() => {`:

The tab's label is a wuxing word: fetched only once the module is on.
