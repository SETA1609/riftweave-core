# PO_S00_14_file-deferred-issue-splits File the splits of the three issues the 2026-12-16 run deferred

Date: 2026-12-16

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
