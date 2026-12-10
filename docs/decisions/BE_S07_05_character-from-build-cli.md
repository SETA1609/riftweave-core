# BE_S07_05_character-from-build-cli A new character from a suggested build, in both apps (backend)

Date: 2026-12-10

- **Decision:** one command, `build`, with `list` and `apply` (`backend/contract/build.json`, the rules in `docs/backend/builds.md`); its MCP tool is generated from the contract. `apply` is a creation `finish` of a draft made from the build, then a replay of each level through `progression` `level_up` and `take_perk`. [V 2026-12-10, a Python prototype of the reference agrees with `build_reference.play` on every core build's skills and perks at levels 1, 5, 10, and 30 with no race and no background]
  - **The player's choices are a creation `draft`**, not top-level `name`, `race`, `background`: the vector runners strip a vector's `name` field, so a top-level `name` could never be pinned by a vector, and the draft is the shape creation already takes. The build's attributes and creation perks replace the draft's `points` and `creation_perks`; the draft's `tag_skills` are added after the build's. [A]
  - **A build holds no race or background**, and the player still picks them (the issue's [A], kept). A human tags 4 skills, so the player adds one through `draft.tag_skills`. [A]
  - **Rolls are inputs, 0 when left out**, as the reference never rolls (docs/core/progression.md, rule 3) and the builds are checked at the lowest roll. A roll out of range is an error, not a stop. [A]
  - **The pool follows the build checker:** the held features' `skill_point_pool` modifiers every level and `starting_skill_points` at level 1, as `build_reference.py` checks the builds, so a build the checker passes reaches every level here too with no race. Both targets stay `pending` in `modifier_targets` while no vector names them literally. [A]
  - **The sheet's attributes are creation's** (after race and creation perks), fixed for the replay; no core level perk changes an attribute. [V 2026-12-10, read features/core.json for every perk the builds name] A module perk that adds to an attribute would not count until the replay re-reads them. [U]
  - **Stop, not error:** a data build that cannot reach a level returns the actor at the level before, with `stopped` (level, message). A custom build with any problem is refused, as the issue asks. A data build is not checked before apply. [A]
  - **`build_key`** on the stored actor is the build's bare key, as the stored actor's other keys are; only for showing the suggested perk at a later level-up. [A]
  - **File kind `build`:** `file.json` checks the row against `build.schema.json`; the rules are `list` with the row in `custom`. The frozen terminal app's `files.Kinds` is not changed (PO_S23_02). [A]
  - **Pages** are given for core builds only, by path and the label's anchor. [A]
  - **Spells** of a build are not learned by `apply`; it takes only the perks of `perks_by_level`. [A]
- **Open:**
  - **A race can break a build** [V 2026-12-10, prototype]: a hill dwarf (AGI -1) two-handed fighter stops at level 6 (`follow_up` needs AGI 5); with a scout background only a human reaches level 30 in all twelve builds, and every other playable race stops at least one build before 30 (elves on END, catmen on WIL, wolfmen on INT, dwarves on AGI). `docs/modules/builds/README.md` says race and background only help; that is not so for a negative race modifier. Whether builds should carry a per-race point-buy, or the page should warn, is a GD question. [U]
  - Module builds are listed by Go (from the module manifests) but not by the Python reference, which reads core data only; no module has builds today. A module build whose perks are module refs cannot pass creation, which reads `core:` refs only. [U]
  - A custom build whose key repeats a core key keeps that key as its `build_key`. [U]
- **Risk:** `list` replays every build to `max_level` on each call (12 builds, 30 levels); about 0.4 s in the Python reference, cheap in Go. A list of many custom builds is slower. [A]
