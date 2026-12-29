# PO_S00_14_file-deferred-issue-splits File the splits of the three issues the 2026-12-16 run deferred

Date: 2026-12-16
Modified: 2026-12-23

- **Found:** a run of six issues finished three and deferred three, because each was larger or earlier than its file said. [V 2026-12-16]
- **`BE_S08_36` (arena fighters from an actor and a monster):** a stored actor holds no equipment (`stored_actor`, `common.json#/definitions/actor`), so a fighter's attack skill, damage, dice, and defence come from weapon rows (a base, overrides, a material), skill values, and armor, in Python and Go, and the issue left the shape to "the spec step". Split: `GD_S08_41` (the rules, as vectors), `BE_S08_36` narrowed to the monster half (the summons chain needs only monsters), and `BE_S08_42` for the party half; `FE_S08_34` and `QA_S08_35` also need `BE_S08_42`.
- **`BE_S32_03` (tools for the page):** its done-when compares the page's two tool definitions with the stdio server's, which has them only after `BE_S32_10`; it also needs the `execute` command (`BE_S32_09`, PR #671). Both added to its `Needs`; no split.
- **`FE_S25_07` (play as the current character):** the play pages run on `saves.current()`, a saved game, and the profile is `characters.current`; starting a session from the profile and writing back a revision is a design (which session, what is written, a stale revision). Split: `GD_S25_17` (the rules), `FE_S25_07` narrowed to the header switcher, `FE_S25_18` (the pages start from the profile, with the no-profile prompt), `FE_S25_19` (the write-back).
- **Blocking stories**, as a line in each issue's `Do` ("Blocked by (stories)"):

| Issue | Blocked by |
| --- | --- |
| `GD_S08_41` | none (needs only `BE_S08_32`, done) |
| `BE_S08_36` | S08: `GD_S08_41` |
| `BE_S08_42` | S08: `GD_S08_41`, `BE_S08_36` |
| `BE_S32_03` | S32: `BE_S32_09`, `BE_S32_10` |
| `GD_S25_17` | S25 and S08, both done underneath |
| `FE_S25_07` | S25: `GD_S25_17`; S22: `FE_S22_05` for the header's look [A] |
| `FE_S25_18` | S25: `FE_S25_07`, `GD_S25_17`; S08 |
| `FE_S25_19` | S25: `FE_S25_18`; S27 (done) |

- **Downstream:** `BE_S08_38` (summons as fighters), `FE_S08_34`, `FE_S08_39`, `QA_S08_35`, and `QA_S08_40` wait on the S08 chain; `FE_S25_08` and `FE_S25_13` wait on the S25 chain.
- **Open:** whether `FE_S22_05` really blocks the switcher or the switcher can sit in the current navbar. [U]

## The review of the other open issues (same PR, owner request 2026-12-16)

A script over `docs/issues/open/` (`Needs` closure, ids named in the text, code files two issues list, and backticked names an issue uses that exist nowhere yet) found the hidden prerequisites below. Each got its id in `Needs` and a line "Blocker added 2026-12-16" in its `Do`. [V 2026-12-16]

| Issue | Now needs | Why |
| --- | --- | --- |
| `BE_S31_01` | `BE_S10_01` | sign-in uses the provider the rooms chose |
| `QA_S32_11` | `QA_S08_35`, `QA_S01_14` | it replaces the tool names inside those playtests |
| `FE_S20_04` | `GD_S20_11` | the page shows the balance guideline's verdict |
| `FE_S22_08` | `FE_S20_04` | the bestiary's Create monster button opens the monster creator |
| `FE_S29_10` | `FE_S20_04` | the editors are built from the monster creator's parts |
| `QA_S08_35` | `QA_S01_07` | its first scripts are the level 1 encounters of `QA_S01_07` |
| `BE_S12_03` | `BE_S23_05` | after `BE_S23_05` only the agent CLI remains to observe |
| `GD_S04_03`, `GD_S13_01`, `GD_S13_02`, `GD_S13_06`, `GD_S17_10`, `GD_S17_11`, `GD_S17_13`, `GD_S20_07` | `DE_S04_01` | it gives every feature row a `kind`; a perk row added before it fails validation after it |

**Seen and not made a blocker:**
- `GD_S01_03` also edits `features/core.json` and would need `DE_S04_01` by the same reasoning, but it opens the critical path of the roadmap, so it takes the one rebase instead. [A]
- `GD_S17_10` names the crafting module (`GD_S15_01`) as a possible later addition, and `GD_S20_11` names the core bestiary (`GD_S14_01`, `GD_S14_02`) as its check, not its input. Neither waits. `BE_S08_36`, `BE_S08_42`, and `BE_S08_38` all edit `backend/contract/arena.json` and `kernel_reference.py`; they conflict by file, not by need, so merge in the order `BE_S08_36`, `BE_S08_42`, `BE_S08_38`. [A]
- Many issues list `kernel_reference.py`, `validate.py`, or `features/core.json`; serializing them all would stop the roadmap, so the open-branch rebase workflow (AGENTS.md) handles those.
- **The check that finds these is not a test yet.** Rows that differ from their issue, an issue absent from its story, and a Done-when that needs another issue's output are the three ways this run was caught late; a check in `ruleset/scripts/` for the first two is the next step if you want it. [U]
