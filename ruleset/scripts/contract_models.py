"""Pydantic models generated from the command contract (DE_S02_06).

    python ruleset/scripts/contract_models.py --write   rewrite ruleset/scripts/models/<command>.py

Each command in COMMANDS has its input_schema and result_schema in backend/contract/<command>.json, with
$refs into common.json and ruleset/schemas/schema.json. bundle() pulls every definition they reach into one
draft-07 schema, render() runs datamodel-code-generator on it, and the Python reference checks a vector's
input against the models. The schemas stay the source: never edit a generated model by hand;
test_contract_models.py fails until the committed models match what the contract gives.
"""
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent.parent
CONTRACT = ROOT / "backend" / "contract"
MODELS_DIR = ROOT / "ruleset" / "scripts" / "models"
# The commands with generated models; the next modules follow DE_S02_06's decision.
COMMANDS = ("derived",)


def model_name(command, part):
    """`derived`, `input` -> `DerivedInput`: the class name of a command's input or result model."""
    raise NotImplementedError("DE_S02_06")


def bundle(command):
    """One draft-07 schema holding the command's input and result models under definitions, named by
    model_name, and every definition they reach, so no $ref points outside it."""
    raise NotImplementedError("DE_S02_06")


def render(command):
    """The generated module for a command: a fixed header line, then datamodel-code-generator's output."""
    raise NotImplementedError("DE_S02_06")


def main(argv):
    raise NotImplementedError("DE_S02_06")


if __name__ == "__main__":
    main(sys.argv)
