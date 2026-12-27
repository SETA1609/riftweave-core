# S24 Go refactor: state machines, dispatch tables, and hash sets

Format, ids, and roles: [README.md](README.md#ids), [ROLES.md](../issues/ROLES.md).

## S24 Go refactor: state machines, dispatch tables, and hash sets

**Type:** foundation. **Closed 2026-12-24:** no open issues. It takes no new issues.

**Goal:** The Go backend is faster to change and to read, and no slower to run. The branched functions become state machines, pipelines, and lists of named rules; a handler picked by a name is a table lookup; a membership test that is hot is a hash set; a value with its modifiers is one line; modules come from one registry that orders them by `requires` and loads every module's rows. Behaviour does not change: every vector passes before and after, the benchmarks show each change is no slower, and a complexity gate keeps the functions small from then on.

**Issues:**

| Issue | Role | Title | Was | Needs |
| --- | --- | --- | --- | --- |
| `PO_S24_01_file-go-refactor-issues` | PO | File the Go refactor issues | — | — |
| `QA_S24_02_go-benchmarks-and-complexity-gate` | QA | Benchmarks and a complexity gate before the Go refactor | — | — |
| `BE_S24_03_modifier-applier` | BE | One helper applies a target's modifiers, with one error | — | QA_S24_02_go-benchmarks-and-complexity-gate |
| `BE_S24_04_attack-sequence-state-machine` | BE | The attack sequence as a state machine with a per-action table | — | BE_S24_03_modifier-applier, BE_S24_13_combat-vocabularies |
| `BE_S24_05_combat-strike-pipeline` | BE | One combat strike as a pipeline of stages | — | BE_S24_03_modifier-applier, BE_S24_13_combat-vocabularies |
| `BE_S24_06_command-dispatch-tables` | BE | Dispatch tables for commands, operations, routes, and dev steps | — | QA_S24_02_go-benchmarks-and-complexity-gate, BE_S24_16_command-and-cli-names |
| `BE_S24_07_table-driven-data-loader` | BE | A table-driven ruleset loader | — | QA_S24_02_go-benchmarks-and-complexity-gate |
| `BE_S24_08_rule-check-lists` | BE | The casting and creation checks as lists of named rules | — | BE_S24_03_modifier-applier, BE_S24_14_pool-and-progression-vocabularies |
| `BE_S24_09_shared-adapter-helpers` | BE | One copy of the helpers the binaries share | — | — |
| `BE_S24_10_module-registry` | BE | One module registry that discovers, orders, and loads every module | — | QA_S24_02_go-benchmarks-and-complexity-gate |
| `PO_S24_11_file-string-constant-issues` | PO | File the string constant gate and its conversion issues | — | — |
| `QA_S24_12_string-literal-gate` | QA | A gate on string literals used as meanings in Go | — | — |
| `BE_S24_13_combat-vocabularies` | BE | Named types for the attack and combat vocabularies | — | QA_S24_12_string-literal-gate |
| `BE_S24_14_pool-and-progression-vocabularies` | BE | Named types for pools, rest, consumables, and progression | — | QA_S24_12_string-literal-gate |
| `BE_S24_15_world-vocabularies` | BE | Named types for economy, hazards, loot, spellcraft, and the smaller packages | — | QA_S24_12_string-literal-gate |
| `BE_S24_16_command-and-cli-names` | BE | Named constants for command names, operations, MCP methods, and CLI words | — | QA_S24_12_string-literal-gate |
| `BE_S24_17_crud-op-names` | BE | CRUD names for the contract's read operations, starting with `held` | — | — |

**GitHub (string constants):** [`PO_S24_11_file-string-constant-issues` #515](https://github.com/SETA1609/riftweave-core/issues/515), [`QA_S24_12_string-literal-gate` #516](https://github.com/SETA1609/riftweave-core/issues/516), [`BE_S24_13_combat-vocabularies` #517](https://github.com/SETA1609/riftweave-core/issues/517), [`BE_S24_14_pool-and-progression-vocabularies` #518](https://github.com/SETA1609/riftweave-core/issues/518), [`BE_S24_15_world-vocabularies` #519](https://github.com/SETA1609/riftweave-core/issues/519), [`BE_S24_16_command-and-cli-names` #520](https://github.com/SETA1609/riftweave-core/issues/520).

**Done when:** every issue above is done; the complexity gate's and the string literal gate's allow lists are empty; every vector passes in Python and Go; the benchmarks of the six hot paths are no slower than on 2026-11-24.

**Closed issues:**

- [x] `PO_S24_01_file-go-refactor-issues` File the Go refactor issues (#473, 2026-11-24; closed by PO_S00_10)
- [x] `QA_S24_02_go-benchmarks-and-complexity-gate` Benchmarks and a complexity gate before the Go refactor (#477, 2026-11-24)
- [x] `PO_S24_11_file-string-constant-issues` File the string constant gate and its conversion issues (#521, 2026-12-01)
- [x] `QA_S24_12_string-literal-gate` A gate on string literals used as meanings in Go (#522, 2026-12-01)
- [x] `BE_S24_16_command-and-cli-names` Named constants for command names, operations, MCP methods, and CLI words (#525, 2026-12-04)
- [x] `BE_S24_07_table-driven-data-loader` A table-driven ruleset loader (#526, 2026-12-04)
- [x] `BE_S24_17_crud-op-names` CRUD names for the contract's read operations, starting with `held` (#601, 2026-12-10)
- [x] `BE_S24_03_modifier-applier` One helper applies a target's modifiers, with one error (#649, 2026-12-14)
- [x] `BE_S24_06_command-dispatch-tables` Dispatch tables for commands, operations, routes, and dev steps (#650, 2026-12-14)
- [x] `BE_S24_13_combat-vocabularies` Named types for the attack and combat vocabularies (#651, 2026-12-14)
- [x] `BE_S24_14_pool-and-progression-vocabularies` Named types for pools, rest, consumables, and progression (#655, 2026-12-15)
- [x] `BE_S24_15_world-vocabularies` Named types for economy, hazards, loot, spellcraft, and the smaller packages (#656, 2026-12-15)
- [x] `BE_S24_09_shared-adapter-helpers` One copy of the helpers the binaries share (#658, 2026-12-15)
- [x] `BE_S24_08_rule-check-lists` The casting and creation checks as lists of named rules (#661, 2026-12-16)
- [x] `BE_S24_10_module-registry` One module registry that discovers, orders, and loads every module (#663, 2026-12-16)
- [x] `BE_S24_05_combat-strike-pipeline` One combat strike as a pipeline of stages (#666, 2026-12-16)
- [x] `BE_S24_04_attack-sequence-state-machine` The attack sequence as a state machine with a per-action table (#673, 2026-12-16)
