"""The plan fixtures (docs/backend/plan.md, BE_S32_08) held to backend/contract/plan.schema.json:
every good plan fits it, every bad plan fits it unless the fixture says `shape`, which must not."""
import json
import unittest
from pathlib import Path

from jsonschema import Draft7Validator

ROOT = Path(__file__).resolve().parents[2]
SCHEMA = json.loads((ROOT / "backend" / "contract" / "plan.schema.json").read_text())
FIXTURES = ROOT / "ruleset" / "tests" / "fixtures" / "plans"


def load(kind):
    return {path.name: json.loads(path.read_text()) for path in sorted((FIXTURES / kind).glob("*.json"))}


class PlanSchemaTest(unittest.TestCase):
    def setUp(self):
        Draft7Validator.check_schema(SCHEMA)
        self.validator = Draft7Validator(SCHEMA)

    def test_every_good_plan_fits_the_schema(self):
        good = load("good")
        self.assertGreaterEqual(len(good), 6)
        for name, fixture in good.items():
            with self.subTest(name):
                self.assertEqual([], [error.message for error in self.validator.iter_errors(fixture["plan"])])

    def test_a_bad_plan_fits_the_schema_unless_it_is_a_shape_error(self):
        bad = load("bad")
        self.assertGreaterEqual(len(bad), 15)
        for name, fixture in bad.items():
            with self.subTest(name):
                errors = list(self.validator.iter_errors(fixture["plan"]))
                if fixture.get("shape"):
                    self.assertTrue(errors, "a shape error that the schema accepts")
                else:
                    self.assertEqual([], [error.message for error in errors])

    def test_the_result_schema_takes_a_done_failed_and_skipped_step(self):
        result = {"steps": {"a": {"status": "done", "result": {}}, "b": {"status": "failed", "error": "x"}, "c": {"status": "skipped"}},
                  "waves": [["a"], ["b"]], "returned": {"a": {}}}
        schema = {"$schema": SCHEMA["$schema"], "definitions": SCHEMA["definitions"], "$ref": "#/definitions/plan_result"}
        self.assertEqual([], list(Draft7Validator(schema).iter_errors(result)))
        result["steps"]["a"]["status"] = "paused"
        self.assertTrue(list(Draft7Validator(schema).iter_errors(result)))


if __name__ == "__main__":
    unittest.main()
