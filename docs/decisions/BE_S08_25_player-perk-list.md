# BE_S08_25_player-perk-list The perks a character holds, their ranks, and what each modifies (backend)

Date: 2026-12-10
Modified: 2026-12-13

- **Decision:** an operation of `progression` (`held`), not a new command: it reads the same features and the same emission as `take_perk` and `options`. [A]
- **Decision:** it takes the stored actor's `perks` map, key to rank, so perks, creation perks, and race traits list the same way, each with its `type`. The stored actor holds no race, so a race trait is listed when it is in that map. [A]
- **Decision:** the modifiers come from `data.Feature.EmitAt` in Go and `emit_perk` in Python, the emission the session already uses, so the list and a session agree. [V 2026-12-10, `held_perks.json` in both, through the CLI, HTTP, WebAssembly, and the core]
- **Built with:** the test-first flow: contract, stubs, and vectors first (the expected modifiers from the Python reference), two Haiku attempts against them. The Python stub first said to raise on an unknown key, unlike the other runners; it was corrected to answer `{"error": ...}` before the second attempt.
- **Open:** a page that shows the list (the player's session page, FE_S08_02). [U]
