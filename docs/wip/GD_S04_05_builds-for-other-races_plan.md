# GD_S04_05 plan and problem (deleted in the docs commit)

## Problem [V 2026-12-10, BE_S07_05 prototype; issue]

Every core build is checked with no race, so only a human reaches level 30 in all twelve; every other playable race stops 5 to 11 of them (dwarves on AGI, elves on END, catmen on WIL, wolfmen on INT). The builds, their checks, and the `build` command exercise only humans.

## Scope of this branch [A]

Python and data: `race` on a build (schema, validator via the existing ref check), `build_reference.play` applying the race, at least four raced builds that reach level 30 with their race, the README. **Left to a follow-up:** a vector through `build apply` in Go. The Go `Check` replays with no race (`backend/internal/build/build.go`) and applying a race in Go is its own backend change; a shared vector now would fail the Go runner. The Go data loader must still read the new field.

## Contract

- `build.schema.json`: optional `race`, a `core:race/<key>` ref.
- `build_reference.attributes_with_race(build)`: the attributes after creation (`attributes_after_creation`) plus the attribute `add` modifiers of `ancestry_reference.race_modifiers(race)` (a subrace includes its parent's); a build with no race is unchanged.
- `build_reference.play(build)` reads attributes through it and reports `race ... is not a playable race` for a race that is unknown, a template (beastman), or an abstract parent (elf, dwarf): only standalone, subrace, and kin are playable.
- At least four builds name a playable non-human race (distinct races), each reaching level 30 with it; the pairing is chosen in the data step [U].

## Plan

1. Red (commit 2): `test_build_races.py` and the stub `attributes_with_race`.
2. Implementation (one Haiku worker): schema, `play`, data, Go struct if the loader needs the field.
3. Docs: README ("what a race does to a build", and the wrong sentence about race modifiers), decision, fragment, issue to `review`, delete this file.
