# GD_S08_14 What a character can do on their turn, and what it costs: the action menu rules

Date: 2026-12-10
Modified: 2026-12-13

- **Decision:** a kernel function `action_menu` lists every action the actor holds, by kind (`action`, `attack`, `maneuver`, `stance`, `spell`, `order`), each with `ap`, `stamina`, `mana` for a spell, `attack` for a maneuver, `available`, and a `why` when it is not; and `end_turn` (`held`, `guard`) for passing. The rule is `docs/core/actions.md#the-action-menu`; the reference is `run_action_menu` in `kernel_reference.py`; 11 vectors in `action_menu.json` and 29 unit tests (`test_action_menu.py`) cover every kind and every `why`, Sidestep's dodge at 2, two light weapons, a full attack short of AP, a maneuver its perk unlocks, and Quick Caster. [V 2026-12-10, Python]
- **Decision:** `why` is the first that applies of `loadout`, `condition`, `no_summon`, `ap`, `mana`, `stamina`; `mana` and `stamina` are checked only when the caller gives them. A block needs a shield or buckler in the off hand, a maneuver its `ranges` and `weapon_properties`, a stance what `stance_misfit` asks. [A]
- **Decision:** the order entry is the `command` row's cost (2); a perk's `command.ap` is what the ordered summon gains, not what the order costs. A spell's `mana` is the spell's cost from its effects, before the caster's discount; the price a caster pays is `spellcraft list`'s (BE_S08_26). [A]
- **Decision:** the actions in the menu are every `actions/core.json` row except the loadout attacks, `cast`, and `command`, so the S19 rows (`draw`, `sheathe`, `drop`, `swap`, `reload`) and `inspire` are in already. [V 2026-12-10]
- **Why:** owner request, 2026-11-19: a player in combat sees what their character can do and what it costs, as a menu; no kernel function answered it.
- **Differences from the issue:** the issue counted 14 action rows; `actions/core.json` has 19 now, 13 of them `action` entries. `end_turn` is in, since GD_S19_05 has landed. `test_action_menu.py` is beyond the file list.
- **Risk: not mergeable alone.** Go runs every vector file and `test_contract.py` wants a contract per vector function, so `go test ./...` (55 `action_menu` runs) and `test_contract.py` fail until `BE_S08_15_action-menu-command-cli` adds the command; the issue says this lands with it or after it. Every other check passes. [V 2026-12-10]
- **Open:** should a locked action show, greyed out, with the perk that unlocks it, so a player can plan a build from the menu [U]?
