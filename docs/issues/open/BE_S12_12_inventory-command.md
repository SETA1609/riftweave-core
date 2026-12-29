#### BE_S12_12_inventory-command Change a character's items and coins as session steps (backend)
- Priority: high
- Needs: GD_S12_11_buy-carry-equip-rules
- Modified: 2026-12-29
- Was: BE_S09_11_inventory-command
- Do: A core command that applies the operations to the stored actor, over the CLI, HTTP, WebAssembly, and `search`/`execute`.
- Done when: the Go core passes the vectors and a replay gives the same actor.
