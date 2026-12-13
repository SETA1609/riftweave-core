# roll-target.ts

Modified: 2026-12-11

`rw-roll-target` (FE_S22_04): the d100 check block of the character sheet mockup. It computes nothing; every number is the `resolution` command's ([resolution.md](../../../../docs/core/resolution.md)).

- **Input.** `request` is the check without its roll: the actor's skills and attributes, the `skill`, and the `modifiers`. `situational` lists modifiers a table may press on or off; each adds a `situation:<key>` modifier to what is asked. `roller` gives the roll (the browser's d100 unless a spec passes one).
- **The target** is read from the core: whenever the request changes the block asks `resolution` once with a probe roll (`TARGET_PROBE_ROLL`, never shown) and shows `≤ N%`. The base is the actor's value for the skill and each modifier is listed with its source, both read from the request.
- **A roll** is the d100 button, or a physical roll typed in and used as it is. Either goes to `resolution`; the block shows the roll, the margin when there is one, and a tag: `CRIT` or `FUMBLE` when the core's tags say so, else `PASS` or `FAIL` from `success` (`outcomeOf`). A change to the request clears the result, since it no longer belongs to the check. `resolved` emits it for the page.
- **Words** are `roll_target.*` locale keys.

References: [frontend.md#conventions](../../../../docs/backend/frontend.md#conventions), [design guide](../../../../docs/design/README.md#components).
