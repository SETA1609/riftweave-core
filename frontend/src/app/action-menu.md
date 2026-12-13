# action-menu.ts

Modified: 2026-12-11

`rw-action-menu` (FE_S08_16), the browser half of the `action_menu` command ([actions.md#the-action-menu](../../../docs/core/actions.md#the-action-menu)). It holds no rule: every entry, cost, and reason on it is the command's answer, in the API and the WebAssembly app alike.

- **Inputs.** `actor` (what the menu reads of it: attributes, perks as refs with a rank, spells, flags), `pool` (the AP a turn starts with, the bar's length), `mana` (shown when given), and the two-way `ap`, the AP left. The hands are two selects on the panel (`MAIN_HANDS`, `OFF_HANDS`, from `schema.json`'s `mainHand` and `offHand`), `one_handed` and `empty` at first, since a stored actor does not hold what it wields.
- **The question** is `{ actor, loadout, ap, mana?, turn_start: true }`, asked again whenever the actor, a hand, the AP, or the mana changes; an older answer that comes back late is dropped. There is no stamina: the web app has none (FE_S25_12), so the panel never sends it and shows only the AP and the mana.
- **The list** is one group per kind, in the order the command gives (actions, attacks, maneuvers, stances, spells, orders), each entry a button with its AP and, for a spell, its mana. An entry that is not available is disabled and says why in words (`action_menu.why_<why>`), not by colour alone.
- **A pick** emits `picked` (`{ key, kind, ap }`) and takes the entry's AP off `ap`; the menu then refreshes, so the full attack is out for `ap` once an attack has been taken. The AP spent is the one the menu printed; a full attack that spends the whole pool is `attack_sequence`'s to say. [A]
- **Where it shows.** The encounter tracker shows it under the turn when the actor on turn is a saved character; a monster or someone added at the table has no menu there (`menuActors`). `menuPerks` turns a stored actor's perks (a key to a rank) into the refs the command reads.

References: [encounter.md](encounter/encounter.md), [frontend.md#conventions](../../../docs/backend/frontend.md#conventions).
