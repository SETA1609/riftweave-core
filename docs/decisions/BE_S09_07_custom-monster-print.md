# BE_S09_07_custom-monster-print Custom NPCs and monsters, printed

Date: 2026-12-04
Modified: 2026-12-13

- **A GM's row is `custom` on `print` kind `monster`,** beside the composed `monster` input it already took, so an existing caller does not change [A].
- **Composition is a Go package, `backend/internal/monster`,** with `validate.py`'s steps and refusals; all 59 core monsters compose equal to Python's in a one-off comparison [V 2026-12-04]. No shared vector keeps the two together yet [U].
- **A custom monster may be built on a core monster.** The Python custom check refused that, since it resolved the row alone; it now stands the core rows beside it. One built on another custom monster is not supported [A].
- **The GM's list has no store of its own:** `bestiary` takes the rows as `custom` and names them `custom:monster/<key>`; the app keeps them. `BE_S20_03` adds saving and listing commands [A].
- **The print block now passes a row's perks and maneuvers to `monster_sheet`,** so a perk such as Hardened Hide reaches the printed HP.
- **`print` kind `npc` takes `npcs`,** a list of label and actor, so several blocks share a page [A].
- **The web app does not read `monster` files yet;** that and the pages are `FE_S09_08`.
- **Open, found here, not fixed:** `catalog` composes a monster without its templates or its creature type's growth, so the bestiary and compendium show `dire_wolf` labelled "Wolf" with strength 6, where `validate.py` gives "Dire Wolf" with 7 [V 2026-12-04, `catalog get` against `_resolve_monster_bases`]. `backend/internal/monster` composes it right, so `catalog` can use it; that needs its own issue.
- **Check:** `go test ./...`, the Python tests, validation, and the frontend unit tests and build pass [V 2026-12-04]. Nothing was printed on paper [U].
