# DE_S02_06_pydantic-models-in-python Typed models in the Python scripts with pydantic

Date: 2026-12-10
Modified: 2026-12-13

- **Decision (owner, 2026-12-10):** the models are generated from the JSON Schemas, never written by hand, so they cannot drift from them. `contract_models.py` bundles a command's contract schemas and every definition they reach into one draft-07 schema and runs `datamodel-code-generator` 0.111.0 on it; the output is committed under `ruleset/scripts/models/`, and `test_contract_models.py` fails until it matches, as `test_contract_diagram.py` does for the diagram. [V 2026-12-10]
- **Decision:** `derived` first: a small input and result, and the command whose Python and Go readings drifted in BE_S07_05. The Python reference checks a vector's input in `run_vector` only; the runners' internal calls to one another stay unchecked. [V 2026-12-10, every vector passes unchanged]
- **Decision:** strict JSON validation (`model_validate_json(..., strict=True)`), because the Go core decodes JSON into typed structs and refuses `"3"` for an integer; pydantic's default lax mode would accept it, and the twins would differ again. [V 2026-12-10, `test_contract_models.py`]
- **Bundling:** a `common.json` definition keeps its name, another file's is `<stem>_<name>` (`schema_modifier`), and two definitions with one name raise an error rather than overwrite. Keys written beside a `$ref` are dropped, as draft-07 ignores them. The generator runs without a formatter (`formatters=[]`), so the text does not depend on an unpinned `black`.
- **How the next modules follow:** one name in `COMMANDS`, `--write`, and the command's vectors must pass unchanged; a vector that a model refuses is a vector or schema bug to fix, not a reason to loosen the model. One command per issue, in the order the twins are most likely to differ (`creation`, `build`, `progression`).
- **Test change during the run:** the visible test read `derived.json` as a list, but the file holds one vector object; it now reads either, as `test_vectors.py` does. A test for the strict mode was added after both attempts passed.
- **Container:** `container/Dockerfile` installs `ruleset/requirements.txt`, so the toolchain image takes the pins on its next build (`./scripts/container-image.sh`); CI's Validate Ruleset installs the same file. [A]
- **Not here:** `validate.py`, `test_integrity.py`, `test_author_export.py`, and `test_contract_diagram.py` fail on `development` itself, fixed by BE_S08_30 (#602). [V 2026-12-10]
