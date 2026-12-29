# BE_S08_26 A character's spells with their cost, and the spells it researched (backend)

Date: 2026-12-10
Modified: 2026-12-13

- **Decision:** the read is a `spellcraft` operation, `list`. It takes `caster.spells`, `caster.known`, `caster.skills`, and `modifiers`, and returns `spells` and `known`. Each entry in `spells` is `{spell, color, level, ap, mana, cast_threshold}`, in the caster's order. `ap` and `mana` are what `casting` spends for the same caster and modifiers, and they share code with it: the Go `spellcraft.CastAP` and `spellcraft.PaidCost`, and in Python `cast_ap` and `paid_cost`. `cast_threshold` is the spell's cost, as `craft` gives it. [V 2026-12-10, six `spellcraft` vectors whose numbers were taken from `casting` runs, Python and Go]
- **Decision:** in a session, the `spellcraft` step fills `caster` from the stored actor for `learn`, `research`, and `list`. For research and list that means the skills, the attributes, and the actor's modifiers; for list, also its spells. A research whose `outcome` is `learned` writes its `known` to `known_effects`. A failed research and a list write nothing. The research then replays and exports with the session, because a session exports its stored actor. [V 2026-12-10, `TestAResearchIsWrittenAndTheSpellListPricesACast`]
- **Decision:** `CastAP` and `PaidCost` moved from `casting` into `spellcraft`, and `casting` now calls them. `casting` already imports `spellcraft` (for `SpellMana`), so the other direction would be an import cycle. [V 2026-12-10, `go build`]
- **Why:** a player sees a spell's price before casting it, and the research they paid for is kept with their character.
- **Differences from the issue:** no new command or new `common.json` field. `known_effects` was already on the stored actor; the list is an operation of the existing `spellcraft` contract. The contract diagram and `openapi.d.ts` were regenerated.
- **Open:** the web page and MCP tool for the spell list belong to the frontend issue that shows the spells area. [A]
