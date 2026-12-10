### DE_S02_06_pydantic-models-in-python Typed models in the Python scripts with pydantic
- Added: pydantic models generated from the command contract (`ruleset/scripts/contract_models.py`), starting with `derived`; the Python reference refuses a derived input with an unknown field or a wrong type, as the Go core does.
