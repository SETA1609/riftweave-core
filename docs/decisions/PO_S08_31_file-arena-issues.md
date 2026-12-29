# PO_S08_31_file-arena-issues File the arena issues

Date: 2026-12-11
Modified: 2026-12-13

- **Decision:** file an arena in four issues: `BE_S08_32` (the `arena` command over the encounter tracker and the action menu), `BE_S08_33` (the held arena MCP tools and `arena_audit`), `FE_S08_34` (the arena page), and `QA_S08_35` (playtests in prose that an agent runs). Owner request, 2026-12-11.
- **No arena issue existed** [V 2026-12-11, searched `docs/issues/open` and `done` for arena, playtest, and encounter]. The nearest are the encounter tracker (`BE_S08_07`, done), the action menu (`BE_S08_15`, `FE_S08_16`), the level 1 driver (`QA_S01_07`), and the agent and human pass (`QA_S01_14`), which fights through `session_start` and `session_step`, with no AP check.
- **In S08, not a new story:** S08 holds the encounter tracker and the action menu the arena runs on.
- **No rule:** the arena composes existing commands. The AP ledger only records what the turn spent against what the menu still offered.
- **Two BE issues:** the command and its vectors in Python and Go fill one pull request; the held tools and the audit are a second, as the session tools are beside the generated ones (`docs/backend/mcp.md#tools`).
- **Needs:**
  - `BE_S08_32` needs `BE_S08_15`: the ledger's `unspent` verdict asks the action menu what is still affordable.
  - `BE_S08_33` needs `BE_S08_32`.
  - `FE_S08_34` needs `BE_S08_32` and `FE_S08_16`, whose panel it reuses.
  - `QA_S08_35` needs `BE_S08_33`.
- **QA_S01_14:** its agent pass could run as arena scripts once `QA_S08_35` lands; no `Needs` edge, so neither waits on the other.
- **Open:**
  - How does a monster choose its actions with `control: auto`? The BE issue takes the first affordable attack of its list [A]; a written monster turn rule would be a GD issue [U].
  - Does a turn that holds AP by a rule (S19) count as `spent` or as its own verdict? Filed as `held` [A].
