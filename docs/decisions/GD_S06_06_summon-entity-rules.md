# GD_S06_06_summon-entity-rules A summon is a record with an owner, and a minion is the same record (rules)

Date: 2026-12-16
Modified: 2026-12-23

- **Decision:** `docs/core/casting.md#the-summon-record` says a summon and a minion are one record (`id`, `owner`, `kind`, `group`, `monster`, `level`, `hp`, `conditions`, `modifiers`, `initiative`, `turns_left`), what a cast makes, and five end reasons (`dead`, `expired`, `limit`, `banished`, `owner_down`). `commanding.md` and `magic.md` point to it. The schema and code are `DE_S06_07` and `BE_S06_08`. [A]
- **Choices that were open, each stated:**
  - **Round length: 6 seconds.** No table gives one. 6 is the common figure and makes Summon Elemental's 120 s twenty rounds. A different number changes one constant. [A]
  - **Minion initiative: each minion rolls its own,** not one per group, so ordering a group needs no rule; a shared roll can be added without changing the record. [A]
  - **Tie rule:** a record sorts right after its owner, then by group key and counter `n`; fighters keep `encounter`'s tie rule. [A]
  - **Ids:** `<owner>-<group>-<n>`, the counter per owner and group, never reused, so a dismissed `Mara-elemental-1` is not made again. [A]
- **Worked cases as a fixture:** `ruleset/tests/fixtures/summon_records.json`, 11 cases (cast, a dismissal at the limit, a failed cast, a minion cast past a full limit, damage short of and at 0 hp, expiry and a countdown, banishing, the owner falling, an initiative order), applied by a small reference in `scripts/test_summon_records.py` (enums for the words). They are a fixture, not `casting.json` vectors, because no command holds records yet; the sheet numbers are inputs, since the rules are about records. [V 2026-12-16, the test passes]
- **Not decided:** what a record's `conditions` and `modifiers` look like (the schema issue); whether a summon revived by a spell is a new record (the doc says a new cast makes one).
