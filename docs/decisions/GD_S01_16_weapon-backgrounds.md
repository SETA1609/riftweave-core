# GD_S01_16_weapon-backgrounds A background for every weapon skill

Date: 2026-12-12
Modified: 2026-12-13

- **Decision:** six backgrounds at the sizes the issue proposed (12, 10, 8): `pit_fighter`, `town_watch`, `gunner`, `caravan_guard`, `knife_thrower`, `duellist`. Every combat weapon skill is now raised by a background, and every background has at least three bonuses. [V 2026-12-12, `test_weapon_backgrounds.py`, `run_tests.py` 52 of 52, `validate.py`, `go test ./...`]
- **Categories:** the issue said `martial` and `roguish`; `backgrounds/core.json` uses `military` and `criminal`, so the five fighters are `military` and the knife thrower `criminal`.
- **Vectors:** each new background has a `check` vector in `creation.json` whose expected skills were written from the Python reference and then read by the Go core, so the two agree. The independent check is `test_weapon_backgrounds.py`: a new background's main skill is its bonus higher than the same draft with the noble scion, which raises no weapon.
- **Made with the test-first flow:** Sonnet wrote the tests and three hidden ones; two Haiku workers each wrote the six rows and both passed the gate; the first was kept (a healing potion for the pit fighter, a shield for the town watch). Descriptions and kits are starting proposals. [A]
- **Open:** magic colours (orange, yellow, blue, indigo, violet, black) still have no background; the sizes may move with `GD_S01_13`. [U]
