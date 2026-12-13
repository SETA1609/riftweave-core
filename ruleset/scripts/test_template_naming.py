#!/usr/bin/env python3
"""One name for templates (GD_S20_13, docs/core/templates.md#the-names): a base is never a
template, a template is named by its slot, and a ref is core:template/<key> for a monster's and a
character's alike.

Run with:
    python -m unittest ruleset/scripts/test_template_naming.py
"""

import json
import unittest
from pathlib import Path

import kernel_reference
import validate

ROOT = Path(__file__).resolve().parent.parent
DATA = ROOT / "data"
SCHEMAS = ROOT / "schemas"
TEMPLATE_CATEGORY = "template"
NATURE = "nature"


def rows(path, collection):
    return json.loads((DATA / path).read_text())[collection]


class TestTemplateNaming(unittest.TestCase):
    def test_both_tables_are_one_category(self):
        self.assertEqual(validate.COLLECTION_CATEGORIES["character_templates"], TEMPLATE_CATEGORY)
        self.assertEqual(validate.COLLECTION_CATEGORIES["monster_templates"], TEMPLATE_CATEGORY)

    def test_a_character_template_is_a_nature_template_in_a_family(self):
        for row in rows("character_templates/core.json", "character_templates"):
            self.assertEqual(row["slot"], NATURE, row["key"])
            self.assertIn(row["family"], ("undeath", "lycanthropy"), row["key"])

    def test_the_core_tables_share_no_key(self):
        self.assertEqual(validate.template_key_problems(rows("character_templates/core.json", "character_templates"), rows("monsters/templates.json", "monster_templates")), [])

    def test_a_key_in_both_tables_is_refused(self):
        self.assertEqual(
            validate.template_key_problems([{"key": "vampire"}, {"key": "lich"}], [{"key": "vampire"}, {"key": "dire"}]),
            ["template vampire is a key of both the character and the monster templates"],
        )

    def test_the_refs_in_the_schemas_are_core_template(self):
        common = json.loads((SCHEMAS / "schema.json").read_text())["definitions"]
        self.assertIn("core:template/", common["monsterTemplateRef"]["pattern"])
        self.assertNotIn("monster_template", common["monsterTemplateRef"]["pattern"])

    def test_a_held_template_reads_by_the_new_ref_and_the_family_rule(self):
        vector = {"actor": {"level": 1, "attributes": {"end": 5}}, "templates": [{"template": "core:template/revenant", "how": "granted"}, {"template": "core:template/ghoul", "how": "granted"}]}
        self.assertEqual(kernel_reference.with_templates({**vector, "templates": vector["templates"][:1]})["actor"]["attributes"]["end"], 7)
        with self.assertRaisesRegex(ValueError, "revenant and ghoul share the undeath family"):
            kernel_reference.with_templates(vector)
        with self.assertRaisesRegex(ValueError, "core:template/nope is not a character template"):
            kernel_reference.with_templates({**vector, "templates": [{"template": "core:template/nope", "how": "granted"}]})


if __name__ == "__main__":
    unittest.main()
