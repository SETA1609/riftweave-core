# GD_S08_41_arena-fighter-build-rules The arena builds a fighter from who it is: the rules (ruleset)

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** `docs/backend/sessions.md#building-the-fighters` says where each field of an `arena_combatant` comes from (`derived`, `monster_sheet`, the skill read, the weapon row), the party and foe entries, the ids, the tie rule, and the refusals. No number is new. [A]
- **Worked fighters, as a fixture, not as an arena vector:** `arena.json` vectors run `arena start` on built fighters, and no operation builds them yet, so a vector there would fail in Go. The two fighters are in `ruleset/tests/fixtures/arena_fighters.json` and `scripts/test_arena_fighters.py` recomputes them (3 tests, passing). The pinned numbers (59 HP, initiative 5, Blades 40; 23 HP, Blades 30, Evasion 30) were first read from the commands and then checked by the test. [V 2026-12-16]
- **Choices to review:** (1) `damage.ability` is `agi` for a `finesse` weapon, else `str`; (2) a monster's weapon is its first attack's; (3) twins from one entry order by index through `rolls`, with no random roll; (4) a missing monster attribute reads 0, so the bandit's LCK is 0. All [A].
- **Left out, filed nowhere yet:** worn armor and a shield for a party fighter (`armor_dr` is 0 until `BE_S08_42`), and a monster's `effects` in the arena strike (the bandit's force damage and knockdown). Both are named in the doc as [U].
- **Limit of the test:** its foe builder knows one monster (the bandit); the Go builder reads any monster row. [A]
