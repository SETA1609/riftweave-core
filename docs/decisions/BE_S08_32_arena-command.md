# BE_S08_32_arena-command An arena: one character against a monster, turn by turn, with every round's AP accounted for (backend)

Date: 2026-12-11
Modified: 2026-12-13

- **Decision:** a kernel command `arena` (operations `start`, `act`, `turn_end`) runs a fight one turn at a time over `encounter`, `action_menu`, and `attack_sequence` ([sessions.md#the-arena](../backend/sessions.md#the-arena)). It adds no rule. As a session step it is campaign state, a `sessionStateAdapters` entry beside `encounter`, so it replays from the log. [V 2026-12-11, `arena.json` vectors in Python and through the Go package, `test_arena.py`, `arena_test.go`]
  - **The seed is the generator.** SplitMix64 at `seed + (draws + 1) * gamma`; the state keeps `seed` and `draws`, so a step is a pure function of its input and Python and Go draw the same rolls. The seed is at most 2^53 - 1 so JSON carries it exactly. [V 2026-12-11, both languages pass the same vectors]
  - **An attack draws for 8 strikes and keeps the ones made.** `attack_sequence` takes a roll per strike and ignores extra rolls [V 2026-12-11, run in Python]; the arena counts only the strikes in the result. [A: no entry makes more than 8]
  - **The verdicts** are `spent`, `held`, `passed`, and `unspent`. `unspent` is the arena's refusal, not a stored value: ending a turn with an affordable entry left without `pass: true` is an error that names the entry. An entry that costs 0 AP (`drop`) is never "affordable", or no turn could be spent. [A]
  - **`auto` ends with `pass: true`** when the pool did not divide into attacks (a 5 AP pool of 2 AP attacks leaves 1 AP and `move` costs 1), so an audit sees it as `passed`. The vectors use a 4 AP pool so both sides read `spent`. [A]
  - **The round limit** is 50 and ends a fight as `draw`, so two sides that cannot hurt each other do not loop. [A]
- **Differences from the issue:** the issue starts from a stored actor or saved character and monsters by key; this command takes each fighter's derived numbers (`menu`, `attacker`, `damage`, `dice`, `defender`) as input, as `encounter` takes initiative. Deriving them from a stored actor and a monster key is the held tools' job (`BE_S08_33`), which already carry the actor. The arena resolves attack entries only; a spell, stance, or order is refused by name.
- **Not done here:** monsters' own turn rule [U]; stamina and mana, which the menu reads when given; the held MCP tools (`BE_S08_33`) and the page (`FE_S08_34`).
