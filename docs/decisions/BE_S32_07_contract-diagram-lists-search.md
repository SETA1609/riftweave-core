# BE_S32_07_contract-diagram-lists-search The contract diagram lists the search command

Date: 2026-12-15
Modified: 2026-12-16

- **Found:** `BE_S32_07` (PR #654) added the `search` contract and did not regenerate `docs/backend/contract-diagram.md`, so `test_contract_diagram.py` failed on `development` (36 commands on the page, 37 in the contract). I had run `test_contract.py` and not the whole Python suite. [V 2026-12-15, `run_tests.py` on the worker branch of `DE_S02_13`]
- **Decision:** regenerate with `contract_diagram.py --write`; no content change besides `search`. From now on the Python suite (`run_tests.py`) is part of my gate for any contract change. [V]
