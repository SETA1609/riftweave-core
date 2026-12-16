# GD_S01_03 plan and problem (temporary, deleted before the PR merges)

## Problem

219 features, of which the perks (`type: perk`) are the progression. The alpha playtest
(`docs/playtests/report.json`, `perks_taken`) shows what the agents took: some perks are taken by
every build, some never. Nobody has judged the catalogue against that. Throughput perks (extra
damage, actions, or recovery a level band cannot answer) inflate play; overlapping perks waste a
level-up; some labels and keys do not say what the perk does.

## Plan

1. A verdict table in `docs/decisions/GD_S01_03_perk-throughput-veto.md`: one row per perk,
   `| key | verdict | into | reason |`, verdict one of keep, merge, rename, cut. `into` is the surviving
   key for merge and rename, empty for keep and cut.
2. Apply the verdicts to `ruleset/data/features/core.json`: a cut or merged-away key is removed, a
   renamed key takes its new key (and label), a merged perk's survivor keeps the best of both.
3. Move every reference to a retired key: examples, vectors, docs, backend tests, frontend.
4. Keep the perk floor at 60, or say in the record that it moved (`- **Perk floor:** N`).
5. Changelog fragment marks each retired key **(breaking)**.

## What the red tests lock (`ruleset/scripts/test_perk_verdicts.py`)

- The parser reads the table (`perk_verdicts.parse_verdicts`), refuses an unknown verdict, a
  duplicate key, an empty reason, a merge or rename without `into`.
- The record names every perk once, and no key that is neither a perk nor a retired key.
- A retired key is gone from `features/core.json` and from every file a reference can live in.
- The survivor of a merge or rename exists.
- The floor holds (`perk_verdicts.perk_floor`).
- A record with retired keys has a changelog fragment line marked **(breaking)**.

## Contract (`ruleset/scripts/perk_verdicts.py`)

`Verdict` (StrEnum), `Row` (key, verdict, into, reason), `parse_verdicts(text) -> list[Row]`,
`retired_keys(rows) -> set[str]`, `perk_floor(text) -> int` (60 when the record is silent),
`references(keys, root) -> dict[str, list[str]]` (key to the files that still name it). Stubs raise
`NotImplementedError`; the implementer writes them.

## Open

- [A] The verdicts are a judgement from `perks_taken`; the owner reviews the table in the PR.
- [U] How many perks the cut leaves; if under 60 the record moves the floor or keeps more.
