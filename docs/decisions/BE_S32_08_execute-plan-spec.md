# BE_S32_08_execute-plan-spec The plan format: steps, nested steps, and a DAG

Date: 2026-12-15
Modified: 2026-12-16

- **Decision:** a plan is JSON `{steps, return, on_error, dry_run}`; a node is a step (`id`, `call`, `input`, `needs`) or a group (`id`, `mode`, `steps`, `needs`); `{"$ref": "id.result.path"}` adds an edge; waves are layered by Kahn's algorithm; a mutating function never shares a wave with another, the earliest in plan order staying. The spec is `docs/backend/plan.md`, the schema `backend/contract/plan.schema.json`, the validator `backend/internal/plan` (`Parse`, `Check`, `Validate`), the fixtures `ruleset/tests/fixtures/plans/` (6 good, 20 bad). [V 2026-12-15: `go test ./...`, `go vet`, the literals and complexity checks, `test_plans.py`, `test_contract.py`, `validate.py`; 5 hidden cases]
- **The schema is not `execute.json`:** the issue named `backend/contract/execute.json`, but a contract file with an `input_schema` must have a core command (`TestCommandsMatchTheContract`), and `execute` is built in `BE_S32_09`. The plan is `plan.schema.json`, a file that is not a command (listed with `command.schema.json` in the registry and in `test_contract.py`); `BE_S32_09` adds `execute.json` and refers to it. [V]
- **Depth:** "a step sits inside at most 4 groups", not "nesting depth 4", so the error names a step and a count. [A]
- **A step with a `$ref` is checked as an object only;** its input meets the function's schema when it resolves, in the executor. The validator takes the function check as a hook (`Function.Accepts`), because the Go side has no JSON Schema library; the executor will supply it from the core's decoding. [A]
- **The concurrency limit (8)** is the executor's: a wave is never split in the plan. [A]
- **Words the issue did not give** (empty `steps`, bad `mode`, top-level unknown field) are in the spec as the worker wrote them; a top-level unknown field keeps encoding/json's words. [U]
- **Hidden tests:** five cases (a ref into an array, ten independent steps in one wave, a group that needs its own member, mutating order, a plan with no steps) pass.
