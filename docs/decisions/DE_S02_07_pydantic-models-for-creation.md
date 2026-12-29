# DE_S02_07_pydantic-models-for-creation Typed models for the creation command in Python

Date: 2026-12-11
Modified: 2026-12-13

- **Decision:** `creation` is the second generated command: one name added to `COMMANDS` in `ruleset/scripts/contract_models.py`, `--write` generates `ruleset/scripts/models/creation.py`, and `run_vector` validates a creation vector's input strictly, as it does for `derived` (DE_S02_06's decision). No generator, bundling, or `run_vector` code changed. [V 2026-12-11, `test_contract_models.py`]
- **Covers:** the input (`operation`: `rules`, `check`, `finish`; `draft`: `name`, `race`, `points`, `background`, `creation_perks`, `tag_skills`, `sex`, `perks`) and the result (the `rules` numbers and sexes, the `check` steps, problems, attributes, skills and derived numbers, the `finish` stored actor), with the definitions they reach in `common.json` and `schema.json`. [V 2026-12-11]
- **Vectors:** all 30 creation vectors pass unchanged, none is refused by the input model, and every result that is not a refusal fits the result model. No schema or vector fix was needed. [V 2026-12-11]
- **Refusals:** a vector whose result is `{"error": ...}` (a finish of an illegal draft) is checked against the shared error shape (`common.json`) by `test_contract.py`, not against the result model, so the new test skips it as `test_contract.py` does.
- **Why `creation` next:** DE_S02_06 named the order, `creation`, `build`, `progression`. `creation_reference.py` reads a draft with `.get` and defaults, so a misspelled step (`tag_skill`) read as no step at all; the model refuses it with the field named.
- **Unchanged:** `creation_reference.py` keeps every rule. The runners' calls to one another (a build's draft checked through `creation_reference.run_check`) stay unchecked, as DE_S02_06 decided: only a vector's input is validated. [V 2026-12-11, `kernel_reference.py`]
- **Open:** the generated `creation.py` carries a few unused classes the bundle reaches (`Model`, `Resources`, `HeldTemplate`), because the result schema reaches the stored actor; it is generated text and stays unedited [A]. `build` and `progression` are not done; `build` shares the stored-actor and draft definitions, so its models should add few new classes.
