"""DE_S02_06, DE_S02_07: the Python reference reads typed models generated from the command contract.

The committed models are what contract_models.py gives, a bundle points nowhere outside itself, and the
reference refuses a derived or creation input with an unknown field or a wrong type while every vector's
result of those commands fits the result model.
"""
import importlib
import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))

import contract_models  # noqa: E402
from kernel_reference import run_vector  # noqa: E402

ROOT = Path(__file__).resolve().parent.parent.parent
ACTOR = {"attributes": {"str": 5, "per": 5, "end": 5, "int": 5, "wil": 5, "agi": 5, "cha": 5, "lck": 5}, "level": 1}


def refs(node):
    if isinstance(node, dict):
        for key, value in node.items():
            if key == "$ref":
                yield value
            else:
                yield from refs(value)
    elif isinstance(node, list):
        for value in node:
            yield from refs(value)


class TestContractModels(unittest.TestCase):
    def test_requirements_pin_pydantic_and_the_generator(self):
        lines = (ROOT / "ruleset" / "requirements.txt").read_text().splitlines()
        for package in ("pydantic", "datamodel-code-generator"):
            with self.subTest(package=package):
                self.assertTrue(any(line.startswith(f"{package}==") for line in lines), f"{package} is not pinned with ==")

    def test_derived_is_a_generated_command(self):
        self.assertIn("derived", contract_models.COMMANDS)
        self.assertEqual(contract_models.model_name("derived", "input"), "DerivedInput")
        self.assertEqual(contract_models.model_name("derived", "result"), "DerivedResult")

    def test_creation_is_a_generated_command(self):
        self.assertIn("creation", contract_models.COMMANDS)
        self.assertEqual(contract_models.model_name("creation", "input"), "CreationInput")
        self.assertEqual(contract_models.model_name("creation", "result"), "CreationResult")

    def test_a_bundle_holds_no_ref_outside_itself(self):
        for command in contract_models.COMMANDS:
            with self.subTest(command=command):
                schema = contract_models.bundle(command)
                definitions = schema["definitions"]
                self.assertIn(contract_models.model_name(command, "input"), definitions)
                self.assertIn(contract_models.model_name(command, "result"), definitions)
                for ref in refs(schema):
                    self.assertTrue(ref.startswith("#/definitions/"), ref)
                    self.assertIn(ref.removeprefix("#/definitions/"), definitions, ref)

    def test_the_committed_models_are_what_the_contract_gives(self):
        for command in contract_models.COMMANDS:
            with self.subTest(command=command):
                path = contract_models.MODELS_DIR / f"{command}.py"
                self.assertTrue(path.exists(), f"run python ruleset/scripts/contract_models.py --write")
                self.assertEqual(path.read_text(), contract_models.render(command),
                                 "run python ruleset/scripts/contract_models.py --write")

    def test_the_reference_refuses_an_unknown_field(self):
        result = run_vector("derived", {"actor": ACTOR, "actr": 1})
        self.assertIn("error", result)
        self.assertIn("actr", result["error"])

    def test_the_reference_refuses_a_wrong_type(self):
        result = run_vector("derived", {"actor": {**ACTOR, "level": "three"}})
        self.assertIn("error", result)
        self.assertIn("level", result["error"])

    def test_the_reference_refuses_a_number_written_as_text_as_the_go_core_does(self):
        result = run_vector("derived", {"actor": {**ACTOR, "level": "3"}})
        self.assertIn("error", result)
        self.assertIn("actor.level", result["error"])

    def test_the_reference_refuses_a_creation_draft_with_an_unknown_step(self):
        result = run_vector("creation", {"operation": "check", "draft": {"tag_skill": []}})
        self.assertIn("error", result)
        self.assertIn("tag_skill", result["error"])

    def test_the_reference_refuses_a_creation_operation_that_is_not_defined(self):
        result = run_vector("creation", {"operation": "chek"})
        self.assertIn("error", result)
        self.assertIn("operation", result["error"])

    def test_the_reference_refuses_a_creation_step_of_the_wrong_type(self):
        result = run_vector("creation", {"operation": "check", "draft": {"points": {"str": "2"}}})
        self.assertIn("error", result)
        self.assertIn("draft.points.str", result["error"])

    def test_every_vector_result_fits_the_result_model(self):
        for command in ("derived", "creation"):
            result_model = getattr(importlib.import_module(f"models.{command}"), contract_models.model_name(command, "result"))
            loaded = json.loads((ROOT / "ruleset" / "tests" / "vectors" / f"{command}.json").read_text())
            # A vector file holds one vector object or a list of them, as test_vectors.py reads it.
            vectors = loaded if isinstance(loaded, list) else [loaded]
            self.assertTrue(vectors)
            for vector in vectors:
                with self.subTest(command=command, vector=vector["name"]):
                    result = run_vector(command, vector)
                    if "error" in result:
                        # A refusal has the shared error shape (common.json), which test_contract.py checks.
                        self.assertEqual(list(result), ["error"])
                    else:
                        result_model.model_validate(result)


if __name__ == "__main__":
    unittest.main()
