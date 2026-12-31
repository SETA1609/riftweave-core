#### DE_S49_04_kernel-input-schemas-in-ruleset The stored actor and the kernel inputs have a schema in the ruleset
- Priority: medium
- Needs: none
- Modified: 2026-12-31
- Do: The schema of a stored actor and of each kernel function's input is only in `backend/contract/`, beside the Go code. Someone who has the ruleset without the backend has data schemas only. Decide where the shared shapes live, `ruleset/schemas/` first of all, and let the backend read them from there. Go and the web client are generated from the contract, so the spec step says how that keeps working.
- Keys: `stored_actor`; kernel inputs
- Files: ~12 (ruleset/schemas/, backend/contract/, docs/core/state.md, docs/core/contract.md, tests, the decision, the changelog fragment); split it if the move grows
- See: docs/core/state.md#the-stored-actor, backend/contract/common.json
- Done when: a stored actor can be checked with the files under `ruleset/` alone; there is one copy of each shape; the contract tests pass.
